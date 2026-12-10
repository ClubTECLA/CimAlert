import { useCallback, useEffect, useRef } from "react";
import { apiUrl, sessionToken } from "@/lib/http";

export type ReporteEventoSSE = {
  tipo:
    | "reporte_creado"
    | "reporte_eliminado"
    | "reporte_actualizado"
    | "reporte_estado_cambiado";
  reporte_id: string;
  user_id?: string;
  fecha: number;
  dato?: unknown;
};

/**
 * Se conecta al stream SSE de reportes (`GET /api/v1/reportes/stream?token=<jwt>`)
 * y avisa por callback cada vez que el backend publica un evento (creado, eliminado,
 * actualizado o cambio de estado). Se reconecta sola si se cae la conexión.
 */
export function useReportesSSE(onEvento: (evt: ReporteEventoSSE) => void) {
  const esRef = useRef<EventSource | null>(null);
  const onEventoRef = useRef(onEvento);
  onEventoRef.current = onEvento;

  const conectar = useCallback(() => {
    const token = sessionToken.get();
    if (!token) return;
    const url = `${apiUrl}/reportes/stream?token=${encodeURIComponent(token)}`;
    const es = new EventSource(url);
    esRef.current = es;

    es.onmessage = (ev) => {
      try {
        const evt = JSON.parse(ev.data) as ReporteEventoSSE;
        onEventoRef.current(evt);
      } catch {
        // Mensaje no parseable: se ignora.
      }
    };

    es.onerror = () => {
      es.close();
      esRef.current = null;
      // Reintentar en 5 segundos si la sesión sigue activa.
      setTimeout(() => {
        if (sessionToken.get()) conectar();
      }, 5000);
    };
  }, []);

  useEffect(() => {
    conectar();
    return () => {
      if (esRef.current) {
        esRef.current.close();
        esRef.current = null;
      }
    };
  }, [conectar]);
}
