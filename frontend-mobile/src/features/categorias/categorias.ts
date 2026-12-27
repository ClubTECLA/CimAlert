import { colors } from '@/theme/colors';
import type { IncidenteApi } from '../reportes/mappers';

/** Categoría tal como la pinta la UI. La fuente de verdad es el catálogo del backend (`GET /incidentes`). */
export interface CategoriaUI {
  /** `incidentes.nombre` del backend: luz, socavon, arbol, drenaje, deslave, inundacion, incendio… */
  slug: string;
  id: number;
  etiqueta: string;
  /** '#RRGGBB' del backend. */
  color: string;
  /** Clave del icono en el backend; ausente en el respaldo local, donde coincide con el slug. */
  icono?: string;
}

/** Iconos del sistema: el backend solo manda su clave y la app los dibuja (`iconosCategoria.ts`, los mismos de la web). */
export const ICONOS_LOCALES = ['socavon', 'drenaje', 'luz', 'deslave', 'arbol', 'inundacion', 'incendio'] as const;
export type IconoCategoria = (typeof ICONOS_LOCALES)[number] | 'generico';

export interface CategoriaResuelta {
  etiqueta: string;
  color: string;
  /** Un icono del sistema, 'generico' o la clave de uno subido, que se pinta con su imagen (`urlImagenIcono`). */
  icono: string;
}

/** Activas, en el orden del backend (por id). */
export function categoriasDeCatalogo(incidentes: IncidenteApi[]): CategoriaUI[] {
  return incidentes
    .filter((i) => i.esta_activo)
    .map((i) => ({ slug: i.nombre, id: i.id, etiqueta: i.etiqueta, color: i.color, icono: i.icono }))
    .sort((a, b) => a.id - b.id);
}

// Respaldo mientras el catálogo no carga (o falla): las categorías sembradas en el backend (las 6 del picker del Figma e incendio),
// con etiquetas y colores del backend. Así la hoja de filtros nunca sale vacía ni espera un spinner.
export const CATEGORIAS_RESPALDO: readonly CategoriaUI[] = [
  { slug: 'inundacion', id: 6, etiqueta: 'Inundación', color: '#1E88E5' },
  { slug: 'deslave', id: 5, etiqueta: 'Deslave', color: '#E65100' },
  { slug: 'drenaje', id: 4, etiqueta: 'Drenaje', color: '#00897B' },
  { slug: 'arbol', id: 3, etiqueta: 'Árbol', color: '#2E7D32' },
  { slug: 'socavon', id: 2, etiqueta: 'Socavón', color: '#8D6E63' },
  { slug: 'luz', id: 1, etiqueta: 'Luz', color: '#F5C518' },
  { slug: 'incendio', id: 7, etiqueta: 'Incendio', color: '#D32F2F' },
];

/** Catálogo del backend; el respaldo local solo mientras no hay respuesta (carga o falló). Una respuesta vacía se respeta. */
export const categoriasORespaldo = (incidentes: IncidenteApi[] | undefined): CategoriaUI[] =>
  incidentes ? categoriasDeCatalogo(incidentes) : [...CATEGORIAS_RESPALDO];

/** Icono que la app dibuja por sí misma; los demás son subidos y vienen como imagen. */
export const esIconoDelSistema = (icono: string): icono is IconoCategoria =>
  icono === 'generico' || (ICONOS_LOCALES as readonly string[]).includes(icono);

/** Claves de los iconos subidos que usa el catálogo, sin repetir. */
export const iconosSubidos = (catalogo: readonly CategoriaUI[]): string[] =>
  [...new Set(catalogo.flatMap(({ icono }) => (icono && !esIconoDelSistema(icono) ? [icono] : [])))];

/** El catálogo con el icono genérico en las categorías cuyo icono subido no está en `descargados`. */
export const catalogoConIconos = (catalogo: readonly CategoriaUI[], descargados: readonly string[]): CategoriaUI[] =>
  catalogo.map((c) =>
    c.icono && !esIconoDelSistema(c.icono) && !descargados.includes(c.icono) ? { ...c, icono: 'generico' } : c,
  );

// Sin la clave del backend (respaldo local o backend anterior) el icono es el del slug, si la app lo tiene.
const iconoDelSlug = (slug: string | undefined): string =>
  slug !== undefined && esIconoDelSistema(slug) ? slug : 'generico';

/** Solo el icono de una categoría, aunque no esté en el catálogo (p. ej. un reporte de una ya desactivada). */
export const iconoDeCategoria = (slug: string | undefined, catalogo: readonly CategoriaUI[]): string =>
  catalogo.find((c) => c.slug === slug)?.icono ?? iconoDelSlug(slug);

/** Etiqueta, color e icono del catálogo. Slug ausente, 'otro' o desconocido: Otro / gris / genérico. */
export function resolverCategoria(slug: string | undefined, catalogo: readonly CategoriaUI[]): CategoriaResuelta {
  const categoria = slug === undefined ? undefined : catalogo.find((c) => c.slug === slug);
  if (!categoria) return { etiqueta: 'Otro', color: colors.textMuted, icono: 'generico' };
  return {
    etiqueta: categoria.etiqueta,
    color: categoria.color,
    icono: categoria.icono ?? iconoDelSlug(categoria.slug),
  };
}
