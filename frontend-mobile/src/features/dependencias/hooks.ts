import { useQuery } from '@tanstack/react-query';
import { estadoDeQuery } from '@/lib/estados';
import { dependenciasApi } from './api';
import { textoDependencia } from './texto';

//El nombre de una dependencia casi no cambia
const DEPENDENCIA_STALE_MS = 10 * 60_000;

//Texto de la dependencia responsable de un reporte, solo pide el nombre si el reporte tiene una asignada
export function useTextoDependencia(dependenciaId: string | null | undefined): string {
  const consulta = useQuery({
    queryKey: ['dependencias', dependenciaId],
    queryFn: () => dependenciasApi.obtener(dependenciaId as string),
    enabled: !!dependenciaId,
    staleTime: DEPENDENCIA_STALE_MS,
  });
  return textoDependencia(dependenciaId, consulta.data?.nombre, estadoDeQuery(consulta, () => false));
}
