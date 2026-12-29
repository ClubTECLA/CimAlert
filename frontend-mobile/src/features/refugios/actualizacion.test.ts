import { afterAll, afterEach, beforeAll, beforeEach, describe, expect, it, vi } from 'vitest';
import { environmentManager, isServer, QueryClient, QueryObserver } from '@tanstack/react-query';
import { opcionesDeActualizacion, REFUGIOS_INTERVALO_MS } from './actualizacion';

const pasar = (ms: number) => vi.advanceTimersByTimeAsync(ms);

// Sin `window` (Node) React Query se cree en un servidor y no programa recargas; React Native sí lo define.
beforeAll(() => environmentManager.setIsServer(() => false));
afterAll(() => environmentManager.setIsServer(() => isServer));

describe('opcionesDeActualizacion', () => {
  const pedir = vi.fn<() => Promise<number>>();
  let cliente: QueryClient;
  let observador: QueryObserver<number>;
  let soltar: () => void;

  const opciones = (visibles: boolean) => ({
    queryKey: ['refugios'],
    queryFn: pedir,
    retry: false,
    ...opcionesDeActualizacion(visibles),
  });

  const observar = (visibles: boolean) => {
    observador = new QueryObserver<number>(cliente, opciones(visibles));
    soltar = observador.subscribe(() => {});
  };

  beforeEach(() => {
    vi.useFakeTimers();
    let personas = 0;
    pedir.mockReset().mockImplementation(async () => personas++);
    cliente = new QueryClient();
  });

  afterEach(() => {
    soltar();
    cliente.clear();
    vi.useRealTimers();
  });

  it('vuelve a pedirlos en cada intervalo mientras se ven', async () => {
    observar(true);
    await pasar(0);
    expect(observador.getCurrentResult().data).toBe(0);
    await pasar(REFUGIOS_INTERVALO_MS);
    expect(observador.getCurrentResult().data).toBe(1);
    await pasar(REFUGIOS_INTERVALO_MS);
    expect(observador.getCurrentResult().data).toBe(2);
  });

  it('no los pide si no se ven', async () => {
    observar(false);
    await pasar(REFUGIOS_INTERVALO_MS * 3);
    expect(pedir).not.toHaveBeenCalled();
  });

  it('se detiene al dejar de verlos y los pide enseguida al volver', async () => {
    observar(true);
    await pasar(0);
    observador.setOptions(opciones(false));
    await pasar(REFUGIOS_INTERVALO_MS * 3);
    expect(pedir).toHaveBeenCalledTimes(1);
    expect(observador.getCurrentResult().data).toBe(0);

    observador.setOptions(opciones(true));
    await pasar(0);
    expect(pedir).toHaveBeenCalledTimes(2);
    expect(observador.getCurrentResult().data).toBe(1);
  });

  it('si falla una recarga conserva los que había y lo vuelve a intentar', async () => {
    observar(true);
    await pasar(0);
    pedir.mockRejectedValueOnce(new Error('sin servidor'));
    await pasar(REFUGIOS_INTERVALO_MS);
    expect(observador.getCurrentResult()).toMatchObject({ data: 0, isError: true });
    await pasar(REFUGIOS_INTERVALO_MS);
    expect(observador.getCurrentResult()).toMatchObject({ data: 1, isError: false });
  });

  it('si falla la primera carga no insiste solo', async () => {
    pedir.mockRejectedValue(new Error('401'));
    observar(true);
    await pasar(REFUGIOS_INTERVALO_MS * 3);
    expect(pedir).toHaveBeenCalledTimes(1);
  });
});
