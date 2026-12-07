import { ApiError, ErrorRed, http } from '@/lib/http';

/** Respuesta de POST /auth/login, /auth/register y /auth/refresh (shared/openapi/schemas/auth/auth_response.yaml). */
export interface AuthResponseApi {
  access_token: string;
  token_type: string;
  expires_in: number;
  user: { id: string; email: string; username: string };
  /** Llega porque la app pide `client: "mobile"`; con él se renueva el token de acceso al vencer. */
  refresh_token?: string;
}

/** Respuesta de POST /auth/google: además dice si esta petición creó la cuenta. */
export interface GoogleAuthResponseApi extends AuthResponseApi {
  created: boolean;
}

// Todas son rutas públicas (security: [] en el contrato): van sin el token de la sesión (`auth: false`).
// Así, si alguien con sesión abierta se equivoca de contraseña, el 401 no le cierra la sesión.
const publica = { auth: false } as const;

/** Lo que piden todas las formas de abrir sesión: `remember_me` es "Recordarme" (la sesión dura hasta
 * 90 días en vez de 7) y `client: "mobile"` hace que el refresh token llegue en el body. */
const sesion = (recordar: boolean) => ({ remember_me: recordar, client: 'mobile' as const });

export const sesionApi = {
  login: (email: string, password: string, recordar: boolean) =>
    http<AuthResponseApi>(
      '/auth/login',
      { method: 'POST', body: JSON.stringify({ email, password, ...sesion(recordar) }) },
      publica,
    ),
  register: (email: string, username: string, password: string, acepta_terminos: boolean, recordar: boolean) =>
    http<AuthResponseApi>(
      '/auth/register',
      { method: 'POST', body: JSON.stringify({ email, username, acepta_terminos, password, ...sesion(recordar) }) },
      publica,
    ),
  /** Inicia sesión con el ID token que da el SDK de Google; si no hay cuenta, la crea (`created`). */
  loginGoogle: (idToken: string, recordar: boolean, aceptaTerminos = false) =>
    http<GoogleAuthResponseApi>(
      '/auth/google',
      { method: 'POST', body: JSON.stringify({ id_token: idToken, ...(aceptaTerminos && { acepta_terminos: true }),...sesion(recordar) }) },
      publica,
    ),
  /** Revoca el refresh token de la sesión (204 aunque ya no exista). Sin refresh token (una sesión de antes
   * de la renovación) no hay nada que revocar y se manda sin body. */
  logout: (refreshToken?: string | null) =>
    http<void>(
      '/auth/logout',
      { method: 'POST', ...(refreshToken && { body: JSON.stringify({ refresh_token: refreshToken }) }) },
      publica,
    ),
  /** Manda un PIN de 6 dígitos al correo. Responde 202 exista o no la cuenta, para no revelar cuáles existen. */
  solicitarRecuperacion: (email: string) =>
    http<void>('/auth/recovery', { method: 'POST', body: JSON.stringify({ email }) }, publica),
  /** Valida el PIN y devuelve un token de un solo uso para cambiar la contraseña. Un PIN correcto ya no
   * vuelve a servir: si se pierde el token, hay que pedir otro código. */
  verificarRecuperacion: (email: string, pin: string) =>
    http<VerifyRecoveryResponseApi>(
      '/auth/recovery/verify',
      { method: 'POST', body: JSON.stringify({ email, pin }) },
      publica,
    ),
  /** Cambia la contraseña con el token de verificarRecuperacion (204). No devuelve token de sesión: hay que
   * iniciar sesión. */
  restablecerContrasena: (resetToken: string, newPassword: string) =>
    http<void>(
      '/auth/recovery/reset',
      { method: 'POST', body: JSON.stringify({ reset_token: resetToken, new_password: newPassword }) },
      publica,
    ),

  /** Elimina la cuenta de quien tiene la sesion abierta (204, sin cuerpo). Solo ciudadanos: otros roles
   * reciben 403. Va CON el token de la sesion, por eso no lleva `publica`.
   */
  eliminarCuenta: () => http<void>('/auth/me', { method: 'DELETE'}),
};

/** Respuesta de POST /auth/recovery/verify (shared/openapi/schemas/auth/verify_recovery_response.yaml). */
export interface VerifyRecoveryResponseApi {
  reset_token: string;
}

/** Lo que vence y cuánto se puede intentar (backend/internal/usuario/recovery.go). El token de reset
 * también vence a los 15 minutos, contados desde que se verifica el código. */
export const RECUPERACION = { minutosVigencia: 15, intentosPin: 5, codigosPorHora: 3 } as const;

/** El 400 de la recuperación por PIN incorrecto, vencido o sin intentos (en /verify) o por token de reset
 * inválido o vencido (en /reset). El backend no distingue y responde lo mismo en ambos. */
export function esErrorDeCodigo(error: unknown): boolean {
  // El otro 400 posible es el de la contraseña (8 a 72 bytes); ese menciona "password".
  return error instanceof ApiError && error.status === 400 && !/password/i.test(error.message);
}

/** 428 de /auth/google: la cuenta es nueva y falta aceptar los terminos. */
export function esTerminosRequeridos(error: unknown): boolean {
  return error instanceof ApiError && error.status == 428;
}

/** Mensaje para el usuario según el error del login, el registro, el inicio con Google o la recuperación. */
export function mensajeErrorAuth(error: unknown, accion: 'login' | 'registro' | 'google' | 'recuperacion'): string {
  if (error instanceof ErrorRed) return 'No hay conexión con el servidor. Inténtalo de nuevo.';
  if (error instanceof ApiError) {
    if (accion === 'login' && error.status === 401) return 'Correo o contraseña incorrectos.';
    if (accion === 'google') {
      // 401: el token no es válido para esta app o Google no verificó el correo.
      if (error.status === 401) return 'No pudimos verificar tu cuenta de Google. Inténtalo de nuevo.';
      // 403 y 409 traen un mensaje fijo y ya pensado para el usuario (p. ej. "inicia sesión con tu contraseña").
      if (error.status === 403 || error.status === 409) return error.message;
      if (error.status === 503) return 'El inicio de sesión con Google no está disponible por ahora.';
    }
    if (accion === 'registro' && error.status === 409) return 'Ese correo ya está registrado.';
    if (error.status === 429) return 'Hiciste demasiados intentos. Espera unos minutos y vuelve a intentarlo.';
    if (accion === 'recuperacion' && esErrorDeCodigo(error)) {
      return 'El código es incorrecto o ya venció. Revísalo o pide uno nuevo.';
    }
    if (error.status === 400) return error.message;
  }
  return 'Algo salió mal. Inténtalo de nuevo.';
}

/** Mensaje para el usuario segun el error al eliminar la cuenta. */
export function mensajeErrorEliminarCuenta(error: unknown): string {
  if (error instanceof ErrorRed) return 'No hay conexion con el servidor. Intentalo de nuevo.';
  if (error instanceof ApiError) {
    if (error.status === 403) return 'Esta cuenta no se puede eliminar desde la app.';
    if (error.status === 429) return 'Hiciste demasiados intentos. Espera unos minutos y vuelve a intentarlo.';
  }
  return 'Algo salio mal. Intentalo de nuevo'
}
