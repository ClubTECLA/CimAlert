import { describe, expect, it } from 'vitest';
import { identificadorZona, leerIdentificadorZona } from './identificadorZona';

const ID = 'd0000000-0000-0000-0000-000000000012';

describe('identificadorZona', () => {
  it('deja igual un título que cabe', () => {
    expect(identificadorZona(ID, 'Bache en Calle 1')).toBe(`${ID}|Bache en Calle 1`);
  });

  it('recorta el título para no pasar de los 100 caracteres que admite Android', () => {
    const titulo = 'Socavón en Avenida Paseo de la Independencia 2104 · Delegación Mesa de Otay';
    const identificador = identificadorZona(ID, titulo);
    expect(`${ID}|${titulo}`.length).toBeGreaterThan(100);
    expect(identificador.length).toBeLessThanOrEqual(100);
    expect(leerIdentificadorZona(identificador)).toEqual({
      id: ID,
      titulo: 'Socavón en Avenida Paseo de la Independencia 2104 · Delegación…',
    });
  });

  it('acepta justo 100 caracteres y recorta con 101', () => {
    const cabe = 'a'.repeat(100 - ID.length - 1);
    expect(identificadorZona(ID, cabe)).toBe(`${ID}|${cabe}`);
    expect(identificadorZona(ID, `${cabe}a`)).toHaveLength(100);
  });

  it('no deja medio emoji al recortar', () => {
    const identificador = identificadorZona(ID, `${'a'.repeat(61)}🌊 y más texto`);
    expect(identificador).toBe(`${ID}|${'a'.repeat(61)}…`);
  });
});

describe('leerIdentificadorZona', () => {
  it('conserva los "|" del título', () => {
    expect(leerIdentificadorZona('r1|Bache | Centro')).toEqual({ id: 'r1', titulo: 'Bache | Centro' });
  });

  it('usa un nombre de respaldo sin título, y nada sin id', () => {
    expect(leerIdentificadorZona('r1')).toEqual({ id: 'r1', titulo: 'Incidente reportado' });
    expect(leerIdentificadorZona('')).toBeNull();
    expect(leerIdentificadorZona(undefined)).toBeNull();
  });
});
