import { describe, expect, it } from 'vitest';
import { ocupacionDeRefugio } from './capacidad';

describe('ocupacionDeRefugio', () => {
  it('un refugio vacío muestra 0 personas, no su capacidad', () => {
    expect(ocupacionDeRefugio({ capacidad: 80, ocupados: 0 })).toEqual({
      personas: '0 de 80',
      fraccion: 0,
      disponibles: '80 lugares disponibles',
    });
  });

  it('muestra las personas que hay y los lugares que quedan', () => {
    expect(ocupacionDeRefugio({ capacidad: 100, ocupados: 30 })).toEqual({
      personas: '30 de 100',
      fraccion: 0.3,
      disponibles: '70 lugares disponibles',
    });
  });

  it('usa el singular cuando queda un lugar', () => {
    expect(ocupacionDeRefugio({ capacidad: 50, ocupados: 49 })?.disponibles).toBe('1 lugar disponible');
  });

  it('lleno: barra completa y sin lugares', () => {
    expect(ocupacionDeRefugio({ capacidad: 50, ocupados: 50 })).toEqual({
      personas: '50 de 50',
      fraccion: 1,
      disponibles: 'Sin lugares disponibles',
    });
  });

  it('con más gente que lugares, muestra la gente real y la barra no se desborda', () => {
    expect(ocupacionDeRefugio({ capacidad: 50, ocupados: 60 })).toEqual({
      personas: '60 de 50',
      fraccion: 1,
      disponibles: 'Sin lugares disponibles',
    });
  });

  it('sin capacidad registrada muestra solo las personas', () => {
    expect(ocupacionDeRefugio({ capacidad: null, ocupados: 12 })).toEqual({
      personas: '12',
      fraccion: null,
      disponibles: null,
    });
  });

  it('con capacidad 0 no divide entre cero', () => {
    expect(ocupacionDeRefugio({ capacidad: 0, ocupados: 0 })).toEqual({
      personas: '0 de 0',
      fraccion: null,
      disponibles: 'Sin lugares disponibles',
    });
  });

  it('es null si no se registró cuánta gente hay', () => {
    expect(ocupacionDeRefugio({ capacidad: 80, ocupados: null })).toBeNull();
    expect(ocupacionDeRefugio({ capacidad: null, ocupados: null })).toBeNull();
  });
});
