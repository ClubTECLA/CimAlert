import { describe, expect, it } from 'vitest';
import { colors } from '@/theme/colors';
import type { IncidenteApi } from '../reportes/mappers';
import {
  CATEGORIAS_RESPALDO,
  categoriasDeCatalogo,
  categoriasORespaldo,
  catalogoConIconos,
  iconoDeCategoria,
  iconosSubidos,
  resolverCategoria,
  type CategoriaUI,
} from './categorias';

function incidente(id: number, nombre: string, etiqueta: string, color: string, activo = true): IncidenteApi {
  return { id, nombre, etiqueta, tiempo_limite: 60, radio: 100, color, tags: [], esta_activo: activo };
}

describe('categoriasDeCatalogo', () => {
  it('mapea slug, id, etiqueta y color del backend', () => {
    expect(categoriasDeCatalogo([incidente(1, 'luz', 'Luz', '#F5C518')])).toEqual([
      { slug: 'luz', id: 1, etiqueta: 'Luz', color: '#F5C518' },
    ]);
  });

  it('descarta los incidentes inactivos', () => {
    const lista = categoriasDeCatalogo([
      incidente(1, 'luz', 'Luz', '#F5C518'),
      incidente(2, 'socavon', 'Socavón', '#8D6E63', false),
    ]);
    expect(lista.map((c) => c.slug)).toEqual(['luz']);
  });

  it('conserva el orden del backend (por id), sin reordenar alfabéticamente', () => {
    const lista = categoriasDeCatalogo([
      incidente(3, 'arbol', 'Árbol', '#2E7D32'),
      incidente(1, 'luz', 'Luz', '#F5C518'),
      incidente(2, 'socavon', 'Socavón', '#8D6E63'),
    ]);
    expect(lista.map((c) => c.id)).toEqual([1, 2, 3]);
  });

  it('no muta la entrada', () => {
    const entrada = [incidente(2, 'b', 'B', '#000000'), incidente(1, 'a', 'A', '#111111')];
    const antes = JSON.stringify(entrada);
    categoriasDeCatalogo(entrada);
    expect(JSON.stringify(entrada)).toBe(antes);
  });

  it('un catálogo vacío da una lista vacía', () => {
    expect(categoriasDeCatalogo([])).toEqual([]);
  });
});

describe('categoriasORespaldo', () => {
  it('sin datos (aún carga o falló): el respaldo local', () => {
    expect(categoriasORespaldo(undefined)).toEqual([...CATEGORIAS_RESPALDO]);
  });

  it('con datos: el catálogo del backend', () => {
    expect(categoriasORespaldo([incidente(1, 'luz', 'Luz', '#F5C518')]).map((c) => c.slug)).toEqual(['luz']);
  });

  it('un catálogo que llegó vacío o sin activas se respeta: no se ofrecen categorías que el backend ya no acepta', () => {
    expect(categoriasORespaldo([])).toEqual([]);
    expect(categoriasORespaldo([incidente(1, 'luz', 'Luz', '#F5C518', false)])).toEqual([]);
  });
});

describe('CATEGORIAS_RESPALDO', () => {
  it('son las categorías del backend (las 6 del picker más incendio) con sus colores', () => {
    expect(CATEGORIAS_RESPALDO.map((c) => c.slug)).toEqual([
      'inundacion',
      'deslave',
      'drenaje',
      'arbol',
      'socavon',
      'luz',
      'incendio',
    ]);
    expect(CATEGORIAS_RESPALDO.find((c) => c.slug === 'incendio')?.color).toBe('#D32F2F');
    expect(CATEGORIAS_RESPALDO.find((c) => c.slug === 'luz')?.color).toBe('#F5C518');
    expect(CATEGORIAS_RESPALDO.find((c) => c.slug === 'arbol')?.etiqueta).toBe('Árbol');
  });
});

describe('icono del backend', () => {
  const SUBIDO = '1b671a64-40d5-491e-99b0-da01ff1f3341';
  const lista = categoriasDeCatalogo([
    { ...incidente(1, 'luz', 'Alumbrado', '#F5C518'), icono: 'incendio' },
    { ...incidente(8, 'ruido', 'Ruido', '#6A1B9A'), icono: SUBIDO },
    { ...incidente(9, 'arbol', 'Árbol', '#2E7D32'), icono: 'generico' },
  ]);

  it('manda sobre el del slug, sea del sistema, subido o genérico', () => {
    expect(resolverCategoria('luz', lista).icono).toBe('incendio');
    expect(resolverCategoria('ruido', lista).icono).toBe(SUBIDO);
    expect(resolverCategoria('arbol', lista).icono).toBe('generico');
  });

  it('iconoDeCategoria usa el del slug si la categoría no está en el catálogo', () => {
    expect(iconoDeCategoria('ruido', lista)).toBe(SUBIDO);
    expect(iconoDeCategoria('socavon', lista)).toBe('socavon');
    expect(iconoDeCategoria('marciano', lista)).toBe('generico');
    expect(iconoDeCategoria(undefined, lista)).toBe('generico');
  });

  it('un icono subido sin descargar se cambia por el genérico', () => {
    expect(iconosSubidos([...lista, lista[1]])).toEqual([SUBIDO]);
    expect(catalogoConIconos(lista, []).map((c) => c.icono)).toEqual(['incendio', 'generico', 'generico']);
    expect(catalogoConIconos(lista, [SUBIDO])).toEqual(lista);
  });
});

describe('resolverCategoria', () => {
  const catalogo: CategoriaUI[] = [
    { slug: 'luz', id: 1, etiqueta: 'Luz', color: '#F5C518' },
    { slug: 'incendio', id: 7, etiqueta: 'Incendio', color: '#D32F2F' },
    { slug: 'ruido', id: 8, etiqueta: 'Ruido', color: '#6A1B9A' },
  ];

  it('categoría del catálogo con icono local: etiqueta y color del backend, icono propio', () => {
    expect(resolverCategoria('luz', catalogo)).toEqual({ etiqueta: 'Luz', color: '#F5C518', icono: 'luz' });
  });

  it('la etiqueta y el color salen del catálogo, no de una paleta local', () => {
    const otro: CategoriaUI[] = [{ slug: 'luz', id: 1, etiqueta: 'Alumbrado', color: '#123456' }];
    expect(resolverCategoria('luz', otro)).toEqual({ etiqueta: 'Alumbrado', color: '#123456', icono: 'luz' });
  });

  it('incendio ya tiene icono propio, el mismo de la web', () => {
    expect(resolverCategoria('incendio', catalogo)).toEqual({
      etiqueta: 'Incendio',
      color: '#D32F2F',
      icono: 'incendio',
    });
  });

  it('categoría del catálogo sin icono local (una nueva): color del backend e icono genérico', () => {
    expect(resolverCategoria('ruido', catalogo)).toEqual({
      etiqueta: 'Ruido',
      color: '#6A1B9A',
      icono: 'generico',
    });
  });

  it('"otro" cae en Otro / gris neutro / icono genérico', () => {
    expect(resolverCategoria('otro', catalogo)).toEqual({
      etiqueta: 'Otro',
      color: colors.textMuted,
      icono: 'generico',
    });
  });

  it('un slug desconocido o ausente cae en el mismo respaldo', () => {
    const respaldo = { etiqueta: 'Otro', color: colors.textMuted, icono: 'generico' };
    expect(resolverCategoria('marciano', catalogo)).toEqual(respaldo);
    expect(resolverCategoria(undefined, catalogo)).toEqual(respaldo);
  });

  it('con catálogo vacío también cae en el respaldo', () => {
    expect(resolverCategoria('luz', [])).toEqual({ etiqueta: 'Otro', color: colors.textMuted, icono: 'generico' });
  });
});
