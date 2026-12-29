import type { EstadoVisible } from '@/features/reportes/estadoVisible';

/** Slug de la categoría (`incidentes.nombre` del backend: luz, socavon, incendio…); 'otro' si no se conoce. */
export type CategoriaReporte = string;

/** El estado que se muestra. 'descartado' no se muestra: solo llega en el detalle, las listas excluyen esos reportes. */
export type StatusReporte = EstadoVisible | 'descartado';

export interface Usuario {
  id: string;
  nombre: string;
  email: string;
  telefono?: string;
}

/** Una foto del reporte y quién la subió (el detalle trae las de todos; la pantalla muestra solo la propia). */
export interface FotoDeReporte {
  url: string;
  user_id: string;
}

export interface Reporte {
  id: string;
  titulo: string;
  /** Un reporte puede describir varios eventos a la vez (p. ej. inundación + árbol caído). */
  categorias: CategoriaReporte[];
  tags: string[];
  lat: number;
  lng: number;
  direccion?: string;
  //ID de la dependencia responsable, null si no tiene
  dependencia_id?: string | null;
  image_url?: string;
  fotos?: FotoDeReporte[];
  status: StatusReporte;
  upvotes: number;
  user_id: string;
  created_at: string;
}

export interface Comentario {
  id: number;
  reporte_id: string;
  user_id: string;
  comentario: string;
  created_at: string;
}

/** Lo que la tarjeta del reporte necesita pintar (Figma 22). `autor` es "Anónimo" para un ciudadano y el
 * nombre del rol para un rol oficial; nunca el nombre de usuario. */
export interface ComentarioConAutor extends Comentario {
  autor: string;
  es_oficial?: boolean;
}

export interface CrearReporteRequest {
  titulo: string;
  categorias: CategoriaReporte[];
  //IDs de las etiquetas del catalogo (GET /incidentes) que marco el usuario
  tags: number[];
  lat: number;
  lng: number;
  direccion?: string;
}
