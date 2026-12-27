import { describe, expect, it } from 'vitest';
import { estadoVisible } from './estadoVisible';

const de = (estado_actual: string, dependencia_id: string | null = null) => estadoVisible({ estado_actual, dependencia_id });
const ABIERTOS = ['Pendiente', 'Probable', 'Verificado'];

// Las mismas reglas que la web (estadoVisible.test.ts).
describe('estadoVisible', () => {
  it('un reporte abierto es recibido sin dependencia y asignado con ella, sea cual sea su estado en el backend', () => {
    expect(ABIERTOS.map((e) => de(e))).toEqual(['recibido', 'recibido', 'recibido']);
    expect(ABIERTOS.map((e) => de(e, 'cfe'))).toEqual(['asignado', 'asignado', 'asignado']);
  });

  it('resuelto se conserva aunque tenga dependencia, y un descartado no se muestra', () => {
    expect([de('Resuelto'), de('Resuelto', 'cfe')]).toEqual(['resuelto', 'resuelto']);
    expect([de('Descartado'), de('Descartado', 'cfe')]).toEqual([null, null]);
  });

  it('un estado que la app no conoce cuenta como abierto', () => {
    expect(de('Otro')).toBe('recibido');
  });
});
