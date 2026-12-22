import React, { useEffect, useMemo, useRef, useState } from 'react';
import {
  ActivityIndicator,
  Animated,
  BackHandler,
  Dimensions,
  Pressable,
  ScrollView,
  StyleSheet,
  Text,
  View,
  TextInput,
  Keyboard,
  KeyboardAvoidingView,
  Platform,
} from 'react-native';
import { router, Stack } from 'expo-router';
import { useSafeAreaInsets } from 'react-native-safe-area-context';
import { SendIcon } from '@/components/icons/SendIcon';
import { useMapaTargetStore } from '@/features/mapa/mapaTargetStore';
import { useEnLinea } from '@/lib/red';
import { resolverCategoria } from '@/features/categorias/categorias';
import { useCategorias, useEtiquetasDe } from '@/features/reportes/hooks';
import { useCrearReporte } from '@/features/reportes/useCrearReporte';
import { AvisoEmergencia } from '@/features/reportes/crear/AvisoEmergencia';
import { CategoriaCard } from '@/features/reportes/crear/CategoriaCard';
import { CerrarButton } from '@/features/reportes/crear/CerrarButton';
import { ReporteCreado } from '@/features/reportes/crear/ReporteCreado';
import { ReporteDuplicado } from '@/features/reportes/crear/ReporteDuplicado';
import { EtiquetaChip } from '@/features/reportes/crear/EtiquetaChip';
import { FotoReporte } from '@/features/reportes/crear/FotoReporte';
import { UbicacionActual } from '@/features/reportes/crear/UbicacionActual';
import {
  categoriasDelPicker,
  categoriasVisibles,
  etiquetasVisibles,
  MAX_ETIQUETAS,
  mensajeSinEtiquetas,
} from '@/features/reportes/crear/categorias';
import { colors } from '@/theme/colors';
import { fontFamily } from '@/theme/typography';

const pares = <T,>(items: T[]): T[][] => {
  const filas: T[][] = [];
  for (let i = 0; i < items.length; i += 2) filas.push(items.slice(i, i + 2));
  return filas;
};

const MAX_COMENTARIO = 500;

/** Presenta el formulario de reporte (categoría única) y los pasos de duplicado y confirmación del reporte. */
export default function CrearReporte() {
  const insets = useSafeAreaInsets();
  const {
    form,
    errors,
    isSubmitting,
    submitError,
    creado,
    creadoViaDuplicado,
    duplicado,
    preparandoFoto,
    errorSeleccionFoto,
    sinPermisoCamara,
    errorFoto,
    subiendoFoto,
    elegirFoto,
    quitarFoto,
    reintentarFoto,
    elegirCategoria,
    toggleTag,
    setLocation,
    submit,
    confirmarEsElMismo,
    seguirReportando,
    cancelarAvistamiento,
    setComentario,
    errorComentario,
    publicandoComentario,
    reintentarComentario,
    errorEtiquetas,
    enviandoEtiquetas,
    reintentarEtiquetas,
  } = useCrearReporte();
  const setTarget = useMapaTargetStore((s) => s.setTarget);
  // Las categorías salen del catálogo del backend (con el orden del Figma primero), no de una lista fija.
  const catalogo = useCategorias();
  const picker = useMemo(() => categoriasDelPicker(catalogo), [catalogo]);
  const categoriaElegida = form.categorias[0];
  const { etiquetas: delCatalogo, estado: estadoCatalogo, recargar: recargarCatalogo } = useEtiquetasDe(categoriaElegida);
  const datosDe = (cat: string) => {
    const { etiqueta, color } = resolverCategoria(cat, catalogo);
    return { etiqueta, color };
  };
  const enLinea = useEnLinea();
  const [expandido, setExpandido] = useState(false);
  const [todasEtiquetas, setTodasEtiquetas] = useState(false);
  const [avisoEmergenciaCerrado, setAvisoEmergenciaCerrado] = useState(false);
  const slide = useRef(new Animated.Value(Dimensions.get('window').height)).current;
  const scrollRef = useRef<ScrollView>(null);
  const [tecladoVisible, setTecladoVisible] = useState(false);

  useEffect(() => {
    const ios = Platform.OS === 'ios';
    const mostrar = Keyboard.addListener(ios ? 'keyboardWillShow' : 'keyboardDidShow', () => setTecladoVisible(true));
    const ocultar = Keyboard.addListener(ios ? 'keyboardWillHide' : 'keyboardDidHide', () => setTecladoVisible(false));

    const abierto = Keyboard.addListener('keyboardDidShow', () => {
      setTimeout(() => scrollRef.current?.scrollToEnd({ animated: true }), 50);
    });
    return () => {
      mostrar.remove();
      ocultar.remove();
      abierto.remove();
    };
  }, []);

  useEffect(() => {
    Animated.timing(slide, { toValue: 0, duration: 260, useNativeDriver: true }).start();
  }, [slide]);

  useEffect(() => {
    if (!expandido) return;
    const sub = BackHandler.addEventListener('hardwareBackPress', () => {
      setExpandido(false);
      return true;
    });
    return () => sub.remove();
  }, [expandido]);

  // Mientras se envía el reporte o se sube su foto no se puede salir: si no, la foto queda sin resultado
  // a la vista. Al terminar ambas operaciones, la salida vuelve a estar disponible.
  //Mientras se envian las etiquetas tampoco se sale, si fallan el aviso y el reintento siguen aqui
  const ocupado = isSubmitting || subiendoFoto || enviandoEtiquetas;
  useEffect(() => {
    if (!ocupado) return;
    const sub = BackHandler.addEventListener('hardwareBackPress', () => true);
    return () => sub.remove();
  }, [ocupado]);

  if (creado) {
    return (
      <>
        {/*En iOS tampoco se cierra deslizando mientras se envia el reporte, su foto o sus etiquetas*/}
        <Stack.Screen options={{ gestureEnabled: !ocupado }} />
        <ReporteCreado
          reporte={creado}
          viaDuplicado={creadoViaDuplicado}
          errorFoto={errorFoto}
          subiendoFoto={subiendoFoto}
          onReintentarFoto={reintentarFoto}
          errorComentario={errorComentario}
          publicandoComentario={publicandoComentario}
          onReintentarComentario={() => void reintentarComentario()}
          errorEtiquetas={errorEtiquetas}
          enviandoEtiquetas={enviandoEtiquetas}
          onReintentarEtiquetas={() => void reintentarEtiquetas()}
          ocupado={ocupado}
          onVer={() => {
            if (ocupado) return;
            setTarget({ lat: creado.lat, lng: creado.lng, nombre: creado.titulo, reporteId: creado.id });
            router.back();
          }}
          onVolver={() => {
            if (!ocupado) router.back();
          }}
        />
        {/* Sugerencia de marcar al 911 encima de la confirmación; se muestra una vez por reporte. */}
        <AvisoEmergencia visible={!avisoEmergenciaCerrado} onCerrar={() => setAvisoEmergenciaCerrado(true)} />
      </>
    );
  }

  const cerrar = () => {
    if (!ocupado) router.back();
  };
  const errorCategoria = !!errors.categoria;
  // Si la elegida viene de "+ Ver mas" y no cabe en la grilla, ocupa el último lugar de la grilla.
  const visibles = categoriasVisibles(form.categorias, picker);
  //Informacion adicional: contraida muestra las primeras y las marcadas; con Ver mas, todas
  const contraidas = etiquetasVisibles(delCatalogo, form.tags, false);
  const hayMasEtiquetas = contraidas.length < delCatalogo.length;
  const etiquetas = todasEtiquetas && hayMasEtiquetas ? delCatalogo : contraidas;

  return (
    <View style={styles.root}>
      {/*En iOS tampoco se cierra deslizando mientras se envia el reporte*/}
      <Stack.Screen options={{ gestureEnabled: !ocupado }} />
      <Pressable style={styles.backdrop} onPress={cerrar} accessibilityLabel="Cerrar" />

      {/* ── Lista expandida de categorías ("+ Ver mas") ─────────────────── */}
      {expandido ? (
        <View
          style={[
            styles.expandido,
            { top: insets.top + 60, maxHeight: Dimensions.get('window').height - (insets.top + 60) - (Math.max(insets.bottom, 0) + 53) },
          ]}
        >
          <ScrollView contentContainerStyle={styles.expandidoContenido} showsVerticalScrollIndicator={false}>
            <View style={styles.expandidoCabecera}>
              <Text style={[styles.label, styles.expandidoLabel]}>¿Qué está pasando?</Text>
              <CerrarButton variant="rojo" onPress={() => setExpandido(false)} />
            </View>
            <View style={styles.grid}>
              {pares(picker).map((fila, i) => (
                <View key={i} style={styles.fila}>
                  {fila.map((cat) => (
                    <CategoriaCard
                      key={cat}
                      compact
                      categoria={cat}
                      {...datosDe(cat)}
                      selected={form.categorias.includes(cat)}
                      onPress={() => {
                        elegirCategoria(cat);
                        setExpandido(false);
                      }}
                    />
                  ))}
                  {fila.length === 1 && <View style={styles.huecoCategoria} />}
                </View>
              ))}
            </View>
          </ScrollView>
        </View>
      ) : duplicado ? (
        /* ── "¿Es el mismo incidente?" ───────────────────────────────────── */
        <View style={styles.duplicadoWrap}>
          <ReporteDuplicado
            reporte={duplicado.reporte}
            distanciaM={duplicado.distanciaM}
            confirmando={isSubmitting}
            error={submitError}
            onConfirmar={() => void confirmarEsElMismo()}
            onRechazar={() => void seguirReportando()}
            onCerrar={cancelarAvistamiento}
          />
        </View>
      ) : (
        /* ── Hoja "Reportar un incidente" ────────────────────────────────── */
        <KeyboardAvoidingView style={styles.tecladoWrap} behavior='padding' pointerEvents='box-none'>
          <Animated.View style={[styles.sheet, { marginTop: insets.top + 8, transform: [{ translateY: slide }] }]}>
            <View style={styles.cabecera}>
              <View>
                <Text style={styles.titulo}>Reportar un incidente</Text>
                <Text style={styles.subtitulo}>Tu reporte ayuda a toda la comunidad</Text>
              </View>
              <CerrarButton onPress={cerrar} />
            </View>

            <ScrollView
            ref={scrollRef}
              style={styles.flex}
              contentContainerStyle={styles.contenido}
              showsVerticalScrollIndicator={false}
              keyboardShouldPersistTaps="handled"
              keyboardDismissMode="on-drag"
            >
              {/* Ubicación */}
              <Text style={styles.label}>Ubicación (Actual)</Text>
              <View style={styles.mapaWrap}>
                <UbicacionActual lat={form.lat} lng={form.lng} onLocationChange={setLocation} />
              </View>
              {!!errors.ubicacion && <Text style={styles.error}>{errors.ubicacion}</Text>}

              {/* Categoría */}
              <View style={[styles.filaLabel, styles.seccionCategoria]}>
                <Text style={[styles.label, styles.tituloCategoria, errorCategoria && styles.labelError]}>
                  {errorCategoria ? '¿Qué está pasando? · OBLIGATORIO' : '¿Qué está pasando?'}
                </Text>
                <Pressable onPress={() => setExpandido(true)} accessibilityRole="button" hitSlop={8}>
                  <Text style={styles.verMas}>+ Ver mas</Text>
                </Pressable>
              </View>
              <View style={[styles.grid, errorCategoria && styles.gridError]}>
                {pares(visibles).map((fila, i) => (
                  <View key={i} style={styles.fila}>
                    {fila.map((cat) => (
                      <CategoriaCard
                        key={cat}
                        categoria={cat}
                        {...datosDe(cat)}
                        selected={form.categorias.includes(cat)}
                        dimmed={errorCategoria}
                        onPress={() => elegirCategoria(cat)}
                      />
                    ))}
                    {fila.length === 1 && <View style={styles.huecoCategoria} />}
                  </View>
                ))}
              </View>

              {/* Foto */}
              <Text style={[styles.label, styles.seccionFoto]}>toma o sube una foto (opcional)</Text>
              <FotoReporte
                fotoUri={form.fotoUri}
                preparando={preparandoFoto}
                error={errorSeleccionFoto}
                sinPermisoCamara={sinPermisoCamara}
                deshabilitado={isSubmitting}
                onElegir={elegirFoto}
                onQuitar={quitarFoto}
              />

              {/* Información adicional (etiquetas por categoría) */}
              <View style={[styles.filaLabel, styles.seccionDescripcion]}>
                <Text style={styles.label}>Información adicional</Text>
                {hayMasEtiquetas && (
                  <Pressable onPress={() => setTodasEtiquetas((v) => !v)} accessibilityRole="button" hitSlop={8}>
                    <Text style={styles.verMas}>{todasEtiquetas ? '− Ver menos' : '+ Ver mas'}</Text>
                  </Pressable>
                )}
              </View>
              {etiquetas.length === 0 ? (
                <Pressable
                  onPress={recargarCatalogo}
                  disabled={!categoriaElegida || estadoCatalogo !== 'error'}
                  accessibilityRole={categoriaElegida && estadoCatalogo === 'error' ? 'button' : 'text'}
                >
                  <Text style={styles.etiquetasVacio}>{mensajeSinEtiquetas(!!categoriaElegida, estadoCatalogo)}</Text>
                </Pressable>
              ) : (
                <View style={styles.chips}>
                  {etiquetas.map((tag) => (
                    <EtiquetaChip
                      key={tag.id}
                      etiqueta={tag.nombre}
                      categoria={categoriaElegida}
                      activa={form.tags.includes(tag.id)}
                      onPress={() => toggleTag(tag.id)}
                    />
                  ))}
                </View>
              )}
              {form.tags.length >= MAX_ETIQUETAS && (
                <Text style={styles.etiquetasVacio}>Puedes marcar hasta {MAX_ETIQUETAS} etiquetas.</Text>
              )}
              {/* Comentarios */}
              <Text style={[styles.label, styles.seccionComentario]}>Comentario (opcional)</Text>
              <View style={styles.escribir}>
                <TextInput
                  value={form.comentario ?? ''}
                  onChangeText={setComentario}
                  placeholder="Escribe un comentario"
                  placeholderTextColor={colors.textMuted}
                  returnKeyType="done"
                  submitBehavior="blurAndSubmit"
                  maxLength={MAX_COMENTARIO}
                  multiline
                  textAlignVertical='top'
                  style={styles.campo}
                  editable={!isSubmitting}
                />
              </View>
            </ScrollView>

            <View style={[styles.pie, { paddingBottom: (tecladoVisible ? 0 : Math.max(insets.bottom, 0)) + 12}]}>
              {!!submitError && (
                <Text style={[styles.error, styles.errorEnvio]} accessibilityLiveRegion="polite">
                  {submitError}
                </Text>
              )}
              {!enLinea && !submitError && (
                <Text style={styles.avisoSinConexion}>
                  Sin conexión: tu reporte no se podrá enviar hasta que vuelvas a estar en línea.
                </Text>
              )}
              <Pressable
                onPress={() => void submit()}
                disabled={isSubmitting}
                accessibilityRole="button"
                accessibilityLabel="Enviar reporte"
                style={[styles.enviar, isSubmitting && styles.enviarDeshabilitado]}
              >
                {isSubmitting ? (
                  <ActivityIndicator color={colors.white} />
                ) : (
                  <>
                    <SendIcon size={22} />
                    <Text style={styles.enviarTexto}>Enviar reporte</Text>
                  </>
                )}
              </Pressable>
            </View>
          </Animated.View>
        </KeyboardAvoidingView>

      )}
    </View>
  );
}

const styles = StyleSheet.create({
  // Hueco de la fila con una sola tarjeta: la deja del mismo ancho que las demás.
  huecoCategoria: {
    flex: 1,
  },
  flex: {
    flex: 1,
  },
  root: {
    flex: 1,
  },
  backdrop: {
    ...StyleSheet.absoluteFill,
    backgroundColor: colors.backdrop,
  },

  // ── Hoja ─────────────────────────────────────────────────────────────────
  sheet: {
    flex: 1,
    backgroundColor: colors.white,
    borderTopLeftRadius: 17.575,
    borderTopRightRadius: 17.575,
    borderWidth: 1.307,
    borderBottomWidth: 0,
    borderColor: colors.borderSubtle,
    overflow: 'hidden',
    elevation: 16,
  },
  cabecera: {
    height: 78.2,
    flexDirection: 'row',
    alignItems: 'center',
    justifyContent: 'space-between',
    paddingLeft: 17.6,
    paddingRight: 12,
    backgroundColor: 'rgba(255,255,255,0.95)',
    borderBottomWidth: 1.307,
    borderBottomColor: colors.borderSubtle,
  },
  titulo: {
    fontFamily: fontFamily.bold,
    fontSize: 17.575,
    lineHeight: 26.36,
    letterSpacing: -0.4394,
    color: colors.ink,
  },
  subtitulo: {
    fontFamily: fontFamily.regular,
    fontSize: 13.18,
    lineHeight: 19.77,
    color: colors.slate,
  },
  contenido: {
    paddingHorizontal: 19,
    paddingTop: 14,
    paddingBottom: 24,
  },

  // ── Secciones ────────────────────────────────────────────────────────────
  label: {
    fontFamily: fontFamily.semiBold,
    fontSize: 15,
    lineHeight: 18.12,
    letterSpacing: 0.3021,
    textTransform: 'uppercase',
    color: colors.labelMuted,
  },
  labelError: {
    color: colors.errorLabel,
  },
  filaLabel: {
    flexDirection: 'row',
    alignItems: 'center',
    justifyContent: 'space-between',
    gap: 12,
  },
  // Con el aviso "OBLIGATORIO" el título es largo: debe encogerse para que "+ Ver mas" no se corte.
  tituloCategoria: {
    flexShrink: 1,
  },
  verMas: {
    fontFamily: fontFamily.bold,
    fontSize: 14,
    lineHeight: 18,
    color: colors.linkBlue,
  },
  mapaWrap: {
    marginTop: 5.4,
  },
  seccionCategoria: {
    marginTop: 22,
  },
  seccionFoto: {
    marginTop: 21,
  },
  seccionDescripcion: {
    marginTop: 24,
  },
  error: {
    marginTop: 4,
    fontFamily: fontFamily.regular,
    fontSize: 12,
    color: colors.errorLabel,
  },
  errorEnvio: {
    marginBottom: 8,
    textAlign: 'center',
  },
  avisoSinConexion: {
    marginBottom: 8,
    fontFamily: fontFamily.regular,
    fontSize: 12,
    color: colors.slate,
    textAlign: 'center',
  },

  duplicadoWrap: {
    position: 'absolute',
    left: 0,
    right: 0,
    bottom: 0,
  },

  // ── Cuadrícula de categorías ─────────────────────────────────────────────
  grid: {
    marginTop: 9.6,
    gap: 3.5,
  },
  gridError: {
    // Recuadro rojo punteado que rodea la cuadrícula sin mover el layout.
    marginHorizontal: -6,
    marginTop: 3.6,
    marginBottom: -6,
    padding: 4,
    borderWidth: 2,
    borderStyle: 'dashed',
    borderColor: colors.errorBorder,
    borderRadius: 22,
    backgroundColor: colors.errorFill,
  },
  fila: {
    flexDirection: 'row',
    gap: 3.6,
  },

  // ── Etiquetas ────────────────────────────────────────────────────────────
  chips: {
    marginTop: 7,
    flexDirection: 'row',
    flexWrap: 'wrap',
    gap: 9.8,
  },
  etiquetasVacio: {
    marginTop: 8,
    fontFamily: fontFamily.regular,
    fontSize: 14,
    color: colors.labelMuted,
  },

  // ── Enviar ───────────────────────────────────────────────────────────────
  pie: {
    paddingHorizontal: 19,
    paddingTop: 12,
    backgroundColor: colors.white,
  },
  // Botón "Enviar reporte" (Figma 16, Button/Enviar reporte): 60 px, píldora roja, icono de 22 px.
  enviar: {
    height: 60,
    borderRadius: 999,
    paddingHorizontal: 28,
    flexDirection: 'row',
    alignItems: 'center',
    justifyContent: 'center',
    gap: 10,
    backgroundColor: colors.reportRed,
    elevation: 4,
    shadowColor: colors.reportRed,
  },
  enviarDeshabilitado: {
    opacity: 0.7,
  },
  enviarTexto: {
    fontFamily: fontFamily.bold,
    fontSize: 18,
    color: colors.white,
  },

  // ── Lista expandida ──────────────────────────────────────────────────────
  expandido: {
    position: 'absolute',
    left: 14,
    right: 14,
    backgroundColor: colors.white,
    borderRadius: 20,
    overflow: 'hidden',
    elevation: 16,
  },
  expandidoContenido: {
    padding: 17,
    paddingBottom: 24,
  },
  expandidoCabecera: {
    flexDirection: 'row',
    alignItems: 'center',
    justifyContent: 'space-between',
  },
  expandidoLabel: {
    fontSize: 14.08,
    letterSpacing: 0.2835,
  },
  escribir: {
    width: '100%',
    marginTop: 8,
  },
  campo: {
    width: '100%',
    minHeight: 100,
    paddingHorizontal: 12,
    paddingVertical: 12,
    borderRadius: 12,
    borderWidth: 1,
    borderColor: colors.divider,
    fontFamily: fontFamily.regular,
    fontSize: 14,
    color: colors.ink,
  },
  seccionComentario: {
    marginTop: 24,
  },
  tecladoWrap: {
    ...StyleSheet.absoluteFill,
  },
});
