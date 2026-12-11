import { useState } from "react";
import { LuTriangleAlert, LuChartPie, LuLayoutDashboard, LuMap, LuDownload, LuDatabase, LuFileSpreadsheet, LuInfo, LuCircleCheck } from "react-icons/lu";
import ColSection from "@/components/layout/ColSection";
import SubSection from "@/components/layout/SubSection";
import { SegmentedTabs, TabItem } from "@/components/ui/SegmentedTabs";
import { formatCount } from "../riesgo";

const sectionTitle = "text-xs font-semibold tracking-[0.72px] text-ink-muted uppercase";

// Guía de uso del panel "Riesgo". Se abre desde "Mi perfil → Ayudas y guías → Guía de riesgo".
export default function GuiaRiesgoView() {
    const [tab, setTab] = useState(0);

    return (
        <ColSection
            arrangementSubsections="toDown"
            title="Guía de Riesgo"
            subtitle="Cómo usar correctamente el panel de Riesgo"
            footerElement="CimAlert · consola v1.0 · sep 2026"
            className="min-h-0"
        >
            <div className="flex min-h-0 min-w-0 w-full flex-1 flex-col gap-4 font-ui sm:w-[max(28rem,calc(30vw-2rem))]">
                <SegmentedTabs format="row" activeTab={tab} onChange={setTab}>
                    <TabItem tabTitle="Resumen" />
                    <TabItem tabTitle="Mapa" />
                    <TabItem tabTitle="Datasets" />
                </SegmentedTabs>

                <div className="-mr-3 flex min-h-0 min-w-0 flex-1 flex-col gap-5 overflow-y-auto p-0.5 pb-4 pr-3.5 sm:-mr-4 sm:pr-4.5">

                {tab === 0 && (
                    <div className="flex flex-col gap-5">
                        <SubSection format="col" className="gap-4 rounded-2xl border border-line bg-white p-4">
                            <div className="flex items-center gap-2">
                                <span className="flex size-7 items-center justify-center rounded-full bg-brand-subtle text-brand-text">
                                    <LuInfo className="size-4" aria-hidden />
                                </span>
                                <h3 className="text-sm font-bold text-ink">¿Para qué sirve?</h3>
                            </div>
                            <p className="text-sm text-ink-muted leading-relaxed">
                                El panel <span className="font-medium text-ink">Riesgo</span> te ayuda a identificar qué zonas de
                                Tijuana concentran más incidentes, usando <span className="font-medium text-ink">reportes históricos</span>.
                                Con esto puedes priorizar atención y detectar tendencias por categoría.
                            </p>
                            <div className="grid grid-cols-1 gap-3 sm:grid-cols-2">
                                <div className="rounded-xl bg-subtle px-3 py-3">
                                    <p className="text-xs font-semibold text-ink">Quién puede usarlo</p>
                                    <p className="text-xs text-ink-muted mt-1 leading-relaxed">Solo roles oficiales. El rol ciudadano no tiene acceso.</p>
                                </div>
                                <div className="rounded-xl bg-subtle px-3 py-3">
                                    <p className="text-xs font-semibold text-ink">De dónde salen los datos</p>
                                    <p className="text-xs text-ink-muted mt-1 leading-relaxed">De reportes marcados como históricos por el equipo, o de archivos importados.</p>
                                </div>
                            </div>
                        </SubSection>

                        <SubSection format="col" className="gap-4 rounded-2xl border border-line bg-white p-4">
                            <div className="flex items-center gap-2">
                                <span className="flex size-7 items-center justify-center rounded-full bg-canvas text-ink font-bold text-xs">1</span>
                                <h3 className="text-sm font-bold text-ink">Qué verás al abrir el panel</h3>
                            </div>

                            <div className="flex gap-3">
                                <div className="flex flex-1 flex-col items-center gap-1 rounded-[16px] bg-subtle px-3 py-3">
                                    <span className="text-xl font-bold text-danger">12</span>
                                    <span className="text-[11px] font-medium text-ink-muted text-center">Zonas alto riesgo</span>
                                </div>
                                <div className="flex flex-1 flex-col items-center gap-1 rounded-[16px] bg-subtle px-3 py-3">
                                    <span className="text-xl font-bold text-ink">{formatCount(1842)}</span>
                                    <span className="text-[11px] font-medium text-ink-muted text-center">Reportes históricos</span>
                                </div>
                            </div>
                            <p className="text-xs text-ink-muted leading-relaxed">
                                Ejemplo de las métricas superiores. Se actualizan cuando se agregan nuevos reportes históricos.
                            </p>

                            <div className="flex items-center gap-2 pt-1">
                                <LuLayoutDashboard className="size-4 text-ink-muted" aria-hidden />
                                <h4 className={sectionTitle}>Pestañas</h4>
                            </div>
                            <div className="grid grid-cols-1 gap-3 sm:grid-cols-2">
                                <div className="rounded-xl border border-line-soft bg-canvas/40 p-3">
                                    <p className="text-sm font-semibold text-ink">Zonas</p>
                                    <p className="mt-2 text-xs text-ink-muted leading-relaxed">
                                        Lista de zonas con mayor riesgo, ordenadas por índice. Cada fila muestra posición, nombre,
                                        barra del índice, puntuación (0.00–1.00), nivel (<span className="text-danger font-medium">Alto</span>,{" "}
                                        <span className="text-amber-600 font-medium">Medio</span>, <span className="font-medium">Bajo</span>)
                                        y cantidad de reportes.
                                    </p>
                                    <p className="mt-2 text-xs text-brand-text font-medium">Tip: haz clic en una zona para centrarla en el mapa.</p>
                                </div>
                                <div className="rounded-xl border border-line-soft bg-canvas/40 p-3">
                                    <p className="text-sm font-semibold text-ink">Histórico</p>
                                    <p className="mt-2 text-xs text-ink-muted leading-relaxed">
                                        Lista de colonias con más incidentes históricos. Usa el mismo formato para comparar fácilmente
                                        dónde se concentran los reportes.
                                    </p>
                                </div>
                            </div>

                            <div className="flex items-center gap-2 pt-1">
                                <LuChartPie className="size-4 text-ink-muted" aria-hidden />
                                <h4 className={sectionTitle}>Incidentes por categoría</h4>
                            </div>
                            <p className="text-sm text-ink-muted leading-relaxed">
                                Verás barras por categoría (de mayor a menor) con nombre, color, total y proporción respecto a la categoría más grande.
                            </p>
                        </SubSection>

                        <div className="flex gap-3 rounded-2xl border border-amber-200 bg-amber-50 px-4 py-4">
                            <LuTriangleAlert className="mt-0.5 size-5 shrink-0 text-amber-600" aria-hidden />
                            <div className="flex flex-col gap-1">
                                <p className="text-sm font-semibold text-ink">Importante</p>
                                <p className="text-sm text-ink-muted leading-relaxed">
                                    El riesgo es una <span className="font-medium text-ink">estimación del sistema</span>, no un incidente confirmado.
                                    Las zonas se calculan a partir de reportes históricos cercanos entre sí.
                                </p>
                            </div>
                        </div>
                    </div>
                )}

                {tab === 1 && (
                    <div className="flex flex-col gap-5">
                        <SubSection format="col" className="gap-4 rounded-2xl border border-line bg-white p-4">
                            <div className="flex items-center gap-2">
                                <span className="flex size-7 items-center justify-center rounded-full bg-canvas text-ink font-bold text-xs">2</span>
                                <h3 className="text-sm font-bold text-ink">Mapa de calor y zonas</h3>
                            </div>
                            <p className="text-sm text-ink-muted leading-relaxed">
                                Mientras el panel Riesgo está activo, el mapa muestra dos capas:
                            </p>
                            <ul className="flex flex-col gap-3">
                                <li className="flex gap-3 text-sm text-ink-muted">
                                    <LuMap className="mt-0.5 size-4 shrink-0 text-brand-text" aria-hidden />
                                    <span><span className="font-medium text-ink">Mapa de calor:</span> colorea el área visible según la densidad de reportes históricos (claro → amarillo → naranja → rojo). Se actualiza al mover el mapa.</span>
                                </li>
                                <li className="flex gap-3 text-sm text-ink-muted">
                                    <LuCircleCheck className="mt-0.5 size-4 shrink-0 text-brand-text" aria-hidden />
                                    <span><span className="font-medium text-ink">Zonas de riesgo:</span> círculos punteados con el color del nivel (Alto rojo, Medio ámbar, Bajo gris). Cada zona muestra su nombre y puntuación; al hacer clic se centra en el mapa.</span>
                                </li>
                            </ul>
                        </SubSection>

                        <SubSection format="col" className="gap-4 rounded-2xl border border-line bg-white p-4">
                            <div className="flex items-center gap-2">
                                <LuMap className="size-4 text-brand-text" aria-hidden />
                                <h3 className="text-sm font-bold text-ink">Modo mapa (teléfono)</h3>
                            </div>
                            <p className="text-sm text-ink-muted leading-relaxed">
                                En teléfono el panel cubre el mapa. Para explorar el mapa completo:
                            </p>
                            <ol className="flex flex-col gap-2 text-sm text-ink-muted list-decimal list-inside">
                                <li>Pulsa <span className="font-medium text-ink">"Ver en el mapa"</span> en el panel Riesgo.</li>
                                <li>El panel se cierra y el riesgo sigue visible sobre el mapa.</li>
                                <li>Usa la píldora flotante para <span className="font-medium text-ink">Ver panel</span> o <span className="font-medium text-ink">Salir</span> del modo mapa.</li>
                            </ol>
                            <p className="text-xs text-ink-muted">Abrir cualquier otro panel termina el modo mapa automáticamente.</p>
                        </SubSection>
                    </div>
                )}

                {tab === 2 && (
                    <div className="flex flex-col gap-5">
                        <SubSection format="col" className="gap-4 rounded-2xl border border-line bg-white p-4">
                            <div className="flex items-center gap-2">
                                <span className="flex size-7 items-center justify-center rounded-full bg-canvas text-ink font-bold text-xs">3</span>
                                <h3 className="text-sm font-bold text-ink">Exportar el histórico</h3>
                            </div>
                            <div className="flex gap-3 text-sm text-ink-muted">
                                <LuDownload className="mt-0.5 size-4 shrink-0 text-brand-text" aria-hidden />
                                <p className="leading-relaxed">
                                    En el encabezado del panel Riesgo usa <span className="font-medium text-ink">Exportar</span> y elige
                                    <span className="font-medium text-ink"> CSV (Excel, UTF-8)</span> o <span className="font-medium text-ink">XLSX</span>.
                                    Se descargan todos los reportes históricos con el mismo formato de importación.
                                </p>
                            </div>
                        </SubSection>

                        <SubSection format="col" className="min-w-0 gap-4 rounded-2xl border border-line bg-white p-4">
                            <div className="flex items-center gap-2">
                                <span className="flex size-7 items-center justify-center rounded-full bg-canvas text-ink font-bold text-xs">4</span>
                                <h3 className="text-sm font-bold text-ink">Importar datasets</h3>
                            </div>
                            <div className="flex gap-3 text-sm text-ink-muted">
                                <LuDatabase className="mt-0.5 size-4 shrink-0 text-brand-text" aria-hidden />
                                <p className="leading-relaxed">
                                    Desde el panel Riesgo abre <span className="font-medium text-ink">Datasets</span> para subir un archivo.
                                    Cada fila válida se convierte en un reporte histórico que cuenta para el riesgo.
                                </p>
                            </div>

                            <div className="grid grid-cols-1 gap-3 sm:grid-cols-2">
                                <div className="rounded-xl bg-subtle px-3 py-3">
                                    <p className="text-xs font-semibold text-ink">Formatos aceptados</p>
                                    <p className="text-xs text-ink-muted mt-1">.xlsx o .csv</p>
                                </div>
                                <div className="rounded-xl bg-subtle px-3 py-3">
                                    <p className="text-xs font-semibold text-ink">Límites</p>
                                    <p className="text-xs text-ink-muted mt-1">Máximo 1 MiB y 50 000 filas por archivo.</p>
                                </div>
                            </div>

                            <div className="flex items-center gap-2 pt-1">
                                <LuFileSpreadsheet className="size-4 text-ink-muted" aria-hidden />
                                <h4 className={sectionTitle}>Columnas del archivo</h4>
                            </div>
                            <p className="text-sm text-ink-muted leading-relaxed">
                                La primera fila debe ser el encabezado. Usa estos nombres (las obligatorias deben estar presentes):
                            </p>

                            <div className="w-full max-w-full overflow-x-auto rounded-xl border border-line">
                                <table className="w-full min-w-[640px] text-left text-xs">
                                    <thead className="bg-subtle text-ink-muted">
                                        <tr>
                                            <th className="px-3 py-2 font-semibold whitespace-nowrap">Columna</th>
                                            <th className="px-3 py-2 font-semibold whitespace-nowrap">Obligatoria</th>
                                            <th className="px-3 py-2 font-semibold">Qué poner</th>
                                            <th className="px-3 py-2 font-semibold whitespace-nowrap">Ejemplo</th>
                                        </tr>
                                    </thead>
                                    <tbody className="divide-y divide-line-soft text-ink">
                                        <tr>
                                            <td className="px-3 py-2 font-mono whitespace-nowrap">Latitud</td>
                                            <td className="px-3 py-2 whitespace-nowrap"><span className="rounded-full bg-danger-subtle px-2 py-0.5 text-[11px] font-semibold text-danger">Sí</span></td>
                                            <td className="px-3 py-2 text-ink-muted break-words">Coordenada latitud del reporte.</td>
                                            <td className="px-3 py-2 font-mono text-ink-muted whitespace-nowrap">32.5149</td>
                                        </tr>
                                        <tr>
                                            <td className="px-3 py-2 font-mono whitespace-nowrap">Longitud</td>
                                            <td className="px-3 py-2 whitespace-nowrap"><span className="rounded-full bg-danger-subtle px-2 py-0.5 text-[11px] font-semibold text-danger">Sí</span></td>
                                            <td className="px-3 py-2 text-ink-muted break-words">Coordenada longitud del reporte.</td>
                                            <td className="px-3 py-2 font-mono text-ink-muted whitespace-nowrap">-117.0382</td>
                                        </tr>
                                        <tr>
                                            <td className="px-3 py-2 font-mono whitespace-nowrap">Mes/año del Incidente</td>
                                            <td className="px-3 py-2 whitespace-nowrap"><span className="rounded-full bg-danger-subtle px-2 py-0.5 text-[11px] font-semibold text-danger">Sí</span></td>
                                            <td className="px-3 py-2 text-ink-muted break-words">Fecha/mes del incidente. Formatos: <span className="font-mono">AAAA-MM</span>, <span className="font-mono">MM/AAAA</span> o <span className="font-mono">DD/MM/AAAA</span>.</td>
                                            <td className="px-3 py-2 font-mono text-ink-muted whitespace-nowrap">2025-08</td>
                                        </tr>
                                        <tr>
                                            <td className="px-3 py-2 font-mono whitespace-nowrap">Categoria</td>
                                            <td className="px-3 py-2 whitespace-nowrap"><span className="rounded-full bg-danger-subtle px-2 py-0.5 text-[11px] font-semibold text-danger">Sí</span></td>
                                            <td className="px-3 py-2 text-ink-muted break-words">Nombre de la categoría (debe coincidir con el catálogo).</td>
                                            <td className="px-3 py-2 text-ink-muted whitespace-nowrap">Inundación</td>
                                        </tr>
                                        <tr>
                                            <td className="px-3 py-2 font-mono whitespace-nowrap">Colonia</td>
                                            <td className="px-3 py-2 whitespace-nowrap"><span className="rounded-full bg-subtle px-2 py-0.5 text-[11px] font-semibold text-ink-muted">No</span></td>
                                            <td className="px-3 py-2 text-ink-muted break-words">Colonia o zona del reporte.</td>
                                            <td className="px-3 py-2 text-ink-muted whitespace-nowrap">Centro</td>
                                        </tr>
                                        <tr>
                                            <td className="px-3 py-2 font-mono whitespace-nowrap">Personas afectadas (total)</td>
                                            <td className="px-3 py-2 whitespace-nowrap"><span className="rounded-full bg-subtle px-2 py-0.5 text-[11px] font-semibold text-ink-muted">No</span></td>
                                            <td className="px-3 py-2 text-ink-muted break-words">Número de personas afectadas.</td>
                                            <td className="px-3 py-2 font-mono text-ink-muted whitespace-nowrap">3</td>
                                        </tr>
                                        <tr>
                                            <td className="px-3 py-2 font-mono whitespace-nowrap">Fallecidos</td>
                                            <td className="px-3 py-2 whitespace-nowrap"><span className="rounded-full bg-subtle px-2 py-0.5 text-[11px] font-semibold text-ink-muted">No</span></td>
                                            <td className="px-3 py-2 text-ink-muted break-words">Número de fallecidos.</td>
                                            <td className="px-3 py-2 font-mono text-ink-muted whitespace-nowrap">0</td>
                                        </tr>
                                    </tbody>
                                </table>
                            </div>

                            <div className="rounded-xl bg-subtle px-3 py-3">
                                <p className="text-xs font-semibold text-ink mb-2">Qué pasa al importar</p>
                                <ul className="flex flex-col gap-2 text-xs text-ink-muted">
                                    <li className="flex gap-2"><span className="text-brand-text font-bold">•</span><span>Si todo está bien, cada fila se guarda como reporte histórico y verás el total importado.</span></li>
                                    <li className="flex gap-2"><span className="text-brand-text font-bold">•</span><span>Si alguna fila tiene error, <span className="font-medium text-ink">no se guarda nada</span>. Se mostrará una tabla con la fila, columna y el motivo para corregir el archivo.</span></li>
                                    <li className="flex gap-2"><span className="text-brand-text font-bold">•</span><span>Si el archivo ya se importó antes, se detecta como duplicado (por huella sha256).</span></li>
                                    <li className="flex gap-2"><span className="text-brand-text font-bold">•</span><span>Puedes borrar un dataset importado; al borrarlo, sus reportes dejan de contar en el mapa y en las zonas.</span></li>
                                </ul>
                            </div>
                        </SubSection>
                    </div>
                )}
                </div>
            </div>
        </ColSection>
    );
}
