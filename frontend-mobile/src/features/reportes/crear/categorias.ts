import type { CategoriaUI } from '@/features/categorias/categorias';
import type { CategoriaReporte } from '@/types/api';
import type { EstadoDatos } from '@/lib/estados';

export const CATEGORIA_LABEL: Record<CategoriaReporte, string> = {
  socavon: 'Socavón',
  peligro: 'Peligro',
  drenaje: 'Drenaje',
  luz: 'Luz',
  deslave: 'Deslave',
  arbol: 'Árbol',
  inundacion: 'Inundación',
  incendio: 'Incendio',
  servicios: 'Servicios',
  otro: 'Otro',
};

/** Etiqueta de una categoría; un slug que la app aún no conoce (una nueva del backend) se muestra con mayúscula inicial. */
export const etiquetaDeCategoria = (categoria: CategoriaReporte): string =>
  CATEGORIA_LABEL[categoria] ?? categoria.charAt(0).toUpperCase() + categoria.slice(1);

// Orden de las categorías en el diseño de "Reportar un incidente" (Figma). Las cuatro primeras van en la
// hoja y "+ Ver mas" muestra todas. Las demás categorías activas del backend (incendio, o una nueva) van
// después: ver `categoriasDelPicker`.
export const CATEGORIAS_PICKER: CategoriaReporte[] = [
  'inundacion',
  'deslave',
  'arbol',
  'socavon',
  'luz',
  'drenaje',
];
export const CATEGORIAS_VISIBLES = 4;

/** Categorías que se ofrecen al reportar: las del Figma que sigan activas en el catálogo del backend, en su
 * orden, y después el resto de las activas (por id). Así una categoría nueva aparece sin tocar la app. */
export function categoriasDelPicker(catalogo: readonly CategoriaUI[]): CategoriaReporte[] {
  const activas = catalogo.map((c) => c.slug);
  const delFigma = CATEGORIAS_PICKER.filter((c) => activas.includes(c));
  return [...delFigma, ...activas.filter((c) => !delFigma.includes(c))];
}

/**
 * Selección única: el backend solo admite una categoría por reporte. Tocar otra reemplaza a la
 * elegida; tocar la ya elegida la deselecciona (así se puede limpiar). Devuelve 0 o 1 elemento.
 */
export const elegirCategoria = (actual: CategoriaReporte[], categoria: CategoriaReporte): CategoriaReporte[] =>
  actual.length === 1 && actual[0] === categoria ? [] : [categoria];

//Aplica elegirCategoria y vacia las etiquetas, ninguna se marca sola ni pasa de una categoria a otra
export function cambiarCategoria(
  form: { categorias: CategoriaReporte[]; tags: number[] },
  categoria: CategoriaReporte,
): { categorias: CategoriaReporte[]; tags: number[] } {
  return { categorias: elegirCategoria(form.categorias, categoria), tags: [] };
}

//Como va la carga del catalogo de etiquetas
export type EstadoCatalogo = Exclude<EstadoDatos, 'vacio'>;

//Texto cuando no hay etiquetas que mostrar: distingue sin categoria, catalogo cargando o con error, y categoria sin etiquetas
export function mensajeSinEtiquetas(hayCategoria: boolean, estado: EstadoCatalogo): string {
  if (!hayCategoria) return 'Elige qué está pasando para ver etiquetas sugeridas.';
  if (estado === 'cargando') return 'Cargando etiquetas...';
  if (estado === 'sin-conexion') return 'Sin conexión a internet. Las etiquetas aparecerán al volver la red.';
  if (estado === 'error') return 'No se pudieron cargar las etiquetas. Toca para reintentar.';
  return 'Esta categoría no tiene etiquetas sugeridas.';
}

//Maximo de etiquetas que acepta PUT /reportes/{id}/tags en una sola peticion
export const MAX_ETIQUETAS = 20;

//Marca o desmarca una etiqueta; con MAX_ETIQUETAS marcadas ya no agrega mas, pero siempre deja desmarcar
export function alternarEtiqueta(marcadas: number[], tagId: number): number[] {
  if (marcadas.includes(tagId)) return marcadas.filter((t) => t !== tagId);
  return marcadas.length >= MAX_ETIQUETAS ? marcadas : [...marcadas, tagId];
}

//Deja solo las marcadas que siguen en el catalogo de la categoria, sin catalogo cargado (null) no quita ninguna
export function etiquetasVigentes(marcadas: number[], catalogo: readonly { id: number }[] | null): number[] {
  if (!catalogo) return marcadas;
  const ids = new Set(catalogo.map((t) => t.id));
  return marcadas.filter((id) => ids.has(id));
}

//Etiquetas que se ven con informacion adicional contraida
export const ETIQUETAS_VISIBLES = 4;

//Contraida muestra las primeras y las marcadas que queden fuera, con todas el catalogo completo
export function etiquetasVisibles<T extends { id: number }>(
  catalogo: readonly T[],
  marcadas: readonly number[],
  todas: boolean,
): T[] {
  if (todas) return [...catalogo];
  return catalogo.filter((t, i) => i < ETIQUETAS_VISIBLES || marcadas.includes(t.id));
}

/**
 * Categorías de la grilla compacta. Si la elegida no está entre las visibles (se eligió desde
 * "+ Ver mas"), toma el último lugar para que siga viéndose seleccionada.
 */
export function categoriasVisibles(
  elegidas: CategoriaReporte[],
  lista: CategoriaReporte[] = CATEGORIAS_PICKER,
): CategoriaReporte[] {
  const base = lista.slice(0, CATEGORIAS_VISIBLES);
  const fuera = elegidas.find((c) => !base.includes(c));
  return fuera ? [...base.slice(0, CATEGORIAS_VISIBLES - 1), fuera] : base;
}

/** Convierte guiones bajos en espacios y pone en mayúscula la primera letra de la etiqueta. */
export function etiquetaLabel(tag: string): string {
  const texto = tag.replaceAll('_', ' ');
  return texto.charAt(0).toUpperCase() + texto.slice(1);
}

export function tituloReporte(categoria: CategoriaReporte, direccion: string | null): string {
  const label = etiquetaDeCategoria(categoria);
  // Solo la calle: la dirección completa ("calle, ciudad") no cabe en el título.
  const lugar = direccion?.split(',')[0].trim();
  return lugar ? `${label} en ${lugar}` : label;
}
