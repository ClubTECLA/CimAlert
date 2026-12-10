
import { useEffect, useRef } from "react";
import { apiRequest, apiUrl } from "@/lib/http";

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

export function useReportesSSE(
    onEvento: (evento: ReporteEventoSSE) => void,
    isAuthenticated: boolean,
) {
    const onEventoRef = useRef(onEvento);
    onEventoRef.current = onEvento;

    useEffect(() => {
        if (!isAuthenticated) return;

        let activo = true;
        let es: EventSource | null = null;
        let timeout: ReturnType<typeof setTimeout> | null = null;
        let conectando = false;

        const programarReconexion = () => {
            if (!activo || timeout !== null) return;

            timeout = setTimeout(() => {
                timeout = null;
                void conectar();
            }, 5000);
        };

        const conectar = async () => {
            if (!activo || conectando) return;

            conectando = true;

            try {
                // Cada conexión y reconexión obtiene un ticket nuevo.
                const respuesta = await apiRequest<{ ticket: string }>(
                    "/reportes/stream-ticket",
                    { method: "POST" },
                );

                if (!activo) return;

                if (!respuesta?.ticket) {
                    throw new Error("El servidor no devolvió un ticket SSE.");
                }

                const url =
                    `${apiUrl}/reportes/stream?ticket=${encodeURIComponent(respuesta.ticket)}`;

                const nuevaConexion = new EventSource(url);
                es = nuevaConexion;

                nuevaConexion.onmessage = (event) => {
                    if (!activo || es !== nuevaConexion) return;

                    try {
                        const dato = JSON.parse(event.data) as ReporteEventoSSE;
                        onEventoRef.current(dato);
                    } catch (error) {
                        console.error("Error procesando evento SSE:", error);
                    }
                };

                nuevaConexion.onerror = () => {
                    if (!activo || es !== nuevaConexion) return;

                    nuevaConexion.close();
                    es = null;
                    programarReconexion();
                };
            } catch (error) {
                if (!activo) return;

                console.error("Error conectando al stream SSE:", error);
                programarReconexion();
            } finally {
                conectando = false;
            }
        };

        void conectar();

        return () => {
            activo = false;

            if (timeout !== null) {
                clearTimeout(timeout);
                timeout = null;
            }

            es?.close();
            es = null;
        };
    }, [isAuthenticated]);
}
