import React from 'react';
import { Linking } from 'react-native';
import { router } from 'expo-router';
import Constants from 'expo-constants';
import { AcercaDeScreen } from '@/screens/AcercaDeScreen';
import {
  enlacesAcercaDe,
  INFO_ACERCA_DE,
  integrantesVisibles,
  textoCopyright,
  textoVersion,
  type EnlaceAcercaDe,
} from '@/features/acercaDe/acercaDe';
import { DOCUMENTOS_LEGALES } from '@/features/acercaDe/legal';

function abrirEnlace({ destino }: EnlaceAcercaDe) {
  if (destino.tipo === 'documento') {
    router.push({ pathname: '/(main)/legal/[id]', params: { id: destino.id } });
    return;
  }
  Linking.openURL(destino.url).catch((err) => console.warn('[AcercaDe] no se pudo abrir el enlace:', err));
}

export default function AcercaDe() {
  return (
    <AcercaDeScreen
      // La versión sale de app.json, así que no hay que actualizarla aquí a mano.
      version={textoVersion(Constants.expoConfig?.version)}
      integrantes={integrantesVisibles(INFO_ACERCA_DE.integrantes)}
      enlaces={enlacesAcercaDe(INFO_ACERCA_DE, DOCUMENTOS_LEGALES)}
      copyright={textoCopyright(new Date().getFullYear())}
      // Abierta desde un enlace no hay pantalla anterior: se va al mapa en vez de no hacer nada.
      onBack={() => (router.canGoBack() ? router.back() : router.replace('/(main)'))}
      onAbrirEnlace={abrirEnlace}
    />
  );
}
