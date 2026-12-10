import React from 'react';
import { router } from 'expo-router';
import Constants from 'expo-constants';
import { PerfilScreen } from '@/screens/PerfilScreen';
import { puedeSimularSesion, useEsInvitado, useSessionStore } from '@/lib/session';
import { mensajeErrorEliminarCuenta, sesionApi } from '@/features/sesion/api';
import { cerrarSesionGoogle } from '@/services/googleAuth';
import { useEliminarCuenta, useMiPerfil, useMisReportes } from '@/features/perfil/hooks';
import { nombreVisible } from '@/features/perfil/nombre';
import { textoVersion } from '@/features/acercaDe/acercaDe';
import { Alert } from 'react-native';
import { abrirPrivacidad, abrirTerminos } from '@/lib/documentosLegales';

export default function Perfil() {
  // Al limpiar la sesión, app/_layout.tsx saca el mapa del historial y vuelve a la Bienvenida.
  const limpiarSesion = useSessionStore((s) => s.clear);
  const esInvitado = useEsInvitado();
  const perfil = useMiPerfil();
  // Misma consulta que "Mis reportes": comparten caché, así que no se pide dos veces.
  const misReportes = useMisReportes();
  const { data: me } = useMiPerfil();
  const eliminar = useEliminarCuenta();

  const cerrarSesion = () => {
    // Avisa al backend sin esperar: la sesión se cierra en el teléfono aunque la petición falle. Con el
    // refresh token el backend revoca la sesión, que si no se podría seguir renovando.
    if (!esInvitado && !puedeSimularSesion) {
      const { refreshToken } = useSessionStore.getState();
      sesionApi.logout(refreshToken).catch((error: unknown) => console.warn('Logout request failed:', error));
      // Si entró con Google, la próxima vez vuelve a salir el selector de cuentas.
      void cerrarSesionGoogle();
    }
    // app/_layout.tsx borra de la caché el perfil y los reportes del usuario al quedar sin token.
    limpiarSesion();
  };

  const confirmarEliminar = () => {
    if (eliminar.isPending) return;
    Alert.alert(
      'Eliminar mi cuenta',
      'Se borraran tu nombre de usuario y tu correo, y tus reportes dejaran de estar vinculados a ti. Esta accion no es reversible.',
      [
        { text: 'Cancelar'
        },
        {
          text: 'Eliminar cuenta.',
          style: 'destructive',
          onPress: () =>
            eliminar.mutate(undefined, {
              onError: (e) => Alert.alert('No se pudo eliminar', mensajeErrorEliminarCuenta(e)),
            }),
        },
      ],
    );
  };

  return (
    <PerfilScreen
      nombre={esInvitado ? 'Invitado' : perfil.data ? nombreVisible(perfil.data.username) : ''}
      correo={esInvitado ? undefined : perfil.data?.email}
      reportesActivos={!esInvitado && misReportes.isSuccess ? misReportes.activos.length : undefined}
      reportesCerrados={!esInvitado && misReportes.isSuccess ? misReportes.cerrados.length : undefined}
      cargando={!esInvitado && perfil.isPending && !perfil.isPaused}
      sinConexion={!esInvitado && perfil.isPending && perfil.isPaused}
      error={!esInvitado && perfil.isError}
      onReintentar={() => void perfil.refetch()}
      onBack={() => router.back()}
      onMisReportes={() => router.push('/(main)/mis-reportes')}
      onAlertas={() => router.push('/(main)/alertas')}
      version={textoVersion(Constants.expoConfig?.version)}
      onAcercaDe={() => router.push('/(main)/acerca-de')}
      onTerminos={abrirTerminos}
      onPrivacidad={abrirPrivacidad}
      onCerrarSesion={cerrarSesion}
      onEliminarCuenta={me?.rol_name === 'ciudadano' ? confirmarEliminar : undefined}
    />
  );
}