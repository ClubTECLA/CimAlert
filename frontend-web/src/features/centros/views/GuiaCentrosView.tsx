import { useState } from "react";
import { LuTent, LuListFilter, LuMapPin, LuPlus, LuCircleCheck, LuTriangleAlert } from "react-icons/lu";
import ColSection from "@/components/layout/ColSection";
import { SegmentedTabs, TabItem } from "@/components/ui/SegmentedTabs";
import FlipCard from "@/components/ui/FlipCard";

export default function GuiaCentrosView() {
    const [tab, setTab] = useState(0);

    return (
        <ColSection
            arrangementSubsections="toDown"
            title="Guía de Centros"
            subtitle="Cómo consultar y registrar centros de ayuda"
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
                            <FlipCard title="¿Qué es Centros?" icon={<LuTent className="size-4" aria-hidden />} summary="Consulta refugios y centros de ayuda en mapa y lista.">
                                <div className="flex flex-col gap-3 text-sm text-ink-muted leading-relaxed">
                                    <p>La sección <span className="font-medium text-ink">Centros de ayuda</span> muestra refugios y otros centros (rescate, salud, seguridad, etc.) con su tipo, ubicación y disponibilidad.</p>
                                    <p>Los centros se muestran en el mapa con íconos cuadrados para distinguirlos de los incidentes.</p>
                                </div>
                            </FlipCard>

                            <FlipCard title="Lista y filtros" icon={<LuListFilter className="size-4" aria-hidden />} summary="Pestañas por disponibilidad y filtros por tipo.">
                                <div className="flex flex-col gap-2 text-sm text-ink-muted leading-relaxed">
                                    <ul className="flex flex-col gap-2">
                                        <li className="flex gap-2"><span className="font-bold text-brand-text">•</span><span><span className="font-medium text-ink">Activos:</span> muestra centros que no están llenos (en refugios). No es lo mismo que el estado interno “activo”.</span></li>
                                        <li className="flex gap-2"><span className="font-bold text-brand-text">•</span><span><span className="font-medium text-ink">Ocupados:</span> muestra refugios llenos.</span></li>
                                        <li className="flex gap-2"><span className="font-bold text-brand-text">•</span><span><span className="font-medium text-ink">Todos:</span> muestra todos los centros sin filtro de ocupación.</span></li>
                                        <li className="flex gap-2"><span className="font-bold text-brand-text">•</span><span>Los chips de tipo permiten ocultar/mostrar tipos de centro. En “Ocupados” solo aplica refugios.</span></li>
                                        <li className="flex gap-2"><span className="font-bold text-brand-text">•</span><span>La lista carga por bloques con “Cargar 5 más”.</span></li>
                                    </ul>
                                </div>
                            </FlipCard>

                            <FlipCard title="Mapa y área" icon={<LuMapPin className="size-4" aria-hidden />} summary="Los centros también responden al área seleccionada y filtros del mapa.">
                                <div className="flex flex-col gap-2 text-sm text-ink-muted leading-relaxed">
                                    <p>Al seleccionar un centro en lista/mapa se abre su detalle y el mapa se centra en él.</p>
                                    <p>Los filtros del mapa incluyen una sección de <span className="font-medium text-ink">Centros de ayuda</span> y también pueden combinarse con el polígono de “Área seleccionada”.</p>
                                    <p className="text-xs">Los filtros no se guardan al recargar; el área dibujada se maneja por separado.</p>
                                </div>
                            </FlipCard>
                        </div>
                    )}

                    {tab === 1 && (
                        <div className="flex flex-col gap-4">
                            <FlipCard title="Detalle del centro" icon={<LuTent className="size-4" aria-hidden />} summary="Tipo, ubicación, capacidad y estado visible.">
                                <div className="flex flex-col gap-2 text-sm text-ink-muted leading-relaxed">
                                    <p>El detalle muestra nombre, tipo, descripción, folio, fecha de registro y ubicación.</p>
                                    <ul className="flex flex-col gap-2">
                                        <li className="flex gap-2"><span className="font-bold text-brand-text">•</span><span><span className="font-medium text-ink">Ubicación:</span> intenta mostrar dirección (geocodificación inversa) y si no, coordenadas.</span></li>
                                        <li className="flex gap-2"><span className="font-bold text-brand-text">•</span><span><span className="font-medium text-ink">Capacidad:</span> solo aplica a refugios. Se muestra “Disponible/Ocupado” y lugares disponibles.</span></li>
                                        <li className="flex gap-2"><span className="font-bold text-brand-text">•</span><span><span className="font-medium text-ink">Visibilidad:</span> indica si el centro está visible en la app.</span></li>
                                    </ul>
                                </div>
                            </FlipCard>

                            <FlipCard title="Acciones del detalle" icon={<LuCircleCheck className="size-4" aria-hidden />} summary="Editar la capacidad de un refugio o eliminar un centro.">
                                <div className="rounded-xl bg-subtle px-3 py-3 text-sm text-ink-muted leading-relaxed">
                                    <ul className="flex flex-col gap-2">
                                        <li className="flex gap-2"><span className="font-bold text-brand-text">•</span><span><span className="font-medium text-ink">Editar:</span> cambia la capacidad total de un refugio y las personas que hay. La app muestra los lugares libres.</span></li>
                                        <li className="flex gap-2"><span className="font-bold text-brand-text">•</span><span><span className="font-medium text-ink">Eliminar:</span> borra el centro definitivamente, también de la app. No se puede deshacer.</span></li>
                                        <li className="flex gap-2"><span className="font-bold text-brand-text">•</span><span>Solo el administrador puede editar y eliminar. <span className="font-medium text-ink">Estado</span> y <span className="font-medium text-ink">Compartir</span> siguen como “Próximamente”.</span></li>
                                    </ul>
                                </div>
                            </FlipCard>

                            <FlipCard title="Notas importantes" icon={<LuTriangleAlert className="size-4" aria-hidden />} summary="Reglas de disponibilidad para refugios.">
                                <div className="rounded-xl border border-amber-200 bg-amber-50 px-3 py-3 text-sm text-ink-muted leading-relaxed">
                                    <ul className="flex flex-col gap-2">
                                        <li className="flex gap-2"><span className="font-bold text-brand-text">•</span><span>Solo los <span className="font-medium text-ink">refugios</span> manejan ocupación/capacidad.</span></li>
                                        <li className="flex gap-2"><span className="font-bold text-brand-text">•</span><span>Un refugio sin capacidad registrada se considera disponible.</span></li>
                                        <li className="flex gap-2"><span className="font-bold text-brand-text">•</span><span>La lista muestra coordenadas; la dirección detallada se resuelve en el panel de detalle.</span></li>
                                    </ul>
                                </div>
                            </FlipCard>
                        </div>
                    )}

                    {tab === 2 && (
                        <div className="flex flex-col gap-4">
                            <FlipCard title="Crear un centro (admin)" icon={<LuPlus className="size-4" aria-hidden />} summary="Registro rápido con tipo, ubicación y capacidad opcional.">
                                <div className="flex flex-col gap-2 text-sm text-ink-muted leading-relaxed">
                                    <ol className="flex list-inside list-decimal flex-col gap-2">
                                        <li>Elige el <span className="font-medium text-ink">tipo</span> de centro.</li>
                                        <li>Captura el <span className="font-medium text-ink">nombre</span> (obligatorio) y descripción (opcional).</li>
                                        <li>Define la <span className="font-medium text-ink">ubicación</span> buscando dirección o ajustando el marcador en el mapa.</li>
                                        <li>Si es refugio, puedes capturar <span className="font-medium text-ink">lugares disponibles</span>.</li>
                                        <li>Pulsa <span className="font-medium text-ink">Publicar centro</span>.</li>
                                    </ol>
                                </div>
                            </FlipCard>

                            <FlipCard title="Qué pasa al publicar" icon={<LuCircleCheck className="size-4" aria-hidden />} summary="Se publica y abre el detalle del centro creado.">
                                <div className="flex flex-col gap-2 text-sm text-ink-muted leading-relaxed">
                                    <p>Al publicar, el centro se guarda y se abre su detalle. El botón de regreso no vuelve al formulario enviado.</p>
                                    <p>El nuevo centro inicia visible/activo. Si es refugio y capturaste lugares, se guarda con capacidad y cantidad inicial 0.</p>
                                </div>
                            </FlipCard>

                            <FlipCard title="Permisos y límites" icon={<LuTriangleAlert className="size-4" aria-hidden />} summary="Solo administradores pueden crear centros.">
                                <div className="rounded-xl border border-amber-200 bg-amber-50 px-3 py-3 text-sm text-ink-muted leading-relaxed">
                                    <p><span className="font-medium text-ink">Solo admin</span> puede crear centros (el botón “Agregar” no aparece para otros roles).</p>
                                    <p className="mt-2 text-xs">Nombre máx. 50 caracteres, descripción máx. 500. “Guardar borrador” y fotos de centro pueden estar como Próximamente.</p>
                                </div>
                            </FlipCard>
                        </div>
                    )}
                </div>
            </div>
        </ColSection>
    );
}
