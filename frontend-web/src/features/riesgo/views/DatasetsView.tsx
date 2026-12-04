import { useCallback, useEffect, useRef, useState } from "react";
import { LuCircleAlert, LuCircleCheck, LuTrash2 } from "react-icons/lu";
import ColSection from "@/components/layout/ColSection";
import useModals from "@/panels/useModals";
import type { ApiDatasetHistorico } from "@/types/api-types";
import DatasetDropzone from "../components/DatasetDropzone";
import { archivoCabe, columnaDeError, formatBytes, resultadoDeError, shaCorto, type ResultadoImportacion } from "../datasets";
import { formatCount } from "../riesgo";
import { importarDataset, listarDatasets } from "../riesgo.services";
import { useRiesgo } from "../useRiesgo";

const sectionTitleStyle = "text-xs font-semibold tracking-[0.72px] text-ink-muted";
const noteStyle = "py-6 text-center text-sm text-ink-muted";
const listStyle = "flex shrink-0 flex-col divide-y divide-line overflow-hidden rounded-2xl border border-line bg-white";

const isAbort = (err: unknown) => err instanceof DOMException && err.name === "AbortError";

function Resultado({ resultado }: { resultado: ResultadoImportacion }) {
    if (resultado.tipo === "ok") {
        return (
            <p role="status" className="flex gap-2 rounded-2xl bg-success-subtle px-4 py-3 text-sm font-semibold text-success">
                <LuCircleCheck className="mt-0.5 size-4 shrink-0" aria-hidden />
                <span className="min-w-0 break-words">
                    {resultado.archivo}: {resultado.reportes === 1 ? "1 reporte importado" : `${formatCount(resultado.reportes)} reportes importados`}.
                </span>
            </p>
        );
    }
    return (
        <div role="alert" className="flex shrink-0 flex-col gap-2 rounded-2xl bg-danger-subtle px-4 py-3 text-sm text-danger">
            <p className="flex gap-2">
                <LuCircleAlert className="mt-0.5 size-4 shrink-0" aria-hidden />
                <span className="min-w-0 break-words"><span className="font-semibold">{resultado.archivo}:</span> {resultado.mensaje}</span>
            </p>
            {resultado.tipo === "filas" && <>
                <table className="w-full overflow-hidden rounded-xl bg-white text-left text-xs text-ink">
                    <thead className="bg-subtle text-ink-muted">
                        <tr><th className="px-2 py-1.5 font-semibold">Fila</th><th className="px-2 py-1.5 font-semibold">Columna</th><th className="px-2 py-1.5 font-semibold">Error</th></tr>
                    </thead>
                    <tbody className="divide-y divide-line-soft">
                        {resultado.errores.map((e, i) =>
                            <tr key={`${e.fila}-${e.columna}-${i}`}>
                                <td className="px-2 py-1.5 font-mono">{e.fila}</td>
                                <td className="px-2 py-1.5">{columnaDeError(e.columna)}</td>
                                <td className="px-2 py-1.5">{e.mensaje}</td>
                            </tr>
                        )}
                    </tbody>
                </table>
                {resultado.total > resultado.errores.length &&
                    <span className="text-xs">Se muestran los primeros {formatCount(resultado.errores.length)} de {formatCount(resultado.total)} errores.</span>}
            </>}
        </div>
    );
}

// Datasets históricos: importar un archivo del formato de importación (cada fila cuenta como un reporte histórico),
// ver los importados y borrarlos. Se abre desde el panel "Riesgo"; al volver, Riesgo recarga el resumen.
// Sin diseño en el Figma: sigue el estilo de los demás paneles.
export default function DatasetsView() {
    const { puedeVer } = useRiesgo();
    const { openModal } = useModals();
    const [datasets, setDatasets] = useState<ApiDatasetHistorico[] | null>(null);
    const [errorLista, setErrorLista] = useState<string | null>(null);
    const [importando, setImportando] = useState(false);
    const [resultado, setResultado] = useState<ResultadoImportacion | null>(null);

    // Solo la carga más reciente escribe la lista: una respuesta vieja que llega tarde no la pisa.
    const ultimaCarga = useRef(0);

    const cargar = useCallback(async (signal?: AbortSignal) => {
        const carga = ++ultimaCarga.current;
        try {
            const data = await listarDatasets(signal);
            if (signal?.aborted || carga !== ultimaCarga.current) return;
            setDatasets(data);
            setErrorLista(null);
        } catch (err) {
            if (isAbort(err) || signal?.aborted || carga !== ultimaCarga.current) return;
            setErrorLista(err instanceof Error ? err.message : "No se pudieron cargar los datasets.");
        }
    }, []);

    useEffect(() => {
        if (!puedeVer) return;
        const controller = new AbortController();
        const id = setTimeout(() => { void cargar(controller.signal) }, 0);
        return () => { clearTimeout(id); controller.abort() };
    }, [puedeVer, cargar]);

    const importar = async (archivo: File) => {
        if (!archivoCabe(archivo.size)) {
            setResultado({ tipo: "error", archivo: archivo.name, mensaje: `El archivo pesa ${formatBytes(archivo.size)}; el máximo es 1 MiB. Pártelo por periodo o por categoría.` });
            return;
        }
        setImportando(true);
        setResultado(null);
        try {
            const dataset = await importarDataset(archivo);
            setResultado({ tipo: "ok", archivo: archivo.name, reportes: dataset.reportes });
            void cargar();
        } catch (err) {
            setResultado(resultadoDeError(archivo.name, err));
        } finally {
            setImportando(false);
        }
    };

    const borrar = (dataset: ApiDatasetHistorico) => {
        openModal("Confirmar eliminación de dataset", {
            dataset,
            onDeleted: (sha256: string) => {
                setDatasets((actuales) => actuales?.filter((d) => d.sha256 !== sha256) ?? null);
                void cargar();
            },
        }, { fullFocus: true });
    };

    return (
        <ColSection
            title="Datasets históricos"
            subtitle="Cada fila del archivo cuenta como un reporte histórico"
            arrangementSubsections="toDown"
            className="min-h-0"
        >
            {/* Mismo ancho fijo que el panel de Riesgo. */}
            <div className="flex min-h-0 w-full flex-1 flex-col gap-4 font-ui sm:w-[max(25rem,calc(25vw-2rem))]">
                {!puedeVer
                    ? <span className={noteStyle}>Tu rol no tiene acceso a los datasets históricos.</span>
                    : <>
                        <DatasetDropzone busy={importando} onSelect={(archivo) => void importar(archivo)} />

                        <div className="-mr-3 flex min-h-0 flex-1 flex-col gap-3 overflow-y-auto p-0.5 pb-4 pr-3.5 sm:-mr-4 sm:pr-4.5">
                            {resultado && <Resultado resultado={resultado} />}

                            <h3 className={`${sectionTitleStyle} pt-1`}>ARCHIVOS IMPORTADOS</h3>
                            {errorLista && <span className={noteStyle}>{errorLista}</span>}
                            {!errorLista && !datasets && <span className={noteStyle}>Cargando datasets…</span>}
                            {datasets?.length === 0 && <span className={noteStyle}>Todavía no se ha importado ningún archivo.</span>}
                            {!!datasets?.length &&
                                <ul className={listStyle}>
                                    {datasets.map((dataset) =>
                                        <li key={dataset.sha256} className="flex items-center gap-3 px-4 py-3">
                                            <div className="flex min-w-0 flex-1 flex-col">
                                                <span className="truncate font-mono text-sm text-ink" title={dataset.sha256}>{shaCorto(dataset.sha256)}</span>
                                                <span className="text-caption text-ink-muted">
                                                    {dataset.reportes === 1 ? "1 reporte" : `${formatCount(dataset.reportes)} reportes`}
                                                </span>
                                            </div>
                                            <button
                                                type="button"
                                                aria-label={`Borrar el dataset ${shaCorto(dataset.sha256)}`}
                                                title="Borrar"
                                                onClick={() => borrar(dataset)}
                                                className="flex size-9 shrink-0 items-center justify-center rounded-full text-ink-muted transition hover:bg-danger-subtle hover:text-danger"
                                            >
                                                <LuTrash2 className="size-4" aria-hidden />
                                            </button>
                                        </li>
                                    )}
                                </ul>
                            }
                            {!!datasets?.length &&
                                <span className="text-caption text-ink-muted">
                                    Cada archivo se identifica por su huella (sha256); el nombre original queda en el historial.
                                </span>
                            }
                        </div>
                    </>
                }
            </div>
        </ColSection>
    );
}
