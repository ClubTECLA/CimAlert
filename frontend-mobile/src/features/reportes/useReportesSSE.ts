import { useCallback, useEffect } from "react";
import { useQueryClient } from "@tanstack/react-query";
import { useSessionStore } from "@/lib/session";
import { env } from "@/lib/env";
import { SSEClient } from "@/lib/sse";
import { reportesKeys, detalleKeys } from "./hooks";
import { detalleApiKey } from "./claves";

/**
 * Se conecta al stream SSE de reportes del backend y, al recibir un evento,
 * invalida las consultas de React Query de la lista y del detalle afectado
 * para que el mapa y las pantallas se actualicen sin necesidad de recargar.
 *
 * Solo se conecta cuando hay una sesión de usuario activa (no invitado).
 */
export function useReportesSSE() {
  const queryClient = useQueryClient();
  const token = useSessionStore((s) => s.token);
  const modo = useSessionStore((s) => s.modo);

  const conectar = useCallback(() => {
    if (!token || modo !== "usuario") return;
    const cliente = new SSEClient(
      `${env.apiUrl.replace(/\/+$/, "")}/reportes/stream?token=${encodeURIComponent(token)}`,
      (evt) => {
        queryClient.invalidateQueries({ queryKey: reportesKeys.all });
        if (evt.reporte_id) {
          queryClient.invalidateQueries({ queryKey: detalleApiKey(evt.reporte_id) });
          queryClient.invalidateQueries({ queryKey: detalleKeys.reporte(evt.reporte_id) });
        }
      },
    );
    void cliente.conectar();
    return () => cliente.cerrar();
  }, [token, modo, queryClient]);

  useEffect(() => {
    const limpiar = conectar();
    return () => limpiar?.();
  }, [conectar]);
}
