import type { ComentarioConAutor, FotoDeReporte } from '@/types/api';

/** Id del usuario actual; `undefined` si es invitado. */
type MiId = string | undefined;

/** La foto que subió el usuario actual. Un invitado no tiene fotos propias. */
export const fotoPropia = (fotos: FotoDeReporte[] | undefined, miId: MiId): FotoDeReporte | undefined =>
  miId === undefined ? undefined : fotos?.find((f) => f.user_id === miId);

/** Los comentarios oficiales los ve todo el mundo; los de ciudadanos, solo su autor. */
export const comentariosVisibles = (comentarios: ComentarioConAutor[], miId: MiId): ComentarioConAutor[] =>
  comentarios.filter((c) => c.es_oficial === true || (miId !== undefined && c.user_id === miId));