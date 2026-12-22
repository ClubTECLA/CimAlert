import { describe, expect, it } from 'vitest';
import { estadoDeStatus, estadoStyles } from '@/theme/perfilTokens';
import { mapearEstado } from '@/features/reportes/mappers';
import { mapearEstadoMio, separarMisReportes } from './misReportes';

describe('mapearEstadoMio', () => {
  it('traduce los cinco estados del backend', () => {
    expect(mapearEstadoMio('Pendiente')).toBe('recibido');
    expect(mapearEstadoMio('Probable')).toBe('probable');
    expect(mapearEstadoMio('Verificado')).toBe('verificado');
    expect(mapearEstadoMio('Resuelto')).toBe('resuelto');
    expect(mapearEstadoMio('Descartado')).toBe('descartado');
  });

  it('trata un estado desconocido como recibido', () => {
    expect(mapearEstadoMio('Otro')).toBe('recibido');
  });

  // Los mismos nombres que `estadoLabel` del web (reportFormat.test.ts).
  it('muestra Pendiente como Recibido; los demás conservan su nombre', () => {
    const estados = ['Pendiente', 'Probable', 'Verificado', 'Resuelto', 'Descartado'];
    expect(estados.map((e) => estadoStyles[mapearEstadoMio(e)].label)).toEqual([
      'Recibido', 'Probable', 'Verificado', 'Resuelto', 'Descartado',
    ]);
  });

  it.each(['Pendiente', 'Probable', 'Verificado', 'Resuelto'])('%s se ve igual al reportar que en Mis reportes', (estado) => {
    expect(estadoDeStatus[mapearEstado(estado)!]).toBe(mapearEstadoMio(estado));
  });
});

describe('separarMisReportes', () => {
  const base = { titulo: 'Bache', direccion: 'Calle 1' };

  it('manda los estados finales a cerrados y el resto a activos', () => {
    const { activos, cerrados } = separarMisReportes([
      { ...base, id: '1', estado_actual: 'Pendiente' },
      { ...base, id: '2', estado_actual: 'Verificado' },
      { ...base, id: '3', estado_actual: 'Resuelto' },
      { ...base, id: '4', estado_actual: 'Descartado' },
    ]);
    expect(activos.map((r) => r.id)).toEqual(['1', '2']);
    expect(cerrados.map((r) => r.id)).toEqual(['3', '4']);
  });

  it('usa un texto de respaldo cuando no hay dirección', () => {
    const { activos } = separarMisReportes([{ id: '1', titulo: 'Bache', estado_actual: 'Pendiente' }]);
    expect(activos[0].meta).toBe('Sin dirección');
  });
});