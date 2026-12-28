import { env } from '@/lib/env';

/** Imagen de un icono subido: PNG de 104 x 104, blanco con transparencia. Es pública y no cambia nunca. */
export const urlImagenIcono = (icono: string): string => `${env.apiUrl}/iconos/${encodeURIComponent(icono)}/imagen`;
