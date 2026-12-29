import { describe, expect, it } from 'vitest';
import { textoDependencia } from './texto';

describe('textoDependencia', () => {
  it('muestra el nombre de la dependencia asignada', () => {
    expect(textoDependencia('d1', 'Protección Civil', 'listo')).toBe('Responsable: Protección Civil');
  });

  it.each([null, undefined])('sin dependencia (%s) lo dice', (id) => {
    expect(textoDependencia(id, undefined, 'cargando')).toBe('Sin dependencia asignada');
  });

  it('con dependencia pero sin nombre no dice que no tiene', () => {
    expect(textoDependencia('d1', undefined, 'cargando')).toBe('Cargando dependencia…');
    expect(textoDependencia('d1', undefined, 'sin-conexion')).toBe('Sin conexión: la dependencia se cargará al reconectar');
    expect(textoDependencia('d1', undefined, 'error')).toBe('No se pudo cargar la dependencia');
  });
});
