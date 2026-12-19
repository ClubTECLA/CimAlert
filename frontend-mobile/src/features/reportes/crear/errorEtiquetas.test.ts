import { describe, expect, it } from 'vitest';
import { ApiError, ErrorRed } from '@/lib/http';
import { errorDeEtiquetas } from './errorEtiquetas';

describe('errorDeEtiquetas', () => {
  it('sin conexion se puede reintentar', () => {
    expect(errorDeEtiquetas(new ErrorRed()).reintentable).toBe(true);
  });

  it('con 400 (etiqueta que ya no es de la categoria) no se ofrece reintentar', () => {
    const error = errorDeEtiquetas(new ApiError(400, 'tag invalido'));
    expect(error.reintentable).toBe(false);
    expect(error.mensaje).toContain('ya no estan disponibles');
  });

  it('con 401 (sesion expirada) no se ofrece reintentar', () => {
    expect(errorDeEtiquetas(new ApiError(401, 'no autenticado')).reintentable).toBe(false);
  });

  it('un error del servidor se puede reintentar', () => {
    expect(errorDeEtiquetas(new ApiError(500, 'boom')).reintentable).toBe(true);
  });

  it('nunca muestra el texto tecnico del servidor', () => {
    expect(errorDeEtiquetas(new ApiError(500, 'pq: deadlock detected')).mensaje).not.toContain('deadlock');
  });
});