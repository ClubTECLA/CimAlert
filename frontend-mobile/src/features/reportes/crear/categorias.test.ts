import { describe, expect, it } from 'vitest';
import {
  CATEGORIAS_PICKER,
  CATEGORIAS_VISIBLES,
  cambiarCategoria,
  categoriasDelPicker,
  categoriasVisibles,
  elegirCategoria,
  etiquetaDeCategoria,
  etiquetasVisibles,
  alternarEtiqueta,
  etiquetasVigentes,
  mensajeSinEtiquetas,
  MAX_ETIQUETAS,
} from './categorias';
import type { CategoriaUI } from '@/features/categorias/categorias';

describe('elegirCategoria (selección única)', () => {
  it('elige la categoría cuando no había ninguna', () => {
    expect(elegirCategoria([], 'luz')).toEqual(['luz']);
  });

  it('reemplaza a la anterior en vez de sumarse', () => {
    expect(elegirCategoria(['luz'], 'drenaje')).toEqual(['drenaje']);
  });

  it('tocar la ya elegida la deselecciona', () => {
    expect(elegirCategoria(['luz'], 'luz')).toEqual([]);
  });

  it('nunca devuelve más de un elemento, aunque llegue un arreglo viejo con varios', () => {
    expect(elegirCategoria(['luz', 'arbol'], 'drenaje')).toEqual(['drenaje']);
    expect(elegirCategoria(['luz', 'arbol'], 'luz')).toEqual(['luz']);
  });
});

describe('cambiarCategoria', () => {
  it('al elegir la primera categoría no marca ninguna etiqueta', () => {
    expect(cambiarCategoria({ categorias: [], tags: [] }, 'luz')).toEqual({ categorias: ['luz'], tags: [] });
  });

  it('al cambiar de categoría vacía las etiquetas de la anterior', () => {
    expect(cambiarCategoria({ categorias: ['luz'], tags: [101, 102] }, 'drenaje')).toEqual({
      categorias: ['drenaje'],
      tags: [],
    });
  });

  it('al deseleccionar quita la categoría y sus etiquetas', () => {
    expect(cambiarCategoria({ categorias: ['luz'], tags: [101] }, 'luz')).toEqual({ categorias: [], tags: [] });
  });
});

describe('etiquetasVisibles', () => {
  const catalogo = [1, 2, 3, 4, 5, 6].map((id) => ({ id, nombre: `t${id}`, peso: 1 }));

  it('contraída muestra las primeras ETIQUETAS_VISIBLES', () => {
    expect(etiquetasVisibles(catalogo, [], false).map((t) => t.id)).toEqual([1, 2, 3, 4]);
  });

  it('contraída también muestra las marcadas que quedan fuera', () => {
    expect(etiquetasVisibles(catalogo, [6], false).map((t) => t.id)).toEqual([1, 2, 3, 4, 6]);
  });

  it('con "Ver mas" muestra todo el catálogo', () => {
    expect(etiquetasVisibles(catalogo, [], true)).toHaveLength(6);
  });

  it('sin catálogo no muestra nada', () => {
    expect(etiquetasVisibles([], [], false)).toEqual([]);
  });
});

describe('alternarEtiqueta', () => {
  it('marca una etiqueta que no estaba', () => {
    expect(alternarEtiqueta([101], 102)).toEqual([101, 102]);
  });

  it('desmarca una etiqueta que ya estaba', () => {
    expect(alternarEtiqueta([101, 102], 101)).toEqual([102]);
  });

  it('con el maximo marcado no agrega otra', () => {
    const llenas = Array.from({ length: MAX_ETIQUETAS }, (_, i) => i + 1);
    expect(alternarEtiqueta(llenas, 999)).toEqual(llenas);
  });

  it('con el maximo marcado si deja desmarcar', () => {
    const llenas = Array.from({ length: MAX_ETIQUETAS }, (_, i) => i + 1);
    expect(alternarEtiqueta(llenas, 1)).toHaveLength(MAX_ETIQUETAS - 1);
  });
});

describe('mensajeSinEtiquetas', () => {
  it('sin categoria pide elegir una', () => {
    expect(mensajeSinEtiquetas(false, 'listo')).toContain('Elige');
  });

  it('con el catalogo cargando no dice que no hay etiquetas', () => {
    expect(mensajeSinEtiquetas(true, 'cargando')).toContain('Cargando');
  });

  it('sin conexion avisa en vez de quedarse cargando', () => {
    expect(mensajeSinEtiquetas(true, 'sin-conexion')).toContain('Sin conexión');
  });

  it('con error ofrece reintentar', () => {
    expect(mensajeSinEtiquetas(true, 'error')).toContain('reintentar');
  });

  it('solo con el catalogo cargado dice que la categoria no tiene etiquetas', () => {
    expect(mensajeSinEtiquetas(true, 'listo')).toContain('no tiene etiquetas');
  });
});

describe('etiquetasVigentes', () => {
  const catalogo = [{ id: 101 }, { id: 102 }];

  it('quita las marcadas que ya no estan en el catalogo', () => {
    expect(etiquetasVigentes([101, 999, 102], catalogo)).toEqual([101, 102]);
  });

  it('sin catalogo cargado no quita ninguna', () => {
    expect(etiquetasVigentes([101, 999], null)).toEqual([101, 999]);
  });

  it('si ninguna sigue vigente queda vacio', () => {
    expect(etiquetasVigentes([999], catalogo)).toEqual([]);
  });
});

describe('categoriasVisibles', () => {
  const base = CATEGORIAS_PICKER.slice(0, CATEGORIAS_VISIBLES);

  it('sin elegida o con una elegida dentro de la grilla, no cambia nada', () => {
    expect(categoriasVisibles([])).toEqual(base);
    expect(categoriasVisibles(['deslave'])).toEqual(base);
  });

  it('si la elegida está fuera de la grilla, ocupa el último lugar para seguir visible', () => {
    const r = categoriasVisibles(['drenaje']);
    expect(r).toHaveLength(CATEGORIAS_VISIBLES);
    expect(r).toEqual([...base.slice(0, CATEGORIAS_VISIBLES - 1), 'drenaje']);
  });
});

const cat = (slug: string, id: number): CategoriaUI => ({ slug, id, etiqueta: slug, color: '#000000' });
// Catálogo del backend (por id): luz, socavón, árbol, drenaje, deslave, inundación e incendio.
const CATALOGO = [cat('luz', 1), cat('socavon', 2), cat('arbol', 3), cat('drenaje', 4), cat('deslave', 5), cat('inundacion', 6), cat('incendio', 7)];

describe('categoriasDelPicker', () => {
  it('las del Figma van primero y en su orden; las demás del catálogo, después', () => {
    expect(categoriasDelPicker(CATALOGO)).toEqual(['inundacion', 'deslave', 'arbol', 'socavon', 'luz', 'drenaje', 'incendio']);
  });

  it('incendio, que el catálogo trae y el Figma no, aparece en el picker', () => {
    expect(categoriasDelPicker(CATALOGO)).toContain('incendio');
  });

  it('una categoría nueva del backend se agrega al final, sin tocar el código', () => {
    expect(categoriasDelPicker([...CATALOGO, cat('ruido', 8)]).at(-1)).toBe('ruido');
  });

  it('si el catálogo ya no trae una del Figma, no se ofrece', () => {
    const sinDeslave = CATALOGO.filter((c) => c.slug !== 'deslave');
    expect(categoriasDelPicker(sinDeslave)).not.toContain('deslave');
  });

  it('no repite categorías', () => {
    const lista = categoriasDelPicker(CATALOGO);
    expect(new Set(lista).size).toBe(lista.length);
  });
});

describe('categoriasVisibles con la lista del catálogo', () => {
  const lista = categoriasDelPicker(CATALOGO);

  it('una elegida de "+ Ver mas" como incendio ocupa el último lugar de la grilla', () => {
    expect(categoriasVisibles(['incendio'], lista)).toEqual([...lista.slice(0, CATEGORIAS_VISIBLES - 1), 'incendio']);
  });
});

describe('etiquetaDeCategoria', () => {
  it('incendio tiene etiqueta propia', () => {
    expect(etiquetaDeCategoria('incendio')).toBe('Incendio');
  });

  it('un slug desconocido no rompe: usa el slug con mayúscula inicial', () => {
    expect(etiquetaDeCategoria('ruido')).toBe('Ruido');
  });
});
