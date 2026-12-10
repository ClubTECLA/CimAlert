import {
  GoogleSignin,
  isErrorWithCode,
  isSuccessResponse,
  statusCodes,
} from '@react-native-google-signin/google-signin';
import { env } from '@/lib/env';

/**
 * Web Client ID de Google Cloud Console (tipo "Web application"). Con él, el ID token que da el SDK trae
 * ese ID como `aud`, que es uno de los que acepta el backend (GOOGLE_CLIENT_IDS). Va en el .env de la app:
 *   EXPO_PUBLIC_GOOGLE_WEB_CLIENT_ID=xxxxx.apps.googleusercontent.com
 * En Android además debe existir un Client ID de tipo "Android" con el paquete com.tecla.cimalert y el
 * SHA-1 del certificado con que se firma la app; si no, Google responde DEVELOPER_ERROR.
 */
export const GOOGLE_WEB_CLIENT_ID = env.googleWebClientId;
export const GOOGLE_IOS_CLIENT_ID = env.googleIosClientId;

export const isGoogleAuthConfigured = GOOGLE_WEB_CLIENT_ID.length > 0;

export type MotivoErrorGoogle = 'no-configurado' | 'sin-play-services' | 'sin-token' | 'fallo';

export class ErrorGoogle extends Error {
  constructor(
    public readonly motivo: MotivoErrorGoogle,
    message: string,
  ) {
    super(message);
    this.name = 'ErrorGoogle';
  }
}

let configurado = false;
function configurar() {
  if (configurado) return;

  GoogleSignin.configure({
    webClientId: GOOGLE_WEB_CLIENT_ID,
    iosClientId: GOOGLE_IOS_CLIENT_ID || undefined,
  });

  configurado = true;
}

/**
 * Abre el selector de cuentas de Google y devuelve el ID token para mandarlo a POST /auth/google.
 * Devuelve `null` si la persona lo cerró sin elegir cuenta (no es un error que haya que mostrar).
 */
export async function pedirIdTokenGoogle(): Promise<string | null> {
  if (!isGoogleAuthConfigured) {
    throw new ErrorGoogle(
      'no-configurado',
      'Falta EXPO_PUBLIC_GOOGLE_WEB_CLIENT_ID en el .env de la app.',
    );
  }

  configurar();

  try {
    await GoogleSignin.hasPlayServices({ showPlayServicesUpdateDialog: true });

    const respuesta = await GoogleSignin.signIn();
    if (!isSuccessResponse(respuesta)) return null;

    const { idToken } = respuesta.data;
    if (!idToken) {
      throw new ErrorGoogle('sin-token', 'Google no devolvió el ID token.');
    }

    return idToken;
  } catch (error) {
    if (error instanceof ErrorGoogle) throw error;

    if (isErrorWithCode(error)) {
      // Cerrar el selector, o tocar el botón dos veces mientras sigue abierto, no es un error.
      if (
        error.code === statusCodes.SIGN_IN_CANCELLED ||
        error.code === statusCodes.IN_PROGRESS
      ) {
        return null;
      }

      if (error.code === statusCodes.PLAY_SERVICES_NOT_AVAILABLE) {
        throw new ErrorGoogle(
          'sin-play-services',
          'Este teléfono no tiene los servicios de Google Play.',
        );
      }
    }

    // Conservamos el código y el mensaje originales para que la ventana de CimAlert
    // permita identificar la causa del fallo en la versión de producción.
    const codigo = isErrorWithCode(error) ? error.code : 'sin código';
    const mensaje = error instanceof Error ? error.message : String(error);

    console.error(`[google] Código: ${codigo}`);
    console.error(`[google] Mensaje: ${mensaje}`);

    throw new ErrorGoogle('fallo', `${codigo}: ${mensaje}`);
  }
}

/**
 * Olvida la cuenta de Google elegida, para que el próximo inicio de sesión vuelva a mostrar el selector.
 * No falla: si no se había entrado con Google no hay nada que cerrar.
 */
export async function cerrarSesionGoogle(): Promise<void> {
  if (!isGoogleAuthConfigured) return;

  try {
    configurar();
    await GoogleSignin.signOut();
  } catch {
    // Sin sesión de Google o sin servicios de Play: no hay nada que hacer.
  }
}