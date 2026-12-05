import react from "@vitejs/plugin-react";
import tailwindcss from "@tailwindcss/vite";
import { defineConfig, loadEnv } from "vite";
import { fileURLToPath } from "node:url";
import path from "node:path";

// https://vite.dev/config/
export default defineConfig(({ mode }) => {
  // Prefijo "" para leer también variables sin VITE_. Aquí solo se usan en este
  // archivo, salvo ADMIN_* que más abajo se compilan a propósito en el bundle.
  const env = loadEnv(mode, process.cwd(), "");
  // ADMIN_EMAIL/ADMIN_USERNAME viven en el .env de la raíz del monorepo, no en
  // frontend-web/. Se leen en build (o desde las variables del contenedor) y se
  // compilan en el bundle para que la web pueda proteger la cuenta admin.
  const rootEnv = loadEnv(mode, path.resolve(process.cwd(), ".."), "");
  const adminEnv = (key: string) =>
    (process.env[key] ?? rootEnv[key] ?? env[key] ?? "").trim();

  return {
    define: {
      // Se usan identificadores propios porque Vite no reemplaza
      // import.meta.env.* que no empiecen con VITE_. adminProtection.ts los
      // declara como constantes globales.
      __ADMIN_EMAIL__: JSON.stringify(adminEnv("ADMIN_EMAIL")),
      __ADMIN_USERNAME__: JSON.stringify(adminEnv("ADMIN_USERNAME")),
    },
    plugins: [react(), tailwindcss()],
    resolve: {
      dedupe: ["react", "react-dom"],
      // "@/..." apunta a src/ (también en vitest, que lee este archivo). Debe coincidir con paths de tsconfig.app.json.
      alias: { "@": fileURLToPath(new URL("./src", import.meta.url)) },
    },
    // El backend no tiene CORS: en desarrollo /api se reenvía a Go quitando el prefijo, igual que nginx en producción.
    server: {
      proxy: {
        "/api": {
          target: env.DEV_API_URL || "http://localhost:8080",
          changeOrigin: true,
          rewrite: (path) => path.replace(/^\/api/, ""),
        },
        // Las fotos de los reportes no las sirve Go sino nginx (puerto 80 de docker compose), leyendo el volumen.
        "/multimedia": env.DEV_MULTIMEDIA_URL || "http://localhost",
      },
    },
  };
});
