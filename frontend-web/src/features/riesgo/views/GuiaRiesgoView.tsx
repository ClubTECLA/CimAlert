import { useState } from "react";
import { LuTriangleAlert, LuChartPie, LuLayoutDashboard, LuMap, LuDownload, LuDatabase, LuFileSpreadsheet, LuInfo, LuCircleCheck } from "react-icons/lu";
import ColSection from "@/components/layout/ColSection";
import SubSection from "@/components/layout/SubSection";
import { SegmentedTabs, TabItem } from "@/components/ui/SegmentedTabs";
import FlipCard from "@/components/ui/FlipCard";
import { formatCount } from "../riesgo";

const sectionTitle = "text-xs font-semibold tracking-[0.72px] text-ink-muted uppercase";

const columnasDataset = [
    { nombre: "Latitud", obligatoria: true, desc: "Coordenada latitud del reporte.", ejemplo: "32.5149" },
    { nombre: "Longitud", obligatoria: true, desc: "Coordenada longitud del reporte.", ejemplo: "-117.0382" },
    { nombre: "Mes/año del Incidente", obligatoria: true, desc: "Fecha/mes del incidente. Formatos aceptados: AAAA-MM, MM/AAAA o DD/MM/AAAA.", ejemplo: "2025-08" },
    { nombre: "Categoria", obligatoria: true, desc: "Nombre de la categoría (debe coincidir con el catálogo).", ejemplo: "Inundación" },
    { nombre: "Colonia", obligatoria: false, desc: "Colonia o zona del reporte (ayuda a la vista por colonias).", ejemplo: "Centro" },
    { nombre: "Personas afectadas (total)", obligatoria: false, desc: "Número de personas afectadas.", ejemplo: "3" },
    { nombre: "Fallecidos", obligatoria: false, desc: "Número de fallecidos.", ejemplo: "0" },
];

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

                <div className="-mr-3 flex min-h-0 min-w-0 flex-1 flex-col gap-4 overflow-y-auto p-0.5 pb-4 pr-3.5 sm:-mr-4 sm:pr-4.5">
                    {tab === 0 && (
                        <div className="flex flex-col gap-4">
                            <FlipCard
                                title="¿Para qué sirve?"
                                icon={<LuInfo className="size-4" aria-hidden />}
                                summary="Identifica zonas con más riesgo en Tijuana a partir de reportes históricos."
                            >
                                <div className="flex flex-col gap-3">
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
                                </div>
                            </FlipCard>

                            <FlipCard
                                title="Qué verás en el panel"
                                icon={<LuLayoutDashboard className="size-4" aria-hidden />}
                                summary="Métricas, pestañas Zonas/Histórico y barras por categoría."
                            >
                                <div className="flex flex-col gap-4">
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

                                    <div className="flex flex-col gap-2">
                                        <p className={sectionTitle}>Pestañas</p>
                                        <div className="rounded-xl border border-line-soft bg-canvas/40 p-3">
                                            <p className="text-sm font-semibold text-ink">Zonas</p>
                                            <p className="mt-1 text-xs text-ink-muted leading-relaxed">
                                                Zonas con mayor riesgo ordenadas por índice. Cada fila muestra posición, nombre, barra, puntuación (0.00–1.00), nivel
                                                (<span className="text-danger font-medium"> Alto</span>, <span className="text-amber-600 font-medium">Medio</span>, Bajo) y cantidad de reportes.
                                                Haz clic en una zona para centrarla en el mapa.
                                            </p>
                                        </div>
                                        <div className="rounded-xl border border-line-soft bg-canvas/40 p-3">
                                            <p className="text-sm font-semibold text-ink">Histórico</p>
                                            <p className="mt-1 text-xs text-ink-muted leading-relaxed">
                                                Colonias con más incidentes históricos, con el mismo formato para comparar fácilmente.
                                            </p>
                                        </div>
                                    </div>

                                    <div className="flex flex-col gap-2">
                                        <p className={sectionTitle}><LuChartPie className="inline mr-1 size-3.5 align-[-2px]" aria-hidden />Incidentes por categoría</p>
                                        <p className="text-xs text-ink-muted leading-relaxed">
                                            Barras de mayor a menor con nombre, color, total y proporción respecto a la categoría más grande.
                                        </p>
                                    </div>
                                </div>
                            </FlipCard>

                            <FlipCard
                                title="Importante"
                                icon={<LuTriangleAlert className="size-4" aria-hidden />}
                                summary="El riesgo es una estimación, no un incidente confirmado."
                            >
                                <div className="rounded-xl bg-amber-50 border border-amber-200 px-3 py-3">
                                    <p className="text-sm text-ink-muted leading-relaxed">
                                        El riesgo es una <span className="font-medium text-ink">estimación del sistema</span>, no un incidente confirmado.
                                        Las zonas se calculan a partir de reportes históricos cercanos entre sí. Úsalo como apoyo para tomar decisiones,
                                        no como evidencia final.
                                    </p>
                                </div>
                            </FlipCard>
                        </div>
                    )}

                    {tab === 1 && (
                        <div className="flex flex-col gap-4">
                            <FlipCard
                                title="Mapa de calor y zonas"
                                icon={<LuMap className="size-4" aria-hidden />}
                                summary="Visualiza densidad de reportes y zonas de riesgo directamente en el mapa."
                            >
                                <div className="flex flex-col gap-3">
                                    <p className="text-sm text-ink-muted leading-relaxed">Mientras el panel Riesgo está activo, el mapa muestra dos capas:</p>
                                    <ul className="flex flex-col gap-3">
                                        <li className="flex gap-3 text-sm text-ink-muted">
                                            <LuMap className="mt-0.5 size-4 shrink-0 text-brand-text" aria-hidden />
                                            <span><span className="font-medium text-ink">Mapa de calor:</span> colorea el área visible según densidad de reportes históricos (claro → amarillo → naranja → rojo). Se actualiza al mover el mapa.</span>
                                        </li>
                                        <li className="flex gap-3 text-sm text-ink-muted">
                                            <LuCircleCheck className="mt-0.5 size-4 shrink-0 text-brand-text" aria-hidden />
                                            <span><span className="font-medium text-ink">Zonas de riesgo:</span> círculos punteados con el color del nivel (Alto rojo, Medio ámbar, Bajo gris). Cada zona muestra nombre y puntuación; al hacer clic se centra.</span>
                                        </li>
                                    </ul>
                                </div>
                            </FlipCard>

                            <FlipCard
                                title="Modo mapa (teléfono)"
                                icon={<LuMap className="size-4" aria-hidden />}
                                summary="Cierra el panel y sigue viendo el riesgo sobre el mapa completo."
                            >
                                <div className="flex flex-col gap-3">
                                    <p className="text-sm text-ink-muted leading-relaxed">En teléfono el panel cubre el mapa. Para explorar el mapa completo:</p>
                                    <ol className="flex flex-col gap-2 text-sm text-ink-muted list-decimal list-inside">
                                        <li>Pulsa <span className="font-medium text-ink">"Ver en el mapa"</span> en el panel Riesgo.</li>
                                        <li>El panel se cierra y el riesgo sigue visible sobre el mapa.</li>
                                        <li>Usa la píldora flotante para <span className="font-medium text-ink">Ver panel</span> o <span className="font-medium text-ink">Salir</span>.</li>
                                    </ol>
                                    <p className="text-xs text-ink-muted">Abrir cualquier otro panel termina el modo mapa automáticamente.</p>
                                </div>
                            </FlipCard>
                        </div>
                    )}

                    {tab === 2 && (
                        <div className="flex flex-col gap-4">
                            <FlipCard
                                title="Exportar el histórico"
                                icon={<LuDownload className="size-4" aria-hidden />}
                                summary="Descarga todos los reportes históricos en CSV o XLSX."
                            >
                                <div className="flex flex-col gap-2 text-sm text-ink-muted leading-relaxed">
                                    <p>En el encabezado del panel Riesgo usa <span className="font-medium text-ink">Exportar</span> y elige <span className="font-medium text-ink">CSV (Excel, UTF-8)</span> o <span className="font-medium text-ink">XLSX</span>.</p>
                                    <p>Se descargan todos los reportes históricos con el mismo formato de importación, así que puedes volver a subir el archivo después.</p>
                                </div>
                            </FlipCard>

                            <FlipCard
                                title="Importar datasets"
                                icon={<LuDatabase className="size-4" aria-hidden />}
                                summary="Sube un archivo .xlsx o .csv para convertir filas en reportes históricos."
                            >
                                <div className="flex flex-col gap-3">
                                    <p className="text-sm text-ink-muted leading-relaxed">
                                        Desde el panel Riesgo abre <span className="font-medium text-ink">Datasets</span> para subir un archivo.
                                        Cada fila válida se convierte en un reporte histórico que cuenta para el riesgo.
                                    </p>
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
                                </div>
                            </FlipCard>

                            <FlipCard
                                title="Formato de columnas"
                                icon={<LuFileSpreadsheet className="size-4" aria-hidden />}
                                summary="7 columnas (4 obligatorias). Haz clic para ver el detalle y ejemplos."
                            >
                                <div className="flex flex-col gap-3">
                                    <p className="text-sm text-ink-muted leading-relaxed">
                                        La primera fila debe ser el encabezado. Usa estos nombres:
                                    </p>
                                    <div className="flex flex-col gap-3">
                                        {columnasDataset.map((col) => (
                                            <div key={col.nombre} className="rounded-xl border border-line-soft bg-subtle/40 px-3 py-3">
                                                <div className="flex flex-wrap items-center gap-2">
                                                    <span className="font-mono text-xs font-semibold text-ink">{col.nombre}</span>
                                                    <span className={`rounded-full px-2 py-0.5 text-[11px] font-semibold ${col.obligatoria ? "bg-danger-subtle text-danger" : "bg-white text-ink-muted border border-line"}`}>
                                                        {col.obligatoria ? "Obligatoria" : "Opcional"}
                                                    </span>
                                                </div>
                                                <p className="mt-1.5 text-xs text-ink-muted leading-relaxed">{col.desc}</p>
                                                <p className="mt-1 text-xs text-ink-muted">
                                                    <span className="font-medium text-ink">Ejemplo:</span>{" "}
                                                    <span className="font-mono">{col.ejemplo}</span>
                                                </p>
                                            </div>
                                        ))}
                                    </div>
                                </div>
                            </FlipCard>

                            <FlipCard
                                title="Qué pasa al importar"
                                icon={<LuCircleCheck className="size-4" aria-hidden />}
                                summary="Validación, errores por fila, duplicados y borrado de datasets."
                            >
                                <ul className="flex flex-col gap-2 text-sm text-ink-muted">
                                    <li className="flex gap-2"><span className="text-brand-text font-bold">•</span><span>Si todo está bien, cada fila se guarda como reporte histórico y verás el total importado.</span></li>
                                    <li className="flex gap-2"><span className="text-brand-text font-bold">•</span><span>Si alguna fila tiene error, <span className="font-medium text-ink">no se guarda nada</span>. Se mostrará una tabla con la fila, columna y el motivo para corregir el archivo.</span></li>
                                    <li className="flex gap-2"><span className="text-brand-text font-bold">•</span><span>Si el archivo ya se importó antes, se detecta como duplicado (por huella sha256).</span></li>
                                    <li className="flex gap-2"><span className="text-brand-text font-bold">•</span><span>Puedes borrar un dataset importado; al borrarlo, sus reportes dejan de contar en el mapa y en las zonas.</span></li>
                                </ul>
                            </FlipCard>
                        </div>
                    )}
                </div>
            </div>
        </ColSection>
    );
}
