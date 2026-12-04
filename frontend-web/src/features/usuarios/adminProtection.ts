/**
 * Cuenta administradora definida en el .env de la raíz del monorepo
 * (ADMIN_EMAIL / ADMIN_USERNAME). Vite las compila en el bundle (ver
 * define en vite.config.ts) para que la web impida cambiarle el rol sin
 * consultar al backend.
 */
declare const __ADMIN_EMAIL__: string;
declare const __ADMIN_USERNAME__: string;

const adminEmail = String(__ADMIN_EMAIL__ ?? "")
  .trim()
  .toLowerCase();
const adminUsername = String(__ADMIN_USERNAME__ ?? "")
  .trim()
  .toLowerCase();

type CuentaObjetivo = {
  username?: string | null;
  email?: string | null;
};

/**
 * true si el usuario coincide con el correo o el nombre de la cuenta
 * administradora protegida. La comparación ignora mayúsculas y espacios.
 */
export function esCuentaAdministradoraProtegida(cuenta: CuentaObjetivo) {
  const email = cuenta.email?.trim().toLowerCase() ?? "";
  const username = cuenta.username?.trim().toLowerCase() ?? "";

  return (
    (adminEmail !== "" && email === adminEmail) ||
    (adminUsername !== "" && username === adminUsername)
  );
}
