import * as WebBrowser from 'expo-web-browser';
import { Alert } from 'react-native';

const WEB_URL = process.env.EXPO_PUBLIC_WEB_URL;

export const abrirTerminos = async () => {
  if(!WEB_URL) {
    Alert.alert('No disponible', 'No se pudo abrir los Terminos de servicio');
    return;
  }

  await WebBrowser.openBrowserAsync(`${WEB_URL}/terminos`);
}

export const abrirPrivacidad = async () => {
  if(!WEB_URL) {
    Alert.alert('No disponible', 'No se pudo abrir el Aviso de privacidad');
    return;
  }

  await WebBrowser.openBrowserAsync(`${WEB_URL}/privacidad`);
}