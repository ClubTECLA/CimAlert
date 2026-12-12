import { useState } from "react";
import { LuTriangleAlert, LuListFilter, LuMessageSquare, LuPlus, LuCircleCheck, LuTriangleAlert as LuWarn } from "react-icons/lu";
import ColSection from "@/components/layout/ColSection";
import { SegmentedTabs, TabItem } from "@/components/ui/SegmentedTabs";
import FlipCard from "@/components/ui/FlipCard";

export default function GuiaIncidentesView() {
    const [tab, setTab] = useState(0);

    return (
        <ColSection
            arrangementSubsections="toDown"
            title="Guía de Incidentes"
            subtitle="Cómo consultar, crear y dar seguimiento a incidentes"
            footerElement="CimAlert · consola v1.0 · sep 2026"
            className="min-h-0"
        >
            <div className="flex min-h-0 min-w-0 w-full flex-1 flex-col gap-4 font-ui sm:w-[max(28rem,calc(30vw-2rem))]">
                <SegmentedTabs format="row" activeTab={tab} onChange={setTab}>
                    <TabItem tabTitle="Lista" />
                    <TabItem tabTitle="Detalle" />
                    <TabItem tabTitle="Crear" />
                </SegmentedTabs>

                <div className="-mr-3 flex min-h-0 min-w-0 flex-1 flex-col gap-4 overflow-y-auto p-0.5 pb-4 pr-3.5 sm:-mr-4 sm:pr-4.5">
                    {tab === 0 && (
                        <div className="flex flex-col gap-4">
                            <FlipCard title="¿Qué es Incidentes?" icon={<LuTriangleAlert className="size-4" aria-hidden />} summary="Consulta y da seguimiento a reportes de incidentes en la ciudad.">
                                <div className="flex flex-col gap-3 text-sm text-ink-muted leading-relaxed">
                                    <p>La sección <span className="font-medium text-ink">Incidentes</span> muestra reportes ciudadanos/oficiales con su categoría, estado, ubicación y evidencia.</p>
                                    <p>Los incidentes también se ven en el mapa. La lista y el mapa comparten los mismos filtros.</p>
                                </div>
                            </FlipCard>

                            <FlipCard title="Lista y filtros" icon={<LuListFilter className="size-4" aria-hidden />} summary="Pestañas, estados, oficiales y carga por lotes.">
                                <div className="flex flex-col gap-2 text-sm text-ink-muted leading-relaxed">
                                    <ul className="flex flex-col gap-2">
                                        <li className="flex gap-2"><span className="font-bold text-brand-text">•</span><span><span className="font-medium text-ink">Activos / Todos:</span> cambia el conjunto base de incidentes.</span></li>
                                        <li className="flex gap-2"><span className="font-bold text-brand-text">•</span><span><span className="font-medium text-ink">Chips de estado:</span> enciende/apaga estados visibles.</span></li>
                                        <li className="flex gap-2"><span className="font-bold text-brand-text">•</span><span><span className="font-medium text-ink">Solo oficiales:</span> muestra únicamente reportes publicados por autoridad.</span></li>
                                        <li className="flex gap-2"><span className="font-bold text-brand-text">•</span><span><span className="font-medium text-ink">Cargar más:</span> la lista se pagina en bloques (5 por carga).</span></li>
                                        <li className="flex gap-2"><span className="font-bold text-brand-text">•</span><span>Al tocar un incidente se abre su detalle.</span></li>
                                    </ul>
                                </div>
                            </FlipCard>

                            <FlipCard title="En el mapa" icon={<LuCircleCheck className="size-4" aria-hidden />} summary="Pins, selección y actualización en tiempo real.">
                                <div className="flex flex-col gap-2 text-sm text-ink-muted leading-relaxed">
                                    <p>Cada incidente aparece como pin en el mapa. Al hacer clic en un pin se abre el detalle.</p>
                                    <p>Los reportes se actualizan por SSE y también por refresco periódico; al volver a la pestaña se actualizan.</p>
                                    <p className="text-xs">El incidente recién creado puede resaltarse/centrarse temporalmente en el mapa.</p>
                                </div>
                            </FlipCard>
                        </div>
                    )}

                    {tab === 1 && (
                        <div className="flex flex-col gap-4">
                            <FlipCard title="Detalle del incidente" icon={<LuTriangleAlert className="size-4" aria-hidden />} summary="Resumen, comentarios e historial en un solo panel.">
                                <div className="flex flex-col gap-2 text-sm text-ink-muted leading-relaxed">
                                    <p>El detalle muestra categoría, estado, folio, ubicación, fecha, evidencia (foto/video) y etiquetas.</p>
                                    <ul className="flex flex-col gap-2">
                                        <li className="flex gap-2"><span className="font-bold text-brand-text">•</span><span><span className="font-medium text-ink">Resumen:</span> confirmaciones, datos del reporte y etiquetas.</span></li>
                                        <li className="flex gap-2"><span className="font-bold text-brand-text">•</span><span><span className="font-medium text-ink">Comentarios:</span> conversación del reporte (oficiales se destacan/fijan arriba).</span></li>
                                        <li className="flex gap-2"><span className="font-bold text-brand-text">•</span><span><span className="font-medium text-ink">Historial:</span> eventos básicos del reporte (el historial completo dependerá del backend).</span></li>
                                    </ul>
                                </div>
                            </FlipCard>

                            <FlipCard title="Acciones disponibles" icon={<LuMessageSquare className="size-4" aria-hidden />} summary="Cambiar estado, comentar, foto e histórico (según permisos).">
                                <div className="flex flex-col gap-2 text-sm text-ink-muted leading-relaxed">
                                    <ul className="flex flex-col gap-2">
                                        <li className="flex gap-2"><span className="font-bold text-brand-text">•</span><span><span className="font-medium text-ink">Cambiar estado:</span> roles oficiales pueden mover el incidente por el flujo permitido. Estados finales piden confirmación.</span></li>
                                        <li className="flex gap-2"><span className="font-bold text-brand-text">•</span><span><span className="font-medium text-ink">Añadir foto:</span> permite subir evidencia (una foto por usuario por reporte).</span></li>
                                        <li className="flex gap-2"><span className="font-bold text-brand-text">•</span><span><span className="font-medium text-ink">Comentar:</span> agrega contexto o seguimiento.</span></li>
                                        <li className="flex gap-2"><span className="font-bold text-brand-text">•</span><span><span className="font-medium text-ink">Pasar a histórico / Volver a activos:</span> solo roles oficiales. Afecta su presencia en vistas/riesgo según el caso.</span></li>
                                    </ul>
                                    <p className="text-xs">Algunas acciones (editar, compartir, exportar PDF) pueden aparecer como “Próximamente”.</p>
                                </div>
                            </FlipCard>

                            <FlipCard title="Permisos" icon={<LuWarn className="size-4" aria-hidden />} summary="No todos los roles pueden hacer lo mismo.">
                                <div className="rounded-xl border border-amber-200 bg-amber-50 px-3 py-3 text-sm text-ink-muted leading-relaxed">
                                    <p><span className="font-medium text-ink">Roles oficiales</span> pueden cambiar estado y marcar histórico.</p>
                                    <p className="mt-2">La creación/publicación desde web está limitada por rol (por ejemplo, analista no publica). Si una acción no está permitida, la UI la deshabilita o el backend la rechaza.</p>
                                </div>
                            </FlipCard>
                        </div>
                    )}

                    {tab === 2 && (
                        <div className="flex flex-col gap-4">
                            <FlipCard title="Crear un incidente" icon={<LuPlus className="size-4" aria-hidden />} summary="Categoría, ubicación, evidencia y detalles opcionales.">
                                <div className="flex flex-col gap-2 text-sm text-ink-muted leading-relaxed">
                                    <ol className="flex list-inside list-decimal flex-col gap-2">
                                        <li>Elige la <span className="font-medium text-ink">categoría</span>.</li>
                                        <li>Define la <span className="font-medium text-ink">ubicación</span> buscando dirección o colocando/arrastrando el marcador en el mapa.</li>
                                        <li>Opcional: agrega <span className="font-medium text-ink">foto/video</span>, etiquetas y descripción.</li>
                                        <li>Pulsa <span className="font-medium text-ink">Publicar incidente</span>.</li>
                                    </ol>
                                </div>
                            </FlipCard>

                            <FlipCard title="Al publicar" icon={<LuCircleCheck className="size-4" aria-hidden />} summary="El reporte se crea y algunos pasos se completan después.">
                                <div className="flex flex-col gap-2 text-sm text-ink-muted leading-relaxed">
                                    <p>Al publicar, el reporte se crea y el sistema intenta completar pasos adicionales (comentario/descripción, verificación, etiquetas y multimedia).</p>
                                    <p>Si falla la foto/video después de crear el reporte, puedes <span className="font-medium text-ink">reintentar</span> la subida o continuar sin foto/video (sin duplicar el reporte).</p>
                                </div>
                            </FlipCard>

                            <FlipCard title="Límites útiles" icon={<LuWarn className="size-4" aria-hidden />} summary="Límites de etiquetas, descripción y permisos.">
                                <div className="rounded-xl bg-subtle px-3 py-3 text-sm text-ink-muted leading-relaxed">
                                    <ul className="flex flex-col gap-2">
                                        <li className="flex gap-2"><span className="font-bold text-brand-text">•</span><span>Descripción: hasta 500 caracteres.</span></li>
                                        <li className="flex gap-2"><span className="font-bold text-brand-text">•</span><span>Etiquetas: hasta 20.</span></li>
                                        <li className="flex gap-2"><span className="font-bold text-brand-text">•</span><span>“Guardar borrador” puede aparecer como Próximamente.</span></li>
                                    </ul>
                                </div>
                            </FlipCard>
                        </div>
                    )}
                </div>
            </div>
        </ColSection>
    );
}
