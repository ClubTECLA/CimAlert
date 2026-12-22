import { ApiError, ErrorRed } from '@/lib/http';
import { CatalogoCambio } from './guardarEtiquetas';

//El reporte ya existe pero sus etiquetas no se guardaron; reintentable indica si vale la pena ofrecer Reintentar
export interface ErrorEtiquetas {
  mensaje: string;
  reintentable: boolean;
}

//Traduce el fallo de PUT /reportes/{id}/tags a un aviso para el usuario, sin el texto tecnico del servidor
export function errorDeEtiquetas(error: unknown): ErrorEtiquetas {
  if (error instanceof ErrorRed) {
    return { mensaje: 'Tu reporte se envió, pero sin conexión no se guardaron sus etiquetas.', reintentable: true };
  }
  if (error instanceof CatalogoCambio) {
    return { mensaje: 'Tu reporte se envió, pero no se guardaron sus etiquetas porque algunas ya no están disponibles.', reintentable: true };
  }
  if (error instanceof ApiError && error.status === 400) {
    //El catalogo actual no explica el rechazo (guardarEtiquetas no encontro etiquetas borradas): reintentar fallaria igual
    return { mensaje: 'Tu reporte se envió, pero no se guardaron sus etiquetas porque algunas ya no están disponibles.', reintentable: false };
  }
  if (error instanceof ApiError && error.status === 401) {
    return { mensaje: 'Tu reporte se envió, pero tu sesión expiró y no se guardaron sus etiquetas.', reintentable: false };
  }
  return { mensaje: 'Tu reporte se envió, pero no se pudieron guardar sus etiquetas.', reintentable: true };
}

//Aviso cuando un administrador borro etiquetas marcadas: dice si se guardaron las demas o si no quedo ninguna
export function avisoDeDescartadas(quedanEtiquetas: boolean): ErrorEtiquetas {
  return {
    mensaje: quedanEtiquetas
      ? 'Tu reporte se envió, pero algunas etiquetas ya no están disponibles y se quitaron.'
      : 'Tu reporte se envió, pero las etiquetas que marcaste ya no están disponibles.',
    reintentable: false,
  };
}
