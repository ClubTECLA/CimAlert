
import { useCallback, useEffect, useRef } from "react";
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
  // Coalescing: varios eventos cercanos se colapsan en una sola invalidación.
  const invalidarTimer = useRef<ReturnType<typeof setTimeout> | null>(null);

  const conectar = useCallback(() => {
    if (env.useMocks || !token || modo !== "usuario") return;

    // Limpia cualquier invalidación diferida de una conexión anterior.
    if (invalidarTimer.current) clearTimeout(invalidarTimer.current);
    invalidarTimer.current = null;

    const apiBase = env.apiUrl.replace(/\/+$/, "");

    const programarInvalidacion = (reporteId: string) => {
      // Cancela cualquier invalidación pendiente para colapsar eventos cercanos.
      if (invalidarTimer.current) clearTimeout(invalidarTimer.current);

      invalidarTimer.current = setTimeout(() => {
        invalidarTimer.current = null;
        // Cancela consultas en vuelo iniciadas antes del evento para evitar
        // que lecturas obsoletas se solapen con la invalidación.
        queryClient.cancelQueries({ queryKey: reportesKeys.all });
        if (reporteId) {
          queryClient.cancelQueries({ queryKey: detalleKeys.reporte(reporteId) });
          queryClient.cancelQueries({ queryKey: detalleApiKey(reporteId) });
        }
        // Invalidación única al final del ráfaga. React Query refetcha
        // automáticamente las queries activas (incluida una que esté en vuelo).
        void queryClient.invalidateQueries({ queryKey: reportesKeys.all });
        if (reporteId) {
          void queryClient.invalidateQueries({ queryKey: detalleKeys.reporte(reporteId) });
          void queryClient.invalidateQueries({ queryKey: detalleApiKey(reporteId) });
        }
      }, 200);
    };

    const onMessage = (evt: ReporteEventoSSE) => {
      programarInvalidacion(evt.reporte_id);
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
    return () => {
      if (invalidarTimer.current) clearTimeout(invalidarTimer.current);
      limpiar?.();
    };
  }, [conectar]);
}
