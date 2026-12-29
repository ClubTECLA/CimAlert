import { useEffect } from 'react';
import { useQuery, useQueryClient } from '@tanstack/react-query';
import { useIsFocused } from 'expo-router';
import { useAppActiva } from '@/hooks/useAppActiva';
import { detenerActualizacion, opcionesDeActualizacion } from './actualizacion';
import { refugiosApi } from './api';
import { direccionDeCoordenadas } from './direccion';
import type { Refugio } from './types';

export const refugiosKeys = {
  all: ['refugios'] as const,
  direccion: (id: string, lat: number, lng: number) => ['refugios', 'direccion', id, lat, lng] as const,
};

/** Refugios del mapa. Se piden con la capa de refugios encendida (`habilitado`) y, mientras se ven, se
 * actualizan solos (ver `opcionesDeActualizacion`). */
export function useRefugios(habilitado: boolean) {
  const appActiva = useAppActiva();
  const enfocada = useIsFocused();
  const queryClient = useQueryClient();
  const visibles = habilitado && appActiva && enfocada;
  const consulta = useQuery({
    queryKey: refugiosKeys.all,
    queryFn: () => refugiosApi.listar(),
    ...opcionesDeActualizacion(visibles),
  });

  // Después de `useQuery`, para que al cancelar la consulta ya esté apagada.
  useEffect(() => {
    if (!visibles) void detenerActualizacion(queryClient, refugiosKeys.all);
  }, [visibles, queryClient]);

  return consulta;
}

/** Dirección para mostrar: la del refugio si ya la trae (mocks) y, si no, la que resuelve Nominatim desde sus
 * coordenadas. Devuelve `undefined` mientras carga y `null` si no se pudo resolver (se muestran las coordenadas). */
export function useDireccionRefugio(refugio: Refugio): string | null | undefined {
  const { data, isError } = useQuery({
    queryKey: refugiosKeys.direccion(refugio.id, refugio.lat, refugio.lng),
    queryFn: () => direccionDeCoordenadas(refugio.lat, refugio.lng),
    enabled: refugio.direccion === null,
    staleTime: Infinity,
    retry: false,
  });
  if (refugio.direccion !== null) return refugio.direccion;
  return isError ? null : data;
}
