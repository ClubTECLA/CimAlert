import React from 'react';
import { Redirect, router, useLocalSearchParams } from 'expo-router';
import { DocumentoLegalScreen } from '@/screens/DocumentoLegalScreen';
import { DOCUMENTOS_LEGALES, type IdDocumentoLegal } from '@/features/acercaDe/legal';

const esIdDocumento = (id: string | undefined): id is IdDocumentoLegal => id === 'terminos' || id === 'privacidad';

export default function DocumentoLegal() {
  const { id } = useLocalSearchParams<{ id?: string }>();

  // Un enlace a un documento que no existe lleva a "Acerca de", donde están los que sí. No se regresa con
  // router.back(): abierto desde un enlace externo no hay pantalla anterior y se quedaría en blanco.
  if (!esIdDocumento(id)) return <Redirect href="/(main)/acerca-de" />;

  const salir = () => (router.canGoBack() ? router.back() : router.replace('/(main)/acerca-de'));
  return <DocumentoLegalScreen documento={DOCUMENTOS_LEGALES[id]} onBack={salir} />;
}
