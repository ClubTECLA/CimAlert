import { ApiError } from '@/lib/http';
import type { Reporte } from '@/types/api';
import type { IncidenteApi } from '../mappers';
import { etiquetasVigentes } from './categorias';

export interface ResultadoEtiquetas {
  //Reporte ya con sus etiquetas, null si ninguna seguia en el catalogo y no se guardo nada
  reporte: Reporte | null;
  //Cuantas etiquetas se quitaron porque ya no existen
  descartadas: number;
}

interface Dependencias {
  actualizarTags: (reporteId: string, tagIds: number[]) => Promise<Reporte>;
  //Pide el catalogo al backend, nunca el que esta en cache
  pedirCatalogo: () => Promise<IncidenteApi[]>;
}

//Guarda las etiquetas del reporte. El backend rechaza la lista completa (400) si un administrador borro alguna mientras
//se llenaba el formulario: entonces se pide el catalogo actual, se quitan las que ya no existen y se envia el resto una vez mas
export async function guardarEtiquetas(
  { reporteId, categoria, tagIds }: { reporteId: string; categoria: string; tagIds: number[] },
  { actualizarTags, pedirCatalogo }: Dependencias,
): Promise<ResultadoEtiquetas> {
  try {
    return { reporte: await actualizarTags(reporteId, tagIds), descartadas: 0 };
  } catch (err) {
    if (!(err instanceof ApiError) || err.status !== 400) throw err;

    const incidente = (await pedirCatalogo()).find((i) => i.nombre === categoria);
    const vigentes = etiquetasVigentes(tagIds, incidente?.tags ?? null);
    const descartadas = tagIds.length - vigentes.length;
    //El rechazo no fue por etiquetas borradas (o la categoria ya no viene en el catalogo): repetir fallaria igual
    if (descartadas === 0) throw err;
    if (vigentes.length === 0) return { reporte: null, descartadas };
    return { reporte: await actualizarTags(reporteId, vigentes), descartadas };
  }
}
