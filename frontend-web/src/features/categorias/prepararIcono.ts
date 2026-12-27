// Prepara en el navegador el icono de una categoría antes de subirlo: el servidor solo acepta un PNG de 104 × 104 con
// fondo transparente y se queda con la silueta (shared/openapi/paths/iconos.yaml).

const ACCEPTED_TYPES = ["image/png", "image/svg+xml", "image/webp", "image/jpeg"];
/** Valor del atributo accept del input. */
export const ICON_ACCEPT = ACCEPTED_TYPES.join(",");
const MAX_INPUT_BYTES = 5 * 1024 * 1024;

/** Lado del icono que se sube: el de los iconos del mapa de la app. */
const SIDE = 104;
/** Aire alrededor del dibujo, como el que traen los iconos del sistema. */
const MARGIN = 8;
/** Lado en el que se analiza la imagen original: más grande que SIDE para que el borde salga suave. */
const WORK_SIDE = 416;
/** Opacidad mínima de un píxel para contarlo como parte del dibujo al recortar. */
const MIN_ALPHA = 24;

export type PreparedIcon = { blob: Blob; preview: string; nombre: string };
export type Box = { x: number; y: number; width: number; height: number };

/**
 * Convierte la imagen (RGBA) en una silueta blanca, en el mismo arreglo, y devuelve el recuadro que ocupa el dibujo;
 * null si no hay dibujo o si la imagen es lisa. Con transparencia, el dibujo es lo opaco. Sin ella (un JPG, o un PNG
 * con fondo blanco) el fondo es el color de la esquina y el dibujo, lo que se distingue de él.
 */
export function toSilhouette(pixels: Uint8ClampedArray, width: number, height: number): Box | null {
    let transparent = false;
    for (let i = 3; i < pixels.length; i += 4) {
        if (pixels[i] < 250) { transparent = true; break }
    }

    if (!transparent) {
        const [r, g, b] = pixels;
        let farthest = 0;
        for (let i = 0; i < pixels.length; i += 4) {
            const distance = Math.max(Math.abs(pixels[i] - r), Math.abs(pixels[i + 1] - g), Math.abs(pixels[i + 2] - b));
            pixels[i + 3] = distance;
            farthest = Math.max(farthest, distance);
        }
        // Un fondo casi liso (ruido de JPG) no es un dibujo.
        if (farthest < 48) return null;
        for (let i = 3; i < pixels.length; i += 4) pixels[i] = pixels[i] * 255 / farthest;
    }

    let left = width, top = height, right = -1, bottom = -1, solid = 0;
    for (let y = 0; y < height; y++) {
        for (let x = 0; x < width; x++) {
            const i = (y * width + x) * 4;
            pixels[i] = pixels[i + 1] = pixels[i + 2] = 255;
            if (pixels[i + 3] < MIN_ALPHA) { pixels[i + 3] = 0; continue }
            solid++;
            left = Math.min(left, x);
            right = Math.max(right, x);
            top = Math.min(top, y);
            bottom = Math.max(bottom, y);
        }
    }
    return solid === 0 ? null : { x: left, y: top, width: right - left + 1, height: bottom - top + 1 };
}

/** Sube la opacidad del dibujo, en el mismo arreglo, hasta que su punto más opaco lo sea del todo: el servidor rechaza un dibujo tenue. */
export function boostOpacity(pixels: Uint8ClampedArray) {
    let max = 0;
    for (let i = 3; i < pixels.length; i += 4) max = Math.max(max, pixels[i]);
    if (max === 0) return;
    for (let i = 3; i < pixels.length; i += 4) pixels[i] = pixels[i] * 255 / max;
}

function loadImage(url: string): Promise<HTMLImageElement> {
    return new Promise((resolve, reject) => {
        const image = new Image();
        image.onload = () => resolve(image);
        image.onerror = () => reject(new Error("No se pudo abrir la imagen. Prueba con otra."));
        image.src = url;
    });
}

function createContext(side: number): CanvasRenderingContext2D {
    const canvas = document.createElement("canvas");
    canvas.width = canvas.height = side;
    const context = canvas.getContext("2d", { willReadFrequently: true });
    if (!context) throw new Error("El navegador no pudo procesar la imagen.");
    context.imageSmoothingQuality = "high";
    return context;
}

/** Recorta la imagen elegida a su dibujo y la convierte en el PNG que acepta el servidor; lanza un error con el motivo si no se puede usar. */
export async function prepararIcono(file: File): Promise<PreparedIcon> {
    if (!ACCEPTED_TYPES.includes(file.type)) throw new Error("Formato no soportado. Usa una imagen PNG, SVG, WebP o JPG.");
    if (file.size > MAX_INPUT_BYTES) throw new Error("La imagen pesa más de 5 MB. Elige una más ligera.");

    const work = createContext(WORK_SIDE);
    // Con <img> y no con createImageBitmap, que no abre SVG. Un SVG dentro de <img> no ejecuta scripts ni pide recursos.
    const url = URL.createObjectURL(file);
    let width: number, height: number;
    try {
        const image = await loadImage(url);
        // Un SVG sin medidas puede reportar 0: se toma como cuadrado.
        const naturalWidth = image.naturalWidth || WORK_SIDE;
        const naturalHeight = image.naturalHeight || WORK_SIDE;
        const scale = WORK_SIDE / Math.max(naturalWidth, naturalHeight);
        width = Math.max(1, Math.round(naturalWidth * scale));
        height = Math.max(1, Math.round(naturalHeight * scale));
        work.drawImage(image, 0, 0, width, height);
    } finally {
        URL.revokeObjectURL(url);
    }

    const pixels = work.getImageData(0, 0, width, height);
    const box = toSilhouette(pixels.data, width, height);
    if (!box) throw new Error("No se distingue ningún dibujo. Usa una imagen de un solo color sobre fondo transparente o liso.");
    work.putImageData(pixels, 0, 0);

    const output = createContext(SIDE);
    const scale = (SIDE - 2 * MARGIN) / Math.max(box.width, box.height);
    const w = box.width * scale, h = box.height * scale;
    output.drawImage(work.canvas, box.x, box.y, box.width, box.height, (SIDE - w) / 2, (SIDE - h) / 2, w, h);
    // Al final, porque reducir la imagen también aclara los trazos finos.
    const icon = output.getImageData(0, 0, SIDE, SIDE);
    boostOpacity(icon.data);
    output.putImageData(icon, 0, 0);

    const blob = await new Promise<Blob | null>(resolve => output.canvas.toBlob(resolve, "image/png"));
    if (!blob) throw new Error("El navegador no pudo procesar la imagen.");

    const nombre = [...file.name.replace(/\.[^.]*$/, "").trim()].slice(0, 100).join("") || "Icono";
    return { blob, preview: output.canvas.toDataURL("image/png"), nombre };
}
