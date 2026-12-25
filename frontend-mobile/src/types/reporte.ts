import type { EstadoVisible } from '@/features/reportes/estadoVisible';

export interface Reporte {
  id: string;
  titulo: string;
  estado: EstadoVisible;
  meta: string;           // "se unió a INC-2471" | "hoy 14:33" | "28 ago"
  imagenColor?: string;   // color de relleno del placeholder de la miniatura
}
