import * as WebBrowser from 'expo-web-browser';
import { Alert } from 'react-native';

const WEB_URL = process.env.EXPO_PUBLIC_WEB_URL;

const abrirDocumento = async (ruta: string, nombre: string) => {
  if (!WEB_URL) {
    Alert.alert('No disponible', `No se pudo abrir ${nombre}.`);
    return;
  }

  try {
    await WebBrowser.openBrowserAsync(`${WEB_URL}${ruta}`);
  } catch {
    Alert.alert(
      'No se pudo abrir el documento',
      `No fue posible abrir ${nombre}. Comprueba tu conexión e inténtalo nuevamente.`,
    );
  }
};

export const abrirTerminos = () =>
  abrirDocumento('/terminos', 'los Términos de servicio');

export const abrirPrivacidad = () =>
  abrirDocumento('/privacidad', 'el Aviso de privacidad');