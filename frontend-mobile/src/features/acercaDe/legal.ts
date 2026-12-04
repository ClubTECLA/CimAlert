export type IdDocumentoLegal = 'terminos' | 'privacidad';

export interface SeccionLegal {
  titulo: string;
  parrafos: string[];
}

export interface DocumentoLegal {
  titulo: string;
  /** Mientras sea `true`, la pantalla avisa que el texto aún no está aprobado. */
  borrador: boolean;
  secciones: SeccionLegal[];
}

// BORRADOR: textos escritos a partir de lo que la app hace hoy, sin revisión legal. El equipo debe
// revisarlos y aprobarlos antes de publicar; al aprobarlos, cambiar `borrador` a `false`.
export const DOCUMENTOS_LEGALES: Record<IdDocumentoLegal, DocumentoLegal> = {
  terminos: {
    titulo: 'Términos de servicio',
    borrador: true,
    secciones: [
      {
        titulo: 'Qué es CimAlert',
        parrafos: [
          'CimAlert es una app del Club TECLA de la UABC para reportar incidentes en Tijuana, consultar los reportes de otras personas, recibir alertas de lo que pasa cerca y encontrar centros de apoyo y refugios.',
        ],
      },
      {
        titulo: 'No es un servicio de emergencias',
        parrafos: [
          'CimAlert no reemplaza a los servicios de emergencia. Los reportes no se envían al 911 ni a ninguna autoridad. Si tú u otra persona están en peligro, llama al 911.',
        ],
      },
      {
        titulo: 'Tus reportes',
        parrafos: [
          'Al publicar un reporte, su ubicación, descripción, fotos y videos son visibles para otras personas en el mapa. Publica solo información verdadera y que tengas derecho a compartir.',
          'No publiques datos personales de terceros ni contenido ofensivo, violento o falso. El equipo puede ocultar o descartar reportes y comentarios que no cumplan estas reglas.',
        ],
      },
      {
        titulo: 'Tu cuenta',
        parrafos: [
          'Eres responsable de lo que se publique desde tu cuenta y de mantener tu contraseña en privado. Puedes usar la app como invitado, con funciones limitadas.',
        ],
      },
      {
        titulo: 'Sin garantías',
        parrafos: [
          'La información del mapa viene de las personas que reportan y puede estar incompleta o desactualizada. Úsala como referencia, no como fuente oficial.',
        ],
      },
    ],
  },
  privacidad: {
    titulo: 'Aviso de privacidad',
    borrador: true,
    secciones: [
      {
        titulo: 'Datos de tu cuenta',
        parrafos: [
          'Al registrarte guardamos tu correo y tu nombre de usuario. Tu contraseña se guarda cifrada; nadie del equipo puede leerla.',
        ],
      },
      {
        titulo: 'Tus reportes',
        parrafos: [
          'Cuando reportas un incidente guardamos su ubicación, categoría, descripción, las fotos o videos que agregues y los comentarios. Esta información es pública dentro de la app para que otras personas estén al tanto.',
        ],
      },
      {
        titulo: 'Tu ubicación',
        parrafos: [
          'Usamos la ubicación de tu teléfono para centrar el mapa, ubicar tus reportes y, si lo permites, avisarte de incidentes cercanos aunque la app esté cerrada. Para eso la app consulta los incidentes de tu zona.',
          'El radio de alertas y tus preferencias se guardan en tu teléfono. Puedes quitar el permiso de ubicación en cualquier momento desde los ajustes del teléfono.',
        ],
      },
      {
        titulo: 'Para qué usamos tus datos',
        parrafos: [
          'Solo para que la app funcione: mostrar el mapa, publicar y dar seguimiento a los reportes, enviarte alertas y recuperar tu contraseña. No vendemos ni compartimos tus datos con terceros.',
        ],
      },
    ],
  },
};
