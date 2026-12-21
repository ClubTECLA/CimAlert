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

//Borraron otra etiqueta entre que se pidio el catalogo y se reenvio la lista: reintentar vuelve a pedir el catalogo
export class CatalogoCambio extends Error {}

//Se cerro la sesion o se entro con otra cuenta antes de reenviar: las etiquetas no son de la cuenta actual
export class SesionCambio extends Error {}

interface Dependencias {
  actualizarTags: (reporteId: string, tagIds: number[]) => Promise<Reporte>;
  //Pide el catalogo al backend, nunca el que esta en cache
  pedirCatalogo: () => Promise<IncidenteApi[]>;
  //Si sigue activa la sesion que marco las etiquetas (renovar el token no la cambia)
  sesionVigente: () => boolean;
}

//Guarda las etiquetas del reporte. El backend rechaza la lista completa (400) si un administrador borro alguna mientras
//se llenaba el formulario: entonces se pide el catalogo actual, se quitan las que ya no existen y se envia el resto una vez mas
export async function guardarEtiquetas(
  { reporteId, incidenteId, categoria, tagIds }: { reporteId: string; incidenteId: number | null; categoria: string; tagIds: number[] },
  { actualizarTags, pedirCatalogo, sesionVigente }: Dependencias,
): Promise<ResultadoEtiquetas> {
  try {
    return { reporte: await actualizarTags(reporteId, tagIds), descartadas: 0 };
  } catch (err) {
    if (!(err instanceof ApiError) || err.status !== 400) throw err;

    //Por id: un administrador pudo renombrar la categoria en el mismo cambio en que borro la etiqueta
    const incidente = (await pedirCatalogo()).find((i) => (incidenteId !== null ? i.id === incidenteId : i.nombre === categoria));
    const vigentes = etiquetasVigentes(tagIds, incidente?.tags ?? null);
    const descartadas = tagIds.length - vigentes.length;
    //El rechazo no fue por etiquetas borradas (o la categoria no viene en el catalogo): repetir fallaria igual
    if (descartadas === 0) throw err;
    if (vigentes.length === 0) return { reporte: null, descartadas };
    //La peticion sale con el token de la sesion actual: sin esto se guardarian a nombre de otra cuenta
    if (!sesionVigente()) throw new SesionCambio();
    try {
      return { reporte: await actualizarTags(reporteId, vigentes), descartadas };
    } catch (segundo) {
      throw segundo instanceof ApiError && segundo.status === 400 ? new CatalogoCambio() : segundo;
    }
  }
}
