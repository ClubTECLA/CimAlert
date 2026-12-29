import { useSyncExternalStore } from 'react';
import { AppState } from 'react-native';

const suscribir = (alCambiar: () => void) => {
  const sub = AppState.addEventListener('change', alCambiar);
  return () => sub.remove();
};

// Solo cuenta "background": en iOS, "inactive" es pasajero (centro de control, un permiso) y la app sigue a la vista.
const estaActiva = () => AppState.currentState !== 'background';

/** Si la app está a la vista; `false` mientras está en segundo plano. */
export const useAppActiva = (): boolean => useSyncExternalStore(suscribir, estaActiva);
