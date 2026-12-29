import { useCallback, useEffect, useState, useRef } from 'react';
import { useFocusEffect, useLocalSearchParams, useRouter } from 'expo-router';
import { Alert, Pressable, StyleSheet, Text, View, Modal } from 'react-native';
import { Feather } from '@expo/vector-icons';
import { AuthScreenShell } from '@/components/auth/AuthScreenShell';
import { AuthTabs, AuthTab } from '@/components/auth/AuthTabs';
import { TextField } from '@/components/auth/TextField';
import { PasswordField } from '@/components/auth/PasswordField';
import { PrimaryButton } from '@/components/auth/PrimaryButton';
import { GoogleButton } from '@/components/auth/GoogleButton';
import { TermsCheckbox } from '@/components/auth/TermsCheckbox';
import { ErrorGoogle, pedirIdTokenGoogle } from '@/services/googleAuth';
import {
  descartarIntentoDeSesion,
  esIntentoVigente,
  iniciarSesionYEntrar,
  nuevoIntentoDeSesion,
} from '@/features/sesion/entrar';
import { esTerminosRequeridos, mensajeErrorAuth, sesionApi } from '@/features/sesion/api';
import { esCorreoValido, PASSWORD_MIN } from '@/lib/correo';
import { puedeSimularSesion } from '@/lib/session';
import { colors } from '@/theme/colors';
import { fontFamily } from '@/theme/typography';
import { abrirTerminos, abrirPrivacidad } from '@/lib/documentosLegales'

export default function AuthScreen() {
  const router = useRouter();
  const params = useLocalSearchParams<{ tab?: string; email?: string }>();
  const [tab, setTab] = useState<AuthTab>(params.tab === 'login' ? 'login' : 'signup');
  const [mostrarAceptacionTerminos, setMostrarAceptacionTerminos] = useState(false);
  const [aceptoTerminosGoogle, setAceptoTerminosGoogle] = useState(false);

  const resolverAceptacionRef = useRef<((acepta: boolean) => void) | null>(null);

  // Al volver de recuperar la contraseña llegan `tab=login` y el correo: la pantalla ya existía,
  // así que el estado inicial no basta.
  useEffect(() => {
    if (params.tab === 'login') setTab('login');
    if (params.email) setEmail(params.email);
  }, [params.tab, params.email]);

  const [username, setUsername] = useState('');
  const [email, setEmail] = useState('');
  const [password, setPassword] = useState('');
  const [confirmPassword, setConfirmPassword] = useState('');
  const [acceptedTerms, setAcceptedTerms] = useState(false);
  const [rememberMe, setRememberMe] = useState(true); // Solo se usa en la pestaña de login; en registro siempre se recuerda.

  const [enviando, setEnviando] = useState(false);

  const correoValido = esCorreoValido(email);
  const canSubmitSignup =
    !!username.trim() &&
    correoValido &&
    password.length >= PASSWORD_MIN &&
    password === confirmPassword &&
    acceptedTerms;
  const canSubmitLogin = correoValido && !!password;

  // Al salir de esta pantalla (p. ej. a "¿Olvidaste la contraseña?", que la deja debajo en la pila), un
  // login o registro que siga en curso se descarta: si luego responde, no inicia sesión ni muestra errores.
  // También se quita el estado de carga, para que al volver los botones no sigan bloqueados.
  useFocusEffect(
    useCallback(
      () => () => {
        descartarIntentoDeSesion();
        setEnviando(false);
      },
      [],
    ),
  );

  // "Recordarme" solo está en la pestaña de iniciar sesión. Quien se registra, o entra con Google desde
  // "Crear cuenta", queda recordado, como en cualquier app recién instalada.
  const recordar = tab === 'login' ? rememberMe : true;

  /** Pide el token al backend y entra al mapa; si falla, avisa y deja el formulario como estaba. */
  const autenticar = async (accion: 'login' | 'registro') => {
    setEnviando(true);
    const intento = nuevoIntentoDeSesion();
    try {
      const { access_token, refresh_token } =
        accion === 'login'
          ? await sesionApi.login(email.trim(), password, recordar)
          : await sesionApi.register(email.trim(), username.trim(), password, acceptedTerms, recordar);
      iniciarSesionYEntrar(access_token, intento, { refreshToken: refresh_token ?? null, recordar });
    } catch (error) {
      // El error de un intento descartado o reemplazado por otro más nuevo ya no le importa al usuario.
      if (!esIntentoVigente(intento)) return;
      Alert.alert(
        accion === 'login' ? 'No se pudo iniciar sesión' : 'No se pudo crear la cuenta',
        mensajeErrorAuth(error, accion)
      );
    } finally {
      // Solo el intento vigente apaga la carga: uno viejo no debe apagar la de un intento más nuevo.
      if (esIntentoVigente(intento)) setEnviando(false);
    }
  };

  const pedirAceptacionTerminos = () =>
    new Promise<boolean>((resolve) => {
      resolverAceptacionRef.current = resolve;
      setAceptoTerminosGoogle(false);
      setMostrarAceptacionTerminos(true);
    });
  
  const resolverAceptacionTerminos = (acepta: boolean) => {
    setMostrarAceptacionTerminos(false);
    setAceptoTerminosGoogle(false);

    resolverAceptacionRef.current?.(acepta);
    resolverAceptacionRef.current = null;
  };

  /** Elige una cuenta de Google, manda su ID token al backend y entra al mapa. Si no había cuenta con
   * ese correo, el backend la crea. Cerrar el selector de Google no muestra ningún error. */
  const entrarConGoogle = async () => {
    setEnviando(true);
    const intento = nuevoIntentoDeSesion();
    try {
      const idToken = await pedirIdTokenGoogle();
      if (!idToken || !esIntentoVigente(intento)) return;

      let respuesta;
      try {
        respuesta = await sesionApi.loginGoogle(idToken, recordar, false);
      } catch (error) {
        if (!esTerminosRequeridos(error)) throw error;
        if (!esIntentoVigente(intento)) return;

        if (!(await pedirAceptacionTerminos()) || !esIntentoVigente(intento)) return;
        respuesta = await sesionApi.loginGoogle(idToken, recordar, true);
      }

      iniciarSesionYEntrar(respuesta.access_token, intento, {
        refreshToken: respuesta.refresh_token ?? null,
        recordar,
      });
    } catch (error) {
      if (!esIntentoVigente(intento)) return;
      Alert.alert(
        'No se pudo iniciar sesión con Google',
        error instanceof ErrorGoogle ? mensajeErrorGoogle(error) : mensajeErrorAuth(error, 'google')
      );
    } finally {
      if (esIntentoVigente(intento)) setEnviando(false);
    }
  };

  // Con mocks se entra con una sesión simulada para poder probar la app como usuario. El backend
  // crea la cuenta sin verificar el correo, así que el registro también entra directo.
  const registrarse = () => (puedeSimularSesion ? iniciarSesionYEntrar() : void autenticar('registro'));
  const iniciarSesion = () => (puedeSimularSesion ? iniciarSesionYEntrar() : void autenticar('login'));

  return (
    <AuthScreenShell title={tab === 'signup' ? 'Crear cuenta' : 'Iniciar sesión'}>
      <AuthTabs value={tab} onChange={setTab} />

      {tab === 'signup' ? (
        <>
          <TextField
            label="Nombre de usuario"
            placeholder="Alex Ramírez"
            value={username}
            onChangeText={setUsername}
            autoCapitalize="words"
            autoComplete="username"
            maxLength={100}
          />
          <CampoCorreo value={email} onChangeText={setEmail} />
          <PasswordField label="Contraseña" value={password} onChangeText={setPassword} />
          {password.length > 0 && password.length < PASSWORD_MIN && (
            <Text style={styles.ayuda}>Usa al menos {PASSWORD_MIN} caracteres.</Text>
          )}
          <PasswordField
            label="Confirmar contraseña"
            value={confirmPassword}
            onChangeText={setConfirmPassword}
          />
          <TermsCheckbox checked={acceptedTerms} onChange={setAcceptedTerms} onPressTerms={abrirTerminos} onPressPrivacy={abrirPrivacidad}/>

          <PrimaryButton
            label={enviando ? 'Creando cuenta…' : 'Registrarse'}
            disabled={!canSubmitSignup || enviando}
            onPress={registrarse}
          />
        </>
      ) : (
        <>
          <CampoCorreo value={email} onChangeText={setEmail} />
          <PasswordField label="Contraseña" value={password} onChangeText={setPassword} />

          <View style={styles.loginLinksRow}>
            <Pressable
              style={styles.rememberRow}
              onPress={() => setRememberMe((v) => !v)}
              accessibilityRole="checkbox"
              accessibilityState={{ checked: rememberMe }}
              hitSlop={8}
            >
              <View style={[styles.checkbox, rememberMe && styles.checkboxChecked]}>
                {rememberMe ? <Feather name="check" size={14} color={colors.white} /> : null}
              </View>
              <Text style={styles.rememberLabel}>Recordarme</Text>
            </Pressable>
            <Pressable onPress={() => router.push('/(auth)/recuperar')}>
              <Text style={styles.forgotLabel}>¿Olvidaste la contraseña?</Text>
            </Pressable>
          </View>

          <PrimaryButton
            label={enviando ? 'Ingresando…' : 'Iniciar sesión'}
            showArrow={false}
            disabled={!canSubmitLogin || enviando}
            onPress={iniciarSesion}
          />
        </>
      )}

      <View style={styles.divider}>
        <View style={styles.dividerLine} />
        <Text style={styles.dividerLabel}>O</Text>
        <View style={styles.dividerLine} />
      </View>

      <GoogleButton
        onPress={() => (puedeSimularSesion ? iniciarSesionYEntrar() : void entrarConGoogle())}
        disabled={enviando}
      />
      
      <Modal
        visible={mostrarAceptacionTerminos}
        transparent
        animationType='fade'
        onRequestClose={() => resolverAceptacionTerminos(false)}
      >
        <View style={styles.modalOverlay}>
          <View style={styles.modalContainer}>
            <Text style={styles.modalTitle}>
              Terminos y condiciones
            </Text>

            <Text style={styles.modalDescription}>
              Para crear tu cuenta con Google necesitas aceptar los
              Terminos de servicio y el Aviso de privacidad de CimAlert.
            </Text>
            <View style={styles.modalCheckboxRow}>
              <Pressable
                style={styles.modalCheckboxRow}
                onPress={() => setAceptoTerminosGoogle((current) => !current)}
                accessibilityRole='checkbox'
                accessibilityLabel="Acepto los Términos de servicio y el Aviso de privacidad"
                accessibilityState={{ checked: aceptoTerminosGoogle }}
              >
                <View
                  style={[
                    styles.modalCheckbox,
                    aceptoTerminosGoogle && styles.modalCheckboxChecked,
                  ]}
                >
                  {aceptoTerminosGoogle && (
                    <Feather name="check" size={15} color={colors.white} />
                  )}
                </View>
              </Pressable>

              <View style={styles.modalCheckboxContent}>
                <Text style={styles.modalCheckboxText}>
                  He leído y acepto los documentos de CimAlert.
                </Text>
                <Pressable onPress={abrirTerminos} accessibilityRole="link">
                  <Text style={styles.modalLink}>Términos de servicio</Text>
                </Pressable>

                <Pressable onPress={abrirPrivacidad} accessibilityRole="link">
                  <Text style={styles.modalLink}>Aviso de privacidad</Text>
                </Pressable>
              </View>
            </View>

            <View style={styles.modalAction}>
              <Pressable
                style={styles.modalCancelButton}
                onPress={() => resolverAceptacionTerminos(false)}
              >
                <Text style={styles.modalCancelText}>Cancelar</Text>
              </Pressable>

              <Pressable
                style={[
                  styles.modalAcceptButton,
                  !aceptoTerminosGoogle && styles.modalAcceptDisabled,
                ]}
                disabled={!aceptoTerminosGoogle}
                onPress={() => resolverAceptacionTerminos(true)}
                >
                  <Text style={styles.modalAcceptText}>
                    Aceptar y continuar
                  </Text>
                </Pressable>
            </View>
          </View>
        </View>
      </Modal>
    </AuthScreenShell>
  );
}

/** Mensaje de un fallo del lado de Google, antes de llegar al backend. */
function mensajeErrorGoogle(error: ErrorGoogle): string {
  switch (error.motivo) {
    case 'no-configurado':
      return 'El inicio de sesión con Google no está configurado en esta versión de la app.';
    case 'sin-play-services':
      return error.message;
    default:
      return error.message || 'Google no respondió. Inténtalo de nuevo.';
  }
}

/** Campo de correo con el teclado y el autocompletado del sistema para correos. */
function CampoCorreo(props: { value: string; onChangeText: (texto: string) => void }) {
  return (
    <TextField
      label="Correo electrónico"
      placeholder="tucorreo@ejemplo.com"
      keyboardType="email-address"
      autoCapitalize="none"
      autoCorrect={false}
      autoComplete="email"
      textContentType="emailAddress"
      {...props}
    />
  );
}

const styles = StyleSheet.create({
  ayuda: {
    marginTop: -8,
    fontFamily: fontFamily.regular,
    fontSize: 12,
    color: colors.textMuted,
  },
  loginLinksRow: {
    flexDirection: 'row',
    alignItems: 'center',
    justifyContent: 'space-between',
  },
  rememberRow: {
    flexDirection: 'row',
    alignItems: 'center',
    gap: 8,
  },
  checkbox: {
    width: 20,
    height: 20,
    borderRadius: 6,
    borderWidth: 1.5,
    borderColor: colors.checkboxBorder,
    alignItems: 'center',
    justifyContent: 'center',
  },
  checkboxChecked: {
    backgroundColor: colors.primary,
    borderColor: colors.primary,
  },
  rememberLabel: {
    fontFamily: fontFamily.medium,
    fontSize: 13,
    color: colors.textMuted,
  },
  forgotLabel: {
    fontFamily: fontFamily.semiBold,
    fontSize: 13,
    color: colors.link,
  },
  divider: {
    flexDirection: 'row',
    alignItems: 'center',
    gap: 14,
  },
  dividerLine: {
    flex: 1,
    height: 1,
    backgroundColor: colors.inputBorder,
  },
  dividerLabel: {
    fontFamily: fontFamily.regular,
    fontSize: 13,
    color: colors.textMuted,
  },
  modalOverlay: {
    flex: 1,
    backgroundColor: 'rgba(0,0,0,0.5)',
    justifyContent: 'center',
    alignItems: 'center',
    padding: 24,
  },
  modalContainer: {
    width: '100%',
    maxWidth: 420,
    backgroundColor: colors.appBackground,
    borderRadius: 16,
    padding: 22,
    gap: 16,
  },
  modalTitle: {
    fontFamily: fontFamily.bold,
    fontSize: 18,
    color: colors.textPrimary,
  },
  modalDescription: {
    fontFamily: fontFamily.regular,
    fontSize: 14,
    lineHeight: 21,
    color: colors.textMuted,
  },
  modalCheckboxRow: {
    flexDirection: 'row',
    alignItems: 'flex-start',
    gap: 12,
  },
  modalCheckbox: {
    width: 22,
    height: 22,
    borderRadius: 6,
    borderWidth: 1.5,
    borderColor: colors.checkboxBorder,
    marginTop: 2,
  },
  modalCheckboxChecked: {
    backgroundColor: colors.primary,
    borderColor: colors.primary,
  },
  modalCheckboxText: {
    flex: 1,
    fontFamily: fontFamily.regular,
    fontSize: 13,
    lineHeight: 19,
    color: colors.textMuted,
  },
  modalLink: {
    color: colors.primary,
    textDecorationLine: 'underline',
  },
  modalAction: {
    flexDirection: 'row',
    justifyContent: 'flex-end',
    alignItems: 'center',
    gap: 12,
  },
  modalCancelButton: {
    paddingHorizontal: 12,
    paddingVertical: 10,
  },
  modalCancelText: {
    fontFamily: fontFamily.medium,
    fontSize: 14,
    color: colors.textMuted,
  },
  modalAcceptButton: {
    backgroundColor: colors.primary,
    paddingHorizontal: 16,
    paddingVertical: 12,
    borderRadius: 10,
  },
  modalAcceptDisabled: {
    opacity: 0.5,
  },
  modalAcceptText: {
    fontFamily: fontFamily.medium,
    fontSize: 14,
    color: '#FFFFFF',
  },
  modalCheckboxControl: {
    paddingTop: 2,
  },
  modalCheckboxContent: {
    flex: 1,
    gap: 6,
  },
});