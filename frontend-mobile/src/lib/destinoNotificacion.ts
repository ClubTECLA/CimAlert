// Lo que viaja en `content.data` de cada notificación local, para saber a dónde llevar al usuario
// cuando la toca. Sin dependencias nativas para poder probarlo con vitest.

//Alerta de zona de peligro: se abre el mapa con la tarjeta del reporte.
export interface DatosZona {
  tipo: 'zona';
  reporteId: string;
  titulo: string;
  lat: number;
  lng: number;
}

//Cambio de estado de un reporte propio: se abre su detalle en "Mis reportes".
export interface DatosMiReporte {
  tipo: 'mi_reporte';
  reporteId: string;
}

export type DatosNotificacion = DatosZona | DatosMiReporte;

const esTexto = (v: unknown): v is string => typeof v === 'string' && v.length > 0;
const esNumero = (v: unknown): v is number => typeof v === 'number' && Number.isFinite(v);

// Valida content.data. Devuelve null si no es una notificación de CimAlert o le faltan campos.
// No valida que el reporte exista ni que la ubicación sea válida.
export function leerDatosNotificacion(data: unknown): DatosNotificacion | null {
  if (typeof data !== 'object' || data === null) return null;
  const d = data as Record<string, unknown>;
  if (!esTexto(d.reporteId)) return null;

  if (d.tipo === 'zona' && esNumero(d.lat) && esNumero(d.lng)) {
    return { tipo: 'zona', reporteId: d.reporteId, titulo: esTexto(d.titulo) ? d.titulo : 'Incidente', lat: d.lat, lng: d.lng };
  }
  if (d.tipo === 'mi_reporte') return { tipo: 'mi_reporte', reporteId: d.reporteId };
  return null;
}
