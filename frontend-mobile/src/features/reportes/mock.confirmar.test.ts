import { describe, expect, it } from 'vitest';
import { reportesMock } from './mock';

// Reportes de ejemplo de otras personas.
const SOCAVON = 'b75f858a-36fb-4c12-8789-58bfa98d248b';
const BASURA = 'ce8093a5-8192-43a4-b5b6-718293a4b5c8';

describe('confirmar un reporte en reportesMock', () => {
  it('suma una sola vez aunque la persona repita', async () => {
    const { upvotes } = await reportesMock.detalle(SOCAVON);

    expect((await reportesMock.confirmarAvistamiento(SOCAVON)).upvotes).toBe(upvotes + 1);
    expect((await reportesMock.confirmarAvistamiento(SOCAVON)).upvotes).toBe(upvotes + 1);
    expect((await reportesMock.detalle(SOCAVON)).upvotes).toBe(upvotes + 1);
  });

  it('confirmar el duplicado y luego el avistamiento suma uno entre los dos', async () => {
    const { upvotes } = await reportesMock.detalle(BASURA);

    await reportesMock.confirmarDuplicado(BASURA);

    expect((await reportesMock.confirmarAvistamiento(BASURA)).upvotes).toBe(upvotes + 1);
  });

  it('no suma en un reporte propio', async () => {
    const propio = await reportesMock.crear({ titulo: 'Inundación', categorias: ['inundacion'], tags: [], lat: 32.5, lng: -117 });

    expect((await reportesMock.confirmarAvistamiento(propio.id)).upvotes).toBe(0);
  });

  it('falla si el reporte no existe', async () => {
    await expect(reportesMock.confirmarDuplicado('no-existe')).rejects.toThrow();
    await expect(reportesMock.confirmarAvistamiento('no-existe')).rejects.toThrow();
  });
});
