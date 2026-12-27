import { useMemo } from 'react';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { ID_PROTECCION_CIVIL } from '@/features/dependencias/mock';
import { env } from '@/lib/env';
import { useEsInvitado, useSessionStore } from '@/lib/session';
import { perfilApi, type ReporteDetalleMioApi, type ReporteMioApi, type UsuarioMeApi } from './api';
import { separarMisReportes } from './misReportes';
import { sesionApi } from '../sesion/api';

export const perfilKeys = {
  me: ['auth', 'me'] as const,
  misReportes: ['reportes', 'me'] as const,
  detalle: (id: string) => ['reportes', 'me', 'detalle', id] as const,
};

const MOCK_ME: UsuarioMeApi = {
  id: 'mock',
  email: 'bruce.cervantes@test.com',
  username: 'bruce_cervantes (usuario mock)',
  rol_name: 'ciudadano',
};

const MOCK_MIS_REPORTES: ReporteMioApi[] = [
  { id: '1', titulo: 'Inundación en 3ra y Constitución (reporte mock)', direccion: 'Se unió a INC-2471', estado_actual: 'Verificado' },
  { id: '2', titulo: 'Árbol caído en Blvd. Agua Caliente (reporte mock)', direccion: 'Hoy 14:33', estado_actual: 'Probable' },
  { id: '3', titulo: 'Socavón en Col. Libertad (reporte mock)', direccion: 'Enviando...', estado_actual: 'Pendiente' },
  { id: '4', titulo: 'Drenaje tapado en Col. Obrera (reporte mock)', direccion: '28 ago', estado_actual: 'Resuelto' },
  { id: '5', titulo: 'Luz intermitente en Otay (reporte mock)', direccion: 'Duplicado de INC-2464', estado_actual: 'Descartado' },
];

/** Usuario de la sesión. Un invitado no tiene token (daría 401), así que no se pide. */
export function useMiPerfil() {
  const esInvitado = useEsInvitado();
  return useQuery({
    queryKey: perfilKeys.me,
    queryFn: () => (env.useMocks ? Promise.resolve(MOCK_ME) : perfilApi.me()),
    enabled: !esInvitado,
  });
}

/** Reportes del usuario (GET /reportes/me), ya separados en activos y cerrados. Un invitado no los pide. */
export function useMisReportes() {
  const esInvitado = useEsInvitado();
  const consulta = useQuery({
    queryKey: perfilKeys.misReportes,
    queryFn: () => (env.useMocks ? Promise.resolve(MOCK_MIS_REPORTES) : perfilApi.misReportes()),
    enabled: !esInvitado,
  });
  const separados = useMemo(() => separarMisReportes(consulta.data ?? []), [consulta.data]);
  return { ...consulta, activos: separados.activos, cerrados: separados.cerrados };
}

const MOCK_DETALLE: ReporteDetalleMioApi = {
  id: '1',
  titulo: 'Inundación en 3ra y Constitución (reporte mock)',
  direccion: '3ra y Constitución, Tijuana',
  dependencia_id: ID_PROTECCION_CIVIL,
  estado_actual: 'Verificado',
  created_at: new Date(Date.now() - 2 * 60 * 60 * 1000).toISOString(),
  updated_at: new Date(Date.now() - 30 * 60 * 1000).toISOString(),
  avistamientos: 3,
  tags: [],
  multimedia: [],
};

/** Detalle de uno de mis reportes (GET /reportes/{id}). Sin id o siendo invitado no se pide. */
export function useDetalleMiReporte(id: string | undefined) {
  const esInvitado = useEsInvitado();
  return useQuery({
    queryKey: perfilKeys.detalle(id ?? ''),
    queryFn: () => (env.useMocks ? Promise.resolve(MOCK_DETALLE) : perfilApi.detalle(id as string)),
    enabled: !esInvitado && id !== undefined,
  });
}

/** Elimina la cuenta y deja la app como recien abierta. Va sin llamar a /auth/logout: las sesiones ya no existen. */
export function useEliminarCuenta() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: () => (env.useMocks ? Promise.resolve() : sesionApi.eliminarCuenta()),
    onSuccess: () => {
      // Primero la sesion: asi las consultas con `enabled: !esInvitado` se apagan antes de vaciar la cache.
      useSessionStore.getState().clear();
      queryClient.clear();
    },
  });
}