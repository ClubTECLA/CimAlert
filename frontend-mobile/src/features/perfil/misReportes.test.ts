import { describe, expect, it } from 'vitest';
import { estadoStyles } from '@/theme/perfilTokens';
import { separarMisReportes } from './misReportes';

describe('separarMisReportes', () => {
  const base = { titulo: 'Bache', direccion: 'Calle 1', dependencia_id: null };

  it('solo hay tres estados: abiertos en activos, resueltos en cerrados, y los descartados no aparecen', () => {
    const { activos, cerrados } = separarMisReportes([
      { ...base, id: '1', estado_actual: 'Pendiente' },
      { ...base, id: '2', estado_actual: 'Verificado' },
      { ...base, id: '3', estado_actual: 'Probable', dependencia_id: 'cfe' },
      { ...base, id: '4', estado_actual: 'Resuelto', dependencia_id: 'cfe' },
      { ...base, id: '5', estado_actual: 'Descartado' },
    ]);
    const vistos = (lista: typeof activos) => lista.map((r) => [r.id, estadoStyles[r.estado].label]);
    expect(vistos(activos)).toEqual([['1', 'Recibido'], ['2', 'Recibido'], ['3', 'Asignado']]);
    expect(vistos(cerrados)).toEqual([['4', 'Resuelto']]);
  });

  it('usa un texto de respaldo cuando no hay dirección', () => {
    const { activos } = separarMisReportes([{ id: '1', titulo: 'Bache', estado_actual: 'Pendiente', dependencia_id: null }]);
    expect(activos[0].meta).toBe('Sin dirección');
  });
});
