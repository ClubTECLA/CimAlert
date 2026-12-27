import { describe, expect, it } from 'vitest';
import type { EstadoVisible } from '@/features/reportes/estadoVisible';
import { pasosDeSeguimiento } from './detalle';

const hora = (iso: string) => `hora(${iso})`;
const pasos = (estado: EstadoVisible, conDependencia = false) =>
  pasosDeSeguimiento(estado, conDependencia, 'c', 'a', hora).map((p) => [p.titulo, p.estado, p.hora]);

describe('pasosDeSeguimiento', () => {
  it('recibido: es el paso activo y faltan los otros dos', () => {
    expect(pasos('recibido')).toEqual([
      ['Recibido', 'activo', 'hora(c)'],
      ['Asignado', 'pendiente', '–'],
      ['Resuelto', 'pendiente', '–'],
    ]);
  });

  it('asignado: ya pasó por recibido y falta resolverlo; sin hora, porque no se sabe cuándo se asignó', () => {
    expect(pasos('asignado', true)).toEqual([
      ['Recibido', 'completado', 'hora(c)'],
      ['Asignado', 'activo', '–'],
      ['Resuelto', 'pendiente', '–'],
    ]);
  });

  it('resuelto: todo completado, y sin el paso de asignado si nunca tuvo dependencia', () => {
    expect(pasos('resuelto', true)).toEqual([
      ['Recibido', 'completado', 'hora(c)'],
      ['Asignado', 'completado', '–'],
      ['Resuelto', 'completado', 'hora(a)'],
    ]);
    expect(pasos('resuelto').map(([titulo]) => titulo)).toEqual(['Recibido', 'Resuelto']);
  });
});
