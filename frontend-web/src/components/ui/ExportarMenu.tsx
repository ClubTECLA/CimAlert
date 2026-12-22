import { useEffect, useId, useRef, useState } from "react";
import { LuDownload } from "react-icons/lu";
import Button from "@/components/ui/Button";
import { OptionsMenu, OptionsTile } from "@/components/ui/OptionsMenu";
import { useSysMessage } from "@/components/ui/SysMessageContext";
import { pedirEnLaMismaSesion } from "@/lib/descarga";
import type { ApiFormatoExportacion } from "@/types/api-types";

/** Archivo que devuelve la API, con el nombre que puso el backend. */
export interface ArchivoExportado {
    nombre: string
    contenido: Blob
}

// El navegador guarda el archivo: un enlace temporal al Blob con el nombre que puso el backend.
function guardarArchivo(contenido: Blob, nombre: string) {
    const url = URL.createObjectURL(contenido);
    const enlace = document.createElement("a");
    enlace.href = url;
    enlace.download = nombre;
    document.body.append(enlace);
    enlace.click();
    enlace.remove();
    // Se libera después: algunos navegadores leen el enlace de forma asíncrona tras el clic.
    setTimeout(() => URL.revokeObjectURL(url), 1000);
}

interface ExportarMenuProps {
    /** Pide el archivo a la API en el formato elegido; el menú lo guarda o muestra el error. */
    exportar: (formato: ApiFormatoExportacion) => Promise<ArchivoExportado>
    /** Texto al pasar el ratón; por defecto, el título. */
    tooltip?: string
    disabled?: boolean
    /** Algo que se debe saber antes de elegir el formato (p. ej. un filtro que no se aplica). */
    aviso?: string
}

// "Exportar" del encabezado de un panel (Incidentes, Riesgo): menú CSV / XLSX que descarga el archivo.
export default function ExportarMenu({ exportar, tooltip, disabled = false, aviso }: ExportarMenuProps) {
    const { showMessage } = useSysMessage();
    const [open, setOpen] = useState(false);
    const [exportando, setExportando] = useState(false);
    const menuId = useId();
    const wrapperRef = useRef<HTMLDivElement>(null);

    // Si se deshabilita con el menú abierto (la lista se recargó y quedó vacía), se cierra: sus opciones seguirían
    // descargando un archivo sin reportes.
    if (disabled && open) setOpen(false);

    // Mismo cierre que IncidentMoreActions: al pulsar fuera del botón y del menú.
    useEffect(() => {
        if (!open) return;
        const closeOnOutsideClick = (event: PointerEvent) => {
            if (!wrapperRef.current?.contains(event.target as Node)) setOpen(false);
        };
        document.addEventListener("pointerdown", closeOnOutsideClick);
        return () => document.removeEventListener("pointerdown", closeOnOutsideClick);
    }, [open]);

    const descargar = async (formato: ApiFormatoExportacion) => {
        setOpen(false);
        if (disabled) return;
        setExportando(true);
        try {
            const archivo = await pedirEnLaMismaSesion(() => exportar(formato));
            if (archivo) guardarArchivo(archivo.contenido, archivo.nombre);
        } catch (error) {
            showMessage(error instanceof Error ? error.message : "No se pudo exportar.", {
                color: "red",
                title: "No se pudo exportar",
                showTime: 4000,
                type: "float",
            });
        } finally {
            setExportando(false);
        }
    };

    // Como IncidentMoreActions: al cerrar con Escape o Tab, el foco vuelve al botón (el visible: hay uno para
    // teléfono y otro para escritorio) en lugar de perderse con la opción que desaparece.
    const cerrar = () => {
        setOpen(false);
        const botones = wrapperRef.current?.querySelectorAll<HTMLButtonElement>(":scope > button") ?? [];
        Array.from(botones).find((boton) => boton.offsetParent !== null)?.focus();
    };

    const titulo = exportando ? "Exportando…" : "Exportar";
    const toggle = () => setOpen((value) => !value);

    return (
        <div ref={wrapperRef} className="relative shrink-0">
            {/* En teléfono solo el ícono, como los demás botones del encabezado. */}
            <Button size="md" variant="subtle" icon={<LuDownload />} ariaLabel={titulo} tooltip={tooltip ?? titulo} disabled={disabled || exportando}
                className="sm:hidden" onClick={toggle} />
            <Button size="md" variant="subtle" icon={<LuDownload />} title={titulo} tooltip={tooltip} disabled={disabled || exportando}
                className="max-sm:hidden" onClick={toggle} />
            {open &&
                <div className="absolute right-0 top-full z-20 mt-2">
                    {/* El aviso también va en el nombre del menú: al abrirlo, el foco pasa a la opción y no se leería. */}
                    {aviso &&
                        <p className="mb-2 w-50 rounded-2xl bg-surface px-4 py-3 text-caption text-ink-muted shadow-float">{aviso}</p>
                    }
                    <OptionsMenu id={menuId} ariaLabel={["Formato de exportación", aviso].filter(Boolean).join(". ")} onClose={cerrar}>
                        <OptionsTile id="csv" title="CSV (Excel, UTF-8)" onClick={() => void descargar("csv")} />
                        <OptionsTile id="xlsx" title="XLSX" onClick={() => void descargar("xlsx")} />
                    </OptionsMenu>
                </div>
            }
        </div>
    );
}
