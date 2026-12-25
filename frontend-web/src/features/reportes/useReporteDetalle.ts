import { useCallback, useEffect, useState } from "react";
import { crearColaSerial } from "./colaSerial";
import { asignarDependenciaReporte, borrarMultimedia, cambiarEstadoReporte, cambiarHistoricoReporte, crearComentario, obtenerReporte, subirMultimedia } from "./reportes.services";
import { useReportes } from "./useReportes";
import type { ApiEstadoReporte, ApiReporte } from "@/types/api-types";

/**
 * Detalle completo de un reporte para su panel: lo carga, publica comentarios y cambia su estado.
 * Las respuestas que llegan después de cerrar el panel se descartan.
 */
export function useReporteDetalle(reporteId: string) {
    const { refresh } = useReportes();
    const [reporte, setReporte] = useState<ApiReporte | null>(null);
    const [error, setError] = useState<string | null>(null);
    // El cambio de estado y el de histórico reemplazan el reporte entero con la respuesta: van en la misma cola, junto
    // con los comentarios, para que una respuesta lenta no pise a otra más nueva (p. ej. devolver es_historico: false
    // tras pasarlo a histórico, o una lista de comentarios sin el que se acaba de publicar).
    const [enCola] = useState(crearColaSerial);

    useEffect(() => {
        let cancelled = false;

        obtenerReporte(reporteId)
            .then((data) => { if (!cancelled) setReporte(data) })
            .catch((err: unknown) => {
                if (!cancelled) setError(err instanceof Error ? err.message : "No se pudo cargar el incidente.");
            });

        return () => { cancelled = true };
    }, [reporteId]);

    /** Publica un comentario y lo añade al detalle; si falla, lanza el error para que la vista lo muestre. */
    const comentar = useCallback((texto: string) => enCola(async () => {
        const created = await crearComentario(reporteId, texto);
        setReporte((prev) => prev && { ...prev, comentarios: [...prev.comentarios, created] });
    }), [enCola, reporteId]);

    /** Cambia el estado (solo roles oficiales); si falla, lanza el error para que la vista lo muestre. */
    const cambiarEstado = useCallback((estado: ApiEstadoReporte) => enCola(async () => {
        try {
            setReporte(await cambiarEstadoReporte(reporteId, estado));
        } catch (err) {
            if ((err as { status?: number } | null)?.status !== 409) throw err;
            // 409: el estado ya no permite ese cambio, normalmente porque otra persona lo cambió mientras tanto.
            // Se recarga para que el menú ofrezca solo los cambios válidos desde el estado real.
            setReporte(await obtenerReporte(reporteId));
            void refresh();
            throw new Error("El estado de este incidente cambió mientras tanto. Ya se muestra el estado actual.", { cause: err });
        }
        // La lista y el pin del mapa también muestran el estado.
        void refresh();
    }), [enCola, reporteId, refresh]);

    /**
     * Asigna el reporte a una dependencia, o le quita la que tiene con null (solo roles oficiales). `esperada` es la que
     * mostraba la vista; si falla, lanza el error para que la vista lo muestre.
     */
    const asignarDependencia = useCallback((dependenciaId: string | null, esperada: string | null) => enCola(async () => {
        try {
            setReporte(await asignarDependenciaReporte(reporteId, dependenciaId, esperada));
        } catch (err) {
            if ((err as { status?: number } | null)?.status !== 409) throw err;
            // 409: otra persona cambió la dependencia. Se recarga para mostrar la que tiene ahora.
            setReporte(await obtenerReporte(reporteId));
            void refresh();
            throw new Error("La dependencia de este incidente cambió mientras tanto. Ya se muestra la actual.", { cause: err });
        }
        void refresh();
    }), [enCola, reporteId, refresh]);

    /**
     * Pasa el reporte a histórico (sale de Incidentes y cuenta para el riesgo) o lo devuelve a activo. Solo roles
     * oficiales; si falla, lanza el error para que la vista lo muestre.
     */
    const cambiarHistorico = useCallback((esHistorico: boolean) => enCola(async () => {
        setReporte(await cambiarHistoricoReporte(reporteId, esHistorico));
        // La lista y el mapa de Incidentes solo muestran los activos.
        void refresh();
    }), [enCola, reporteId, refresh]);

    /** Sube una foto (ya preparada) al reporte y la añade al detalle; si falla, lanza el error para que la vista lo muestre. */
    const agregarFoto = useCallback((file: Blob) => enCola(async () => {
        const creada = await subirMultimedia(reporteId, file);
        setReporte((prev) => prev && { ...prev, multimedia: [...prev.multimedia, creada] });
    }), [enCola, reporteId]);

    /**
     * Borra una foto o video del reporte (DELETE /reportes/{id}/multimedia/{multimediaId}) y la quita del detalle.
     * Solo roles oficiales; si falla, lanza el error para que la vista lo muestre. Un 404 significa que el archivo
     * ya estaba borrado, así que se trata como borrado completado (filtra y refresca).
     */
    const retirarFoto = useCallback(async (multimediaId: number) => enCola(async () => {
        try {
            await borrarMultimedia(reporteId, multimediaId);
        } catch (err) {
            // 404: el archivo ya había sido borrado (p. ej. por otra persona o intento previo).
            // Se trata como borrado completado y se reconcilia el estado local igual.
            if ((err as { status?: number } | null)?.status !== 404) throw err;
        }
        setReporte((prev) => prev && { ...prev, multimedia: prev.multimedia.filter((m) => m.id !== multimediaId) });
        void refresh();
    }), [enCola, reporteId, refresh]);

    return { reporte, error, comentar, cambiarEstado, asignarDependencia, cambiarHistorico, agregarFoto, retirarFoto };
}
