import React, { useState } from 'react';
import { Pressable, ScrollView, StyleSheet, Text, View } from 'react-native';
import { Feather } from '@expo/vector-icons';
import { Card } from '../components/Card';
import { MenuRow } from '../components/MenuRow';
import { ScreenHeader } from '../components/ScreenHeader';
import type { EnlaceAcercaDe } from '../features/acercaDe/acercaDe';
import { perfilColors, perfilRadius } from '../theme/perfilTokens';
import { fontFamily } from '../theme/typography';

interface AcercaDeScreenProps {
  /** "Versión 1.0.0"; sin versión no se muestra la etiqueta. */
  version?: string;
  integrantes: string[];
  enlaces: EnlaceAcercaDe[];
  copyright: string;
  onBack?: () => void;
  onAbrirEnlace?: (enlace: EnlaceAcercaDe) => void;
}

export const AcercaDeScreen = ({
  version,
  integrantes,
  enlaces,
  copyright,
  onBack,
  onAbrirEnlace,
}: AcercaDeScreenProps) => {
  const [equipoAbierto, setEquipoAbierto] = useState(false);
  const hayIntegrantes = integrantes.length > 0;

  const encabezadoEquipo = (
    <>
      <View style={styles.iconBox}>
        <Feather name="users" size={18} color={perfilColors.primary} />
      </View>
      <View style={styles.equipoTextos}>
        <Text style={styles.equipoTitulo}>Desarrollado por el Club TECLA</Text>
        <Text style={styles.equipoSubtitulo}>Universidad Autónoma de Baja California</Text>
      </View>
      {hayIntegrantes ? (
        <Feather name={equipoAbierto ? 'chevron-up' : 'chevron-down'} size={20} color={perfilColors.chevron} />
      ) : null}
    </>
  );

  return (
    <View style={styles.screen}>
      <ScrollView contentContainerStyle={styles.content}>
        <View style={styles.hero}>
          <ScreenHeader title="Acerca de" onBack={onBack} />
          {/* Logo provisional: assets/icon.png todavía es el ícono de ejemplo de Expo. */}
          <View style={styles.logo} accessibilityRole="image" accessibilityLabel="Logo de CimAlert">
            <Feather name="map-pin" size={42} color="#FFFFFF" />
          </View>
          <Text style={styles.nombreApp}>CimAlert</Text>
          {version ? (
            <View style={styles.versionPill}>
              <Text style={styles.version}>{version}</Text>
            </View>
          ) : null}
        </View>

        <Text style={styles.section}>Sobre la app</Text>
        <Card style={[styles.block, styles.cardTexto]}>
          <Text style={styles.parrafo}>
            CimAlert te ayuda a reportar incidentes en Tijuana, recibir alertas de lo que pasa cerca de ti y encontrar
            centros de apoyo y refugios en el mapa.
          </Text>
        </Card>

        <View style={[styles.block, styles.aviso911]}>
          <View style={styles.aviso911Icono}>
            <Feather name="phone" size={18} color={AVISO.icono} />
          </View>
          <View style={styles.aviso911Textos}>
            <Text style={styles.aviso911Titulo}>En una emergencia, llama al 911</Text>
            <Text style={styles.aviso911Texto}>
              CimAlert no reemplaza a los servicios de emergencia. Tus reportes no llegan al 911.
            </Text>
          </View>
        </View>

        <Text style={styles.section}>Equipo</Text>
        <Card style={[styles.block, styles.cardTexto]}>
          {/* Sin integrantes cargados, la tarjeta no se puede desplegar. */}
          {hayIntegrantes ? (
            <Pressable
              style={styles.equipoFila}
              onPress={() => setEquipoAbierto((abierto) => !abierto)}
              accessibilityRole="button"
              accessibilityState={{ expanded: equipoAbierto }}
              accessibilityHint={equipoAbierto ? 'Oculta a los integrantes' : 'Muestra a los integrantes'}
              hitSlop={8}
            >
              {encabezadoEquipo}
            </Pressable>
          ) : (
            <View style={styles.equipoFila}>{encabezadoEquipo}</View>
          )}
          {hayIntegrantes && equipoAbierto ? (
            <View style={styles.integrantes}>
              <View style={styles.divider} />
              {integrantes.map((nombre) => (
                <Text key={nombre} style={styles.integrante}>
                  {nombre}
                </Text>
              ))}
            </View>
          ) : null}
        </Card>

        {enlaces.length > 0 ? (
          <>
            <Text style={styles.section}>Legal y contacto</Text>
            <Card style={styles.block}>
              {enlaces.map((enlace, i) => (
                <React.Fragment key={enlace.id}>
                  {i > 0 ? <View style={styles.divider} /> : null}
                  <MenuRow
                    icon={enlace.icono}
                    title={enlace.titulo}
                    subtitle={enlace.subtitulo}
                    onPress={() => onAbrirEnlace?.(enlace)}
                  />
                </React.Fragment>
              ))}
            </Card>
          </>
        ) : null}

        <Text style={styles.copyright}>{copyright}</Text>
      </ScrollView>
    </View>
  );
};

// Rojos del aviso: el texto oscuro sobre el fondo claro pasa el contraste AA.
const AVISO = { fondo: perfilColors.dangerTint, icono: '#B91C1C', titulo: '#991B1B', texto: '#7F1D1D' };

const styles = StyleSheet.create({
  screen: { flex: 1, backgroundColor: perfilColors.screenBg },
  content: { paddingBottom: 32 },
  hero: {
    backgroundColor: perfilColors.primaryTint,
    alignItems: 'center',
    paddingBottom: 24,
  },
  logo: {
    width: 88,
    height: 88,
    borderRadius: 24,
    backgroundColor: perfilColors.primary,
    alignItems: 'center',
    justifyContent: 'center',
    marginTop: 4,
  },
  nombreApp: { fontFamily: fontFamily.bold, fontSize: 24, color: perfilColors.textPrimary, marginTop: 12 },
  // La pastilla es una View: un Text con fondo, borde redondo y overflow 'hidden' se recorta en Android.
  versionPill: {
    backgroundColor: perfilColors.card,
    borderRadius: perfilRadius.pill,
    paddingHorizontal: 12,
    paddingVertical: 4,
    marginTop: 6,
  },
  version: { fontFamily: fontFamily.medium, fontSize: 13, color: perfilColors.chevron },
  section: {
    fontFamily: fontFamily.semiBold,
    fontSize: 12,
    color: perfilColors.sectionLabel,
    textTransform: 'uppercase',
    marginTop: 20,
    marginBottom: 8,
    marginHorizontal: 20,
  },
  block: { marginHorizontal: 16 },
  cardTexto: { paddingVertical: 16 },
  parrafo: { fontFamily: fontFamily.regular, fontSize: 15, lineHeight: 22, color: '#374151' },
  aviso911: {
    flexDirection: 'row',
    alignItems: 'flex-start',
    gap: 12,
    backgroundColor: AVISO.fondo,
    borderRadius: perfilRadius.card,
    paddingHorizontal: 16,
    paddingVertical: 14,
    marginTop: 16,
  },
  aviso911Icono: {
    width: 36,
    height: 36,
    borderRadius: perfilRadius.icon,
    backgroundColor: perfilColors.card,
    alignItems: 'center',
    justifyContent: 'center',
  },
  aviso911Textos: { flex: 1, gap: 2 },
  aviso911Titulo: { fontFamily: fontFamily.semiBold, fontSize: 15, color: AVISO.titulo },
  aviso911Texto: { fontFamily: fontFamily.regular, fontSize: 13, lineHeight: 19, color: AVISO.texto },
  equipoFila: { flexDirection: 'row', alignItems: 'center', gap: 12 },
  iconBox: {
    width: 36,
    height: 36,
    borderRadius: perfilRadius.icon,
    backgroundColor: perfilColors.primaryTint,
    alignItems: 'center',
    justifyContent: 'center',
  },
  equipoTextos: { flex: 1 },
  equipoTitulo: { fontFamily: fontFamily.semiBold, fontSize: 15, color: perfilColors.textPrimary },
  equipoSubtitulo: { fontFamily: fontFamily.regular, fontSize: 13, color: perfilColors.textSecondary },
  integrantes: { marginTop: 12, gap: 10 },
  integrante: { fontFamily: fontFamily.regular, fontSize: 15, color: perfilColors.textPrimary },
  divider: { height: 1, backgroundColor: perfilColors.divider },
  copyright: { fontFamily: fontFamily.regular, textAlign: 'center', fontSize: 12, color: perfilColors.sectionLabel, marginTop: 24 },
});
