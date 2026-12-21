import { describe, expect, it, vi } from 'vitest';
import { ApiError, ErrorRed } from '@/lib/http';
import type { Reporte } from '@/types/api';
import type { IncidenteApi } from '../mappers';
import { CatalogoCambio, guardarEtiquetas, SesionCambio } from './guardarEtiquetas';

const reporte = { id: 'r1' } as Reporte;
const catalogoCon = (...ids: number[]) =>
  [
    { id: 1, nombre: 'luz', tags: [{ id: 101, nombre: 'otra', peso: 1 }] },
    { id: 3, nombre: 'arbol', tags: ids.map((id) => ({ id, nombre: `t${id}`, peso: 1 })) },
  ] as IncidenteApi[];
const pedido = { reporteId: 'r1', incidenteId: 3, categoria: 'arbol', tagIds: [301, 302] };
const sesionVigente = () => true;
const rechazo = new ApiError(400, 'algun tag no pertenece al tipo de incidente del reporte');

describe('guardarEtiquetas', () => {
  it('si el backend las acepta no vuelve a pedir el catalogo', async () => {
    const actualizarTags = vi.fn().mockResolvedValue(reporte);
    const pedirCatalogo = vi.fn();
    await expect(guardarEtiquetas(pedido, { actualizarTags, pedirCatalogo, sesionVigente })).resolves.toEqual({ reporte, descartadas: 0 });
    expect(actualizarTags).toHaveBeenCalledWith('r1', [301, 302]);
    expect(pedirCatalogo).not.toHaveBeenCalled();
  });

  it('si borraron una, la quita y guarda las demas', async () => {
    const actualizarTags = vi.fn().mockRejectedValueOnce(rechazo).mockResolvedValue(reporte);
    const pedirCatalogo = vi.fn().mockResolvedValue(catalogoCon(302, 303));
    await expect(guardarEtiquetas(pedido, { actualizarTags, pedirCatalogo, sesionVigente })).resolves.toEqual({ reporte, descartadas: 1 });
    expect(actualizarTags.mock.calls).toEqual([['r1', [301, 302]], ['r1', [302]]]);
  });

  it('si borraron todas no envia una lista vacia', async () => {
    const actualizarTags = vi.fn().mockRejectedValue(rechazo);
    const pedirCatalogo = vi.fn().mockResolvedValue(catalogoCon());
    await expect(guardarEtiquetas(pedido, { actualizarTags, pedirCatalogo, sesionVigente })).resolves.toEqual({ reporte: null, descartadas: 2 });
    expect(actualizarTags).toHaveBeenCalledTimes(1);
  });

  it('si renombraron la categoria al borrar una, la encuentra por su id y guarda las demas', async () => {
    const actualizarTags = vi.fn().mockRejectedValueOnce(rechazo).mockResolvedValue(reporte);
    const renombrada = catalogoCon(302).map((i) => (i.id === 3 ? { ...i, nombre: 'arboles' } : i));
    const pedirCatalogo = vi.fn().mockResolvedValue(renombrada);
    await expect(guardarEtiquetas(pedido, { actualizarTags, pedirCatalogo, sesionVigente })).resolves.toEqual({ reporte, descartadas: 1 });
    expect(actualizarTags.mock.calls).toEqual([['r1', [301, 302]], ['r1', [302]]]);
  });

  it('sin el id de la categoria la busca por su nombre', async () => {
    const actualizarTags = vi.fn().mockRejectedValueOnce(rechazo).mockResolvedValue(reporte);
    const pedirCatalogo = vi.fn().mockResolvedValue(catalogoCon(302));
    await expect(guardarEtiquetas({ ...pedido, incidenteId: null }, { actualizarTags, pedirCatalogo, sesionVigente })).resolves.toEqual({ reporte, descartadas: 1 });
  });

  it('si todas siguen vigentes el 400 es por otra causa y no se repite', async () => {
    const actualizarTags = vi.fn().mockRejectedValue(rechazo);
    const pedirCatalogo = vi.fn().mockResolvedValue(catalogoCon(301, 302));
    await expect(guardarEtiquetas(pedido, { actualizarTags, pedirCatalogo, sesionVigente })).rejects.toBe(rechazo);
    expect(actualizarTags).toHaveBeenCalledTimes(1);
  });

  it('si la categoria ya no viene en el catalogo no quita ninguna ni repite', async () => {
    const actualizarTags = vi.fn().mockRejectedValue(rechazo);
    const pedirCatalogo = vi.fn().mockResolvedValue([]);
    await expect(guardarEtiquetas(pedido, { actualizarTags, pedirCatalogo, sesionVigente })).rejects.toBe(rechazo);
    expect(actualizarTags).toHaveBeenCalledTimes(1);
  });

  it('si se pierde la red al pedir el catalogo falla con ErrorRed, que se puede reintentar', async () => {
    const actualizarTags = vi.fn().mockRejectedValue(rechazo);
    const pedirCatalogo = vi.fn().mockRejectedValue(new ErrorRed());
    await expect(guardarEtiquetas(pedido, { actualizarTags, pedirCatalogo, sesionVigente })).rejects.toBeInstanceOf(ErrorRed);
  });

  it('un segundo rechazo no entra en un ciclo y se distingue del primero', async () => {
    const actualizarTags = vi.fn().mockRejectedValue(rechazo);
    const pedirCatalogo = vi.fn().mockResolvedValue(catalogoCon(302));
    await expect(guardarEtiquetas(pedido, { actualizarTags, pedirCatalogo, sesionVigente })).rejects.toBeInstanceOf(CatalogoCambio);
    expect(actualizarTags).toHaveBeenCalledTimes(2);
    expect(pedirCatalogo).toHaveBeenCalledTimes(1);
  });

  it('si al reenviar falla otra cosa pasa ese error', async () => {
    const error = new ErrorRed();
    const actualizarTags = vi.fn().mockRejectedValueOnce(rechazo).mockRejectedValue(error);
    const pedirCatalogo = vi.fn().mockResolvedValue(catalogoCon(302));
    await expect(guardarEtiquetas(pedido, { actualizarTags, pedirCatalogo, sesionVigente })).rejects.toBe(error);
  });

  it('si cambio la sesion mientras se pedia el catalogo no reenvia con la otra cuenta', async () => {
    let vigente = true;
    const actualizarTags = vi.fn().mockRejectedValueOnce(rechazo).mockResolvedValue(reporte);
    const pedirCatalogo = vi.fn().mockImplementation(async () => {
      vigente = false;
      return catalogoCon(302);
    });
    await expect(
      guardarEtiquetas(pedido, { actualizarTags, pedirCatalogo, sesionVigente: () => vigente }),
    ).rejects.toBeInstanceOf(SesionCambio);
    expect(actualizarTags).toHaveBeenCalledTimes(1);
  });

  it.each([new ErrorRed(), new ApiError(401, 'x'), new ApiError(500, 'x')])('otros errores pasan igual, sin pedir el catalogo', async (error) => {
    const pedirCatalogo = vi.fn();
    await expect(guardarEtiquetas(pedido, { actualizarTags: vi.fn().mockRejectedValue(error), pedirCatalogo, sesionVigente })).rejects.toBe(error);
    expect(pedirCatalogo).not.toHaveBeenCalled();
  });
});
