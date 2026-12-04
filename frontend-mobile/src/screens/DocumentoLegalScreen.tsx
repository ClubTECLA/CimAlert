import React from 'react';
import { ScrollView, StyleSheet, Text, View } from 'react-native';
import { Feather } from '@expo/vector-icons';
import { Card } from '../components/Card';
import { ScreenHeader } from '../components/ScreenHeader';
import type { DocumentoLegal } from '../features/acercaDe/legal';
import { perfilColors, perfilRadius } from '../theme/perfilTokens';
import { fontFamily } from '../theme/typography';

interface DocumentoLegalScreenProps {
  documento: DocumentoLegal;
  onBack?: () => void;
}

export const DocumentoLegalScreen = ({ documento, onBack }: DocumentoLegalScreenProps) => (
  <View style={styles.screen}>
    <ScreenHeader title={documento.titulo} onBack={onBack} />
    <ScrollView contentContainerStyle={styles.content}>
      {documento.borrador ? (
        <View style={styles.borrador}>
          <Feather name="edit-3" size={16} color={BORRADOR.texto} />
          <Text style={styles.borradorTexto}>Borrador: este texto está pendiente de revisión por el equipo.</Text>
        </View>
      ) : null}
      {documento.secciones.map((seccion) => (
        <View key={seccion.titulo} style={styles.seccion}>
          <Text style={styles.seccionTitulo}>{seccion.titulo}</Text>
          <Card style={styles.card}>
            {seccion.parrafos.map((parrafo, i) => (
              <Text key={i} style={[styles.parrafo, i > 0 && styles.parrafoSiguiente]}>
                {parrafo}
              </Text>
            ))}
          </Card>
        </View>
      ))}
    </ScrollView>
  </View>
);

const BORRADOR = { fondo: '#FEF3C7', texto: '#92400E' };

const styles = StyleSheet.create({
  screen: { flex: 1, backgroundColor: perfilColors.screenBg },
  content: { paddingHorizontal: 16, paddingBottom: 32 },
  borrador: {
    flexDirection: 'row',
    alignItems: 'center',
    gap: 8,
    backgroundColor: BORRADOR.fondo,
    borderRadius: perfilRadius.card,
    paddingHorizontal: 14,
    paddingVertical: 10,
    marginTop: 4,
  },
  borradorTexto: { flex: 1, fontFamily: fontFamily.medium, fontSize: 13, lineHeight: 18, color: BORRADOR.texto },
  seccion: { marginTop: 20 },
  seccionTitulo: {
    fontFamily: fontFamily.semiBold,
    fontSize: 12,
    color: perfilColors.sectionLabel,
    textTransform: 'uppercase',
    marginBottom: 8,
    marginHorizontal: 4,
  },
  card: { paddingVertical: 16 },
  parrafo: { fontFamily: fontFamily.regular, fontSize: 15, lineHeight: 22, color: '#374151' },
  parrafoSiguiente: { marginTop: 10 },
});
