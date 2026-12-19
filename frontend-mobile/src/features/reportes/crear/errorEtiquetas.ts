import { ApiError, ErrorRed } from '@/lib/http';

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
  if (error instanceof ApiError && error.status === 400) {
    //Un administrador cambio el catalogo mientras se llenaba el formulario: reintentar fallaria igual
    return { mensaje: 'Tu reporte se envió, pero algunas etiquetas ya no están disponibles.', reintentable: false };
  }
  if (error instanceof ApiError && error.status === 401) {
    return { mensaje: 'Tu reporte se envió, pero tu sesión expiró y no se guardaron sus etiquetas.', reintentable: false };
  }
  return { mensaje: 'Tu reporte se envió, pero no se pudieron guardar sus etiquetas.', reintentable: true };
}
