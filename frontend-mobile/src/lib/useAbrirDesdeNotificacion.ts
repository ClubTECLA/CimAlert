import { useEffect } from 'react';
import { router } from 'expo-router';
import * as Notifications from 'expo-notifications';
import { useMapaTargetStore } from '@/features/mapa/mapaTargetStore';
import { leerDatosNotificacion } from '@/lib/destinoNotificacion';

// Al tocar una notificación de CimAlert lleva a lo que avisa: el reporte en el mapa (alerta de zona)
// o su detalle (cambio de estado de un reporte propio). Funciona también si la app estaba cerrada:
// el hook devuelve la respuesta que la abrió. Se monta en app/(main)/_layout.tsx, donde ya hay sesión.
export function useAbrirDesdeNotificacion() {
  const respuesta = Notifications.useLastNotificationResponse();

  useEffect(() => {
    if (!respuesta || respuesta.actionIdentifier !== Notifications.DEFAULT_ACTION_IDENTIFIER) return;
    const datos = leerDatosNotificacion(respuesta.notification.request.content.data);
    // Se limpia antes de navegar: si el layout se vuelve a montar, no repite la navegación.
    Notifications.clearLastNotificationResponse();
    if (!datos) return;

    if (datos.tipo === 'zona') {
      // El mapa ya sabe abrir la tarjeta de un reporte a partir del target (como "Ver reporte").
      useMapaTargetStore.getState().setTarget({
        lat: datos.lat,
        lng: datos.lng,
        nombre: datos.titulo,
        reporteId: datos.reporteId,
      });
      router.navigate('/(main)');
    } else {
      router.push({ pathname: '/(main)/detalle-reporte', params: { id: datos.reporteId } });
    }
  }, [respuesta]);
}
