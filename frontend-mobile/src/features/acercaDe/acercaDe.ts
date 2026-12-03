import type { DocumentoLegal, IdDocumentoLegal } from './legal';

/** Datos de la pantalla "Acerca de". Lo que falte queda fuera de la pantalla en vez de mostrar un hueco. */
export interface InfoAcercaDe {
  /** Nombres del equipo, en el orden en que se muestran al desplegar "Equipo". */
  integrantes: string[];
  correoContacto?: string;
}

// Pendiente del equipo: el correo de contacto.
export const INFO_ACERCA_DE: InfoAcercaDe = {
  integrantes: [
    'Alexander Arellano Odabachea',
    'José Antonio López Monroy',
    'Adolfo Delgado Cambray',
    'Alan Torres Cardona',
    'Diego Sebastián Peralta Martínez',
    'Diego Andrey López Camal',
    'Juan Daniel González Reyes',
    'Bruce Ángel Cervantes Sandoval',
    'André Arturo González Zamora',
    'José Antonio Acosta Libreros',
    'Kenneth Armenta Ibarra',
  ],
};

/** Ícono de Feather de cada fila; se nombra aquí para no cargar @expo/vector-icons en los tests. */
export type IconoEnlace = 'file-text' | 'shield' | 'mail';

export type DestinoEnlace = { tipo: 'documento'; id: IdDocumentoLegal } | { tipo: 'url'; url: string };

export interface EnlaceAcercaDe {
  id: 'terminos' | 'privacidad' | 'contacto';
  titulo: string;
  subtitulo?: string;
  icono: IconoEnlace;
  destino: DestinoEnlace;
}

const tieneTexto = (doc: DocumentoLegal | undefined): doc is DocumentoLegal =>
  !!doc && doc.secciones.some((s) => s.parrafos.some((p) => p.trim() !== ''));

/** Filas de "Legal y contacto", solo las que tienen a dónde llevar. */
export function enlacesAcercaDe(
  info: InfoAcercaDe,
  documentos: Partial<Record<IdDocumentoLegal, DocumentoLegal>>,
): EnlaceAcercaDe[] {
  const enlaces: EnlaceAcercaDe[] = [];
  if (tieneTexto(documentos.terminos)) {
    enlaces.push({ id: 'terminos', titulo: documentos.terminos.titulo, icono: 'file-text', destino: { tipo: 'documento', id: 'terminos' } });
  }
  if (tieneTexto(documentos.privacidad)) {
    enlaces.push({ id: 'privacidad', titulo: documentos.privacidad.titulo, icono: 'shield', destino: { tipo: 'documento', id: 'privacidad' } });
  }
  const correo = info.correoContacto?.trim();
  if (correo) {
    enlaces.push({ id: 'contacto', titulo: 'Contacto', subtitulo: correo, icono: 'mail', destino: { tipo: 'url', url: `mailto:${correo}` } });
  }
  return enlaces;
}

/** Los nombres sin vacíos ni espacios sobrantes, en el mismo orden. */
export function integrantesVisibles(integrantes: string[]): string[] {
  return integrantes.map((n) => n.trim()).filter((n) => n !== '');
}

/** "Versión 1.0.0", o `undefined` si la configuración de Expo no trae la versión. */
export function textoVersion(version: string | null | undefined): string | undefined {
  const limpia = version?.trim();
  return limpia ? `Versión ${limpia}` : undefined;
}

export function textoCopyright(anio: number): string {
  return `© ${anio} Club TECLA · UABC`;
}
