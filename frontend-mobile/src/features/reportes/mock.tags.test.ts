import { describe, expect, it } from 'vitest';
import { reportesMock } from './mock';

const nuevoReporte = (tags: number[] = []) =>
  reportesMock.crear({ titulo: 'Inundación', categorias: ['inundacion'], tags, lat: 32.5, lng: -117 });

describe('reportesMock.crear', () => {
  it('no guarda las etiquetas: como el backend, llegan aparte', async () => {
    expect((await nuevoReporte([601, 602])).tags).toEqual([]);
  });
});

describe('reportesMock.actualizarTags', () => {
  it('guarda los nombres de las etiquetas y los devuelve en el reporte', async () => {
    const reporte = await nuevoReporte();

    const actualizado = await reportesMock.actualizarTags(reporte.id, [601, 603]);

    expect(actualizado.tags).toEqual(['Auto varado', 'Agua entra a casas']);
    expect((await reportesMock.detalle(reporte.id)).tags).toEqual(['Auto varado', 'Agua entra a casas']);
  });

  it('una lista vacia quita las etiquetas', async () => {
    const reporte = await nuevoReporte();
    await reportesMock.actualizarTags(reporte.id, [601]);

    expect((await reportesMock.actualizarTags(reporte.id, [])).tags).toEqual([]);
  });

  it('falla si el reporte no existe', async () => {
    await expect(reportesMock.actualizarTags('no-existe', [601])).rejects.toThrow();
  });
});

describe('reportesMock.sumarTags', () => {
  it('agrega etiquetas sin quitar ni repetir las que ya tenia', async () => {
    const reporte = await nuevoReporte();
    await reportesMock.actualizarTags(reporte.id, [601, 602]);

    const actualizado = await reportesMock.sumarTags(reporte.id, [601, 603]);

    expect(actualizado.tags).toEqual(['Auto varado', 'Calle intransitable', 'Agua entra a casas']);
  });

  it('falla si el reporte no existe', async () => {
    await expect(reportesMock.sumarTags('no-existe', [601])).rejects.toThrow();
  });
});