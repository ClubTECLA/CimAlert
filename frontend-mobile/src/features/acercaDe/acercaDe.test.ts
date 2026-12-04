import { describe, expect, it } from 'vitest';
import { enlacesAcercaDe, integrantesVisibles, textoCopyright, textoVersion } from './acercaDe';
import { DOCUMENTOS_LEGALES, type DocumentoLegal } from './legal';

const doc = (titulo: string, parrafo = 'Texto.'): DocumentoLegal => ({
  titulo,
  borrador: false,
  secciones: [{ titulo: 'Sección', parrafos: [parrafo] }],
});

describe('enlacesAcercaDe', () => {
  it('sin datos no muestra ninguna fila', () => {
    expect(enlacesAcercaDe({ integrantes: [] }, {})).toEqual([]);
  });

  it('un documento sin texto no aparece', () => {
    expect(enlacesAcercaDe({ integrantes: [] }, { terminos: doc('Términos', '  ') })).toEqual([]);
  });

  it('los documentos abren su pantalla y el contacto, el correo', () => {
    const enlaces = enlacesAcercaDe(
      { integrantes: [], correoContacto: ' equipo@ejemplo.mx ' },
      { terminos: doc('Términos de servicio'), privacidad: doc('Aviso de privacidad') },
    );
    expect(enlaces.map((e) => e.id)).toEqual(['terminos', 'privacidad', 'contacto']);
    expect(enlaces[0].destino).toEqual({ tipo: 'documento', id: 'terminos' });
    expect(enlaces[2]).toMatchObject({ subtitulo: 'equipo@ejemplo.mx', destino: { tipo: 'url', url: 'mailto:equipo@ejemplo.mx' } });
  });

  it('ignora un correo vacío', () => {
    expect(enlacesAcercaDe({ integrantes: [], correoContacto: ' ' }, {})).toEqual([]);
  });
});

describe('DOCUMENTOS_LEGALES', () => {
  it('ambos documentos tienen texto, así que sus filas se muestran', () => {
    const ids = enlacesAcercaDe({ integrantes: [] }, DOCUMENTOS_LEGALES).map((e) => e.id);
    expect(ids).toEqual(['terminos', 'privacidad']);
  });
});

describe('integrantesVisibles', () => {
  it('quita vacíos y espacios sin cambiar el orden', () => {
    expect(integrantesVisibles([' Ana ', '', '  ', 'Luis'])).toEqual(['Ana', 'Luis']);
  });
});

describe('textoVersion', () => {
  it('antepone "Versión"', () => {
    expect(textoVersion('1.0.0')).toBe('Versión 1.0.0');
  });

  it('no inventa una versión si no hay', () => {
    expect(textoVersion(undefined)).toBeUndefined();
    expect(textoVersion(null)).toBeUndefined();
    expect(textoVersion(' ')).toBeUndefined();
  });
});

describe('textoCopyright', () => {
  it('usa el año que recibe', () => {
    expect(textoCopyright(2026)).toBe('© 2026 Club TECLA · UABC');
  });
});
