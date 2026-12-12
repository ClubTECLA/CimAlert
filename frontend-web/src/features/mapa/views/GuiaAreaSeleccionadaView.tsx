import { useState } from "react";
import { LuPentagon, LuMousePointerClick, LuMap, LuListFilter, LuCircleCheck, LuTriangleAlert, LuX } from "react-icons/lu";
import ColSection from "@/components/layout/ColSection";
import { SegmentedTabs, TabItem } from "@/components/ui/SegmentedTabs";
import FlipCard from "@/components/ui/FlipCard";


// Guía de uso de "Área seleccionada" (dibujo de polígono en el mapa).
// Se abre desde "Mi perfil → Ayudas y guías → Guía de área seleccionada".
export default function GuiaAreaSeleccionadaView() {
    const [tab, setTab] = useState(0);

    return (
        <ColSection
            arrangementSubsections="toDown"
            title="Guía de área seleccionada"
            subtitle="Cómo dibujar un área y revisar lo que contiene"
            footerElement="CimAlert · consola v1.0 · sep 2026"
            className="min-h-0"
        >
            <div className="flex min-h-0 min-w-0 w-full flex-1 flex-col gap-4 font-ui sm:w-[max(28rem,calc(30vw-2rem))]">
                <SegmentedTabs format="row" activeTab={tab} onChange={setTab}>
                    <TabItem tabTitle="Uso básico" />
                    <TabItem tabTitle="Dibujar" />
                    <TabItem tabTitle="Resultados" />
                </SegmentedTabs>

                <div className="-mr-3 flex min-h-0 min-w-0 flex-1 flex-col gap-4 overflow-y-auto p-0.5 pb-4 pr-3.5 sm:-mr-4 sm:pr-4.5">
                    {tab === 0 && (
                        <div className="flex flex-col gap-4">
                            <FlipCard
                                title="¿Para qué sirve?"
                                icon={<LuPentagon className="size-4" aria-hidden />}
                                summary="Dibuja un polígono en el mapa para ver solo los incidentes y centros dentro de esa zona."
                            >
                                <div className="flex flex-col gap-3">
                                    <p className="text-sm text-ink-muted leading-relaxed">
                                        La herramienta <span className="font-medium text-ink">Seleccionar área</span> te permite
                                        delimitar una zona directamente en el mapa. Al terminar el dibujo, el sistema filtra los
                                        <span className="font-medium text-ink"> incidentes</span> y <span className="font-medium text-ink">centros de ayuda</span> que
                                        quedan dentro del área.
                                    </p>
                                    <div className="grid grid-cols-1 gap-3 sm:grid-cols-2">
                                        <div className="rounded-xl bg-subtle px-3 py-3">
                                            <p className="text-xs font-semibold text-ink">Quién puede usarlo</p>
                                            <p className="mt-1 text-xs text-ink-muted leading-relaxed">Disponible para roles oficiales. El botón no aparece para ciudadanos.</p>
                                        </div>
                                        <div className="rounded-xl bg-subtle px-3 py-3">
                                            <p className="text-xs font-semibold text-ink">Qué filtra</p>
                                            <p className="mt-1 text-xs text-ink-muted leading-relaxed">Aplica el mismo polígono a incidentes y a centros de ayuda.</p>
                                        </div>
                                    </div>
                                </div>
                            </FlipCard>

                            <FlipCard
                                title="Cómo empezar"
                                icon={<LuMousePointerClick className="size-4" aria-hidden />}
                                summary="Usa el botón de pentágono en los controles del mapa."
                            >
                                <div className="flex flex-col gap-3 text-sm text-ink-muted leading-relaxed">
                                    <ol className="flex list-inside list-decimal flex-col gap-2">
                                        <li>En el mapa, pulsa el control <span className="font-medium text-ink">Seleccionar área</span> (ícono de pentágono).</li>
                                        <li>El panel actual se cierra para dejarte dibujar sobre el mapa.</li>
                                        <li>Haz clic en el mapa para colocar los vértices del área.</li>
                                        <li>Al cerrar el polígono, se abre el panel <span className="font-medium text-ink">Área seleccionada</span> con los resultados.</li>
                                    </ol>
                                    <p className="text-xs text-ink-muted">Si estabas capturando un borrador en otro panel, el sistema te pedirá confirmar antes de cerrarlo.</p>
                                </div>
                            </FlipCard>

                            <FlipCard
                                title="Acciones principales"
                                icon={<LuCircleCheck className="size-4" aria-hidden />}
                                summary="Dibujar otra área, limpiar selección o cerrar el panel."
                            >
                                <div className="flex flex-col gap-2 text-sm text-ink-muted">
                                    <div className="rounded-xl border border-line-soft bg-canvas/40 p-3">
                                        <p className="font-medium text-ink">Dibujar otra área</p>
                                        <p className="mt-1 text-xs leading-relaxed">Inicia un nuevo dibujo. Si el nuevo polígono es válido, reemplaza al anterior.</p>
                                    </div>
                                    <div className="rounded-xl border border-line-soft bg-canvas/40 p-3">
                                        <p className="font-medium text-ink">Limpiar selección</p>
                                        <p className="mt-1 text-xs leading-relaxed">Quita el área y deja de filtrar incidentes y centros. Si el panel de área está abierto, se cierra.</p>
                                    </div>
                                    <div className="rounded-xl border border-line-soft bg-canvas/40 p-3">
                                        <p className="font-medium text-ink">Cerrar panel</p>
                                        <p className="mt-1 text-xs leading-relaxed">Cerrar el panel <span className="font-medium text-ink">no</span> elimina el área: el polígono sigue activo en el mapa y como filtro.</p>
                                    </div>
                                </div>
                            </FlipCard>
                        </div>
                    )}

                    {tab === 1 && (
                        <div className="flex flex-col gap-4">
                            <FlipCard
                                title="Dibujar el polígono"
                                icon={<LuMap className="size-4" aria-hidden />}
                                summary="Clic para agregar vértices; el primer punto sirve para cerrar el área."
                            >
                                <div className="flex flex-col gap-3">
                                    <ul className="flex flex-col gap-3 text-sm text-ink-muted">
                                        <li className="flex gap-3">
                                            <LuMousePointerClick className="mt-0.5 size-4 shrink-0 text-brand-text" aria-hidden />
                                            <span><span className="font-medium text-ink">Clic en el mapa:</span> agrega un vértice.</span>
                                        </li>
                                        <li className="flex gap-3">
                                            <LuCircleCheck className="mt-0.5 size-4 shrink-0 text-brand-text" aria-hidden />
                                            <span><span className="font-medium text-ink">Clic en el primer vértice:</span> cierra el polígono (cuando ya hay al menos 3 puntos).</span>
                                        </li>
                                        <li className="flex gap-3">
                                            <LuMousePointerClick className="mt-0.5 size-4 shrink-0 text-brand-text" aria-hidden />
                                            <span><span className="font-medium text-ink">Doble clic:</span> termina el polígono (no hace zoom mientras dibujas).</span>
                                        </li>
                                        <li className="flex gap-3">
                                            <LuX className="mt-0.5 size-4 shrink-0 text-brand-text" aria-hidden />
                                            <span><span className="font-medium text-ink">Esc:</span> cancela el dibujo y conserva el área anterior.</span>
                                        </li>
                                    </ul>
                                    <div className="rounded-xl bg-subtle px-3 py-3">
                                        <p className="text-xs font-semibold text-ink">También</p>
                                        <p className="mt-1 text-xs text-ink-muted leading-relaxed"><span className="font-medium text-ink">Enter</span> finaliza el dibujo cuando el foco no está en un botón/campo.</p>
                                    </div>
                                </div>
                            </FlipCard>

                            <FlipCard
                                title="Durante el dibujo"
                                icon={<LuPentagon className="size-4" aria-hidden />}
                                summary="Vista previa en tiempo real y cursor de dibujo."
                            >
                                <div className="flex flex-col gap-2 text-sm text-ink-muted leading-relaxed">
                                    <p>Mientras dibujas verás:</p>
                                    <ul className="flex flex-col gap-2">
                                        <li className="flex gap-2"><span className="font-bold text-brand-text">•</span><span>El contorno del área y una línea de vista previa que sigue el cursor.</span></li>
                                        <li className="flex gap-2"><span className="font-bold text-brand-text">•</span><span>Los vértices colocados; el primer punto se marca distinto para indicar dónde cerrar.</span></li>
                                        <li className="flex gap-2"><span className="font-bold text-brand-text">•</span><span>El cursor cambia a cruz y el botón del mapa queda activo para cancelar.</span></li>
                                    </ul>
                                </div>
                            </FlipCard>

                            <FlipCard
                                title="Si el polígono no es válido"
                                icon={<LuTriangleAlert className="size-4" aria-hidden />}
                                summary="No se aplica un área incompleta o inválida."
                            >
                                <div className="rounded-xl border border-amber-200 bg-amber-50 px-3 py-3 text-sm text-ink-muted leading-relaxed">
                                    <p>
                                        Si el dibujo no forma un área válida (por ejemplo, menos de 3 puntos, puntos alineados o líneas que se cruzan),
                                        el sistema <span className="font-medium text-ink">no reemplaza</span> el área anterior.
                                    </p>
                                    <p className="mt-2">En ese caso, simplemente vuelve a intentarlo con “Dibujar otra área”.</p>
                                </div>
                            </FlipCard>
                        </div>
                    )}

                    {tab === 2 && (
                        <div className="flex flex-col gap-4">
                            <FlipCard
                                title="Panel de resultados"
                                icon={<LuListFilter className="size-4" aria-hidden />}
                                summary="Muestra incidentes y centros dentro del área."
                            >
                                <div className="flex flex-col gap-3 text-sm text-ink-muted leading-relaxed">
                                    <p>
                                        Al terminar un dibujo válido se abre <span className="font-medium text-ink">Área seleccionada</span>.
                                        El panel muestra el total y una lista resumida de:
                                    </p>
                                    <div className="flex flex-col gap-2">
                                        <div className="rounded-xl bg-subtle px-3 py-3">
                                            <p className="text-xs font-semibold text-ink">Incidentes</p>
                                            <p className="mt-1 text-xs">Hasta 20 resultados recientes dentro del área. Puedes abrir el detalle o ir a la lista completa.</p>
                                        </div>
                                        <div className="rounded-xl bg-subtle px-3 py-3">
                                            <p className="text-xs font-semibold text-ink">Centros de ayuda</p>
                                            <p className="mt-1 text-xs">Hasta 20 centros dentro del área. Puedes abrir el detalle o ir a la lista completa.</p>
                                        </div>
                                    </div>
                                    <p className="text-xs">Si hay un error al cargar datos, el panel muestra un botón para reintentar.</p>
                                </div>
                            </FlipCard>

                            <FlipCard
                                title="Cómo convive con filtros"
                                icon={<LuCircleCheck className="size-4" aria-hidden />}
                                summary="El área se mantiene como filtro activo junto con otros filtros."
                            >
                                <div className="flex flex-col gap-2 text-sm text-ink-muted leading-relaxed">
                                    <ul className="flex flex-col gap-2">
                                        <li className="flex gap-2"><span className="font-bold text-brand-text">•</span><span>El área se aplica como filtro sobre incidentes y centros (además de los filtros normales).</span></li>
                                        <li className="flex gap-2"><span className="font-bold text-brand-text">•</span><span>En los filtros activos aparece la etiqueta <span className="font-medium text-ink">Área seleccionada</span>; al tocarla puedes volver al panel del área.</span></li>
                                        <li className="flex gap-2"><span className="font-bold text-brand-text">•</span><span>En “Filtros del mapa”, <span className="font-medium text-ink">Restablecer</span> conserva el polígono (solo restablece los demás filtros).</span></li>
                                        <li className="flex gap-2"><span className="font-bold text-brand-text">•</span><span>Cerrar el panel no quita el filtro; para quitarlo usa <span className="font-medium text-ink">Limpiar selección</span>.</span></li>
                                    </ul>
                                </div>
                            </FlipCard>

                            <FlipCard
                                title="Notas importantes"
                                icon={<LuTriangleAlert className="size-4" aria-hidden />}
                                summary="El filtro se calcula sobre los datos cargados en la app."
                            >
                                <div className="rounded-xl border border-amber-200 bg-amber-50 px-3 py-3 text-sm text-ink-muted leading-relaxed">
                                    <p>El filtrado por área se hace en la aplicación con los datos de incidentes y centros que ya están cargados.</p>
                                    <p className="mt-2">Si cambian los filtros o se actualizan los datos, el resultado del área se recalcula sobre la información disponible.</p>
                                </div>
                            </FlipCard>
                        </div>
                    )}
                </div>
            </div>
        </ColSection>
    );
}
