
import { useCallback, useEffect } from "react";
import { useQueryClient } from "@tanstack/react-query";
import { useSessionStore } from "@/lib/session";
import { env } from "@/lib/env";
import { SSEClient, type ReporteEventoSSE } from "@/lib/sse";
import { reportesKeys, detalleKeys } from "./hooks";
import { detalleApiKey } from "./claves";
import { renovarSesion } from "@/lib/http";
import { cerrarSesionGoogle } from "@/services/googleAuth";

export function useReportesSSE() {
  const queryClient = useQueryClient();
  const token = useSessionStore((s) => s.token);
  const modo = useSessionStore((s) => s.modo);
  const idSesion = useSessionStore((s) => s.idSesion);

  const conectar = useCallback(() => {
    if (env.useMocks || !token || modo !== "usuario") return;

    const apiBase = env.apiUrl.replace(/\/+$/, "");

    const onMessage = (evt: ReporteEventoSSE) => {
      // Actualiza todas las listas de reportes.
      void queryClient.invalidateQueries({
        queryKey: reportesKeys.all,
      });

      // Actualiza el detalle procesado del reporte afectado.
      void queryClient.invalidateQueries({
        queryKey: detalleKeys.reporte(evt.reporte_id),
      });

      // Actualiza el detalle crudo utilizado por la API.
      void queryClient.invalidateQueries({
        queryKey: detalleApiKey(evt.reporte_id),
      });
    };

    const cerrarSesionLocal = () => {
      // Evita cerrar una sesión nueva si esta conexión pertenece
      // a una sesión anterior.
      useSessionStore.getState().expirarSesion(token);

      void cerrarSesionGoogle().catch((error) => {
        console.warn("[SSE] Error cerrando sesión de Google:", error);
      });
    };

    const cliente = new SSEClient(
      `${apiBase}/reportes/stream-ticket`,
      `${apiBase}/reportes/stream`,
      async (renovar) => {
        if (renovar) {
          const nuevoToken = await renovarSesion(token, idSesion);
          if (!nuevoToken) return null;
        }

        return useSessionStore.getState().token;
      },
      onMessage,
      cerrarSesionLocal,
    );

    cliente.iniciar();

    return () => cliente.cerrar();
  }, [token, modo, idSesion, queryClient]);

  useEffect(() => {
    const limpiar = conectar();
    return () => limpiar?.();
  }, [conectar]);
}
