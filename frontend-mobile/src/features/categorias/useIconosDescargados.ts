import { useMemo } from 'react';
import { Image } from 'react-native';
import { useQueries, type UseQueryResult } from '@tanstack/react-query';
import { iconosSubidos, type CategoriaUI } from './categorias';
import { urlImagenIcono } from './imagenIcono';

const REINTENTO_MS = 60_000;

// Fuera del hook: con una función estable, `useQueries` solo da un arreglo nuevo cuando cambia el resultado.
const listos = (consultas: UseQueryResult<string>[]): string[] => consultas.flatMap(({ data }) => (data ? [data] : []));

/**
 * Iconos subidos del catálogo cuya imagen ya está en el teléfono. El mapa solo debe registrar esos: en Android,
 * MapLibre deja vacío un icono cuya descarga falla y no la vuelve a intentar. Aquí se reintenta al volver la
 * conexión y, si lo que falló fue el servidor, cada minuto.
 */
export function useIconosDescargados(catalogo: readonly CategoriaUI[]): string[] {
  const claves = useMemo(() => iconosSubidos(catalogo), [catalogo]);
  return useQueries({
    queries: claves.map((clave) => ({
      queryKey: ['icono', clave],
      queryFn: async () => {
        if (!(await Image.prefetch(urlImagenIcono(clave)))) throw new Error(`No se pudo descargar el icono ${clave}`);
        return clave;
      },
      // La imagen de una clave no cambia nunca.
      staleTime: Infinity,
      gcTime: Infinity,
      refetchInterval: (consulta: { state: { status: string } }) =>
        consulta.state.status === 'error' ? REINTENTO_MS : false,
    })),
    combine: listos,
  });
}
