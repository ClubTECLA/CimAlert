import { createElement, useEffect, useRef, useState, type ChangeEvent, type SubmitEvent } from "react";
import { LuArchive, LuArchiveRestore, LuBell, LuBuilding2, LuCheck, LuClock, LuDownload, LuImage, LuImagePlus, LuInfo, LuMapPin, LuPencil, LuSend, LuShare, LuTrash2, LuUser, LuUsers } from "react-icons/lu";
import DetailHero from "@/features/reportes/components/DetailHero";
import MediaViewer from "@/features/reportes/components/MediaViewer";
import IncidentAction from "@/features/reportes/components/IncidentAction";
import IncidentMoreActions from "@/features/reportes/components/IncidentMoreActions";
import DetailRow from "@/features/reportes/components/DetailRow";
import CommentItem, { type CommentAuthor } from "@/features/reportes/components/CommentItem";
import Button from "@/components/ui/Button";
import { Badge, StatusBadge } from "@/features/reportes/components/Badge";
import { SegmentedTabs, TabItem } from "@/components/ui/SegmentedTabs";
import { useAuth } from "@/features/sesion/useAuth";
import { useReportes } from "@/features/reportes/useReportes";
import { useReporteDetalle } from "@/features/reportes/useReporteDetalle";
import { useSysMessage } from "@/components/ui/SysMessageContext";
import type { ApiComentario, ApiDependencia } from "@/types/api-types";
import { categoryIcon } from "@/features/categorias/categories";
import { esVideoPath, folio, formatDateTime, fotoUrl, incidentBorderColor, incidentColor, incidentIconColor, multimediaLabel, PENDING_ICON_STYLE, pinOfficialFirst, sinAtender } from "@/features/reportes/reportFormat";
import { isOfficialRole, rolLabel } from "@/features/sesion/users";
import { estaCerrado, estaDescartado, estadoVisible } from "@/features/reportes/estadoVisible";
import { listarDependencias } from "@/features/dependencias/dependencias.services";
import { prepararFoto } from "@/features/reportes/prepararFoto";

// Mismo límite que el backend para un comentario (crear_comentario_request.yaml).
const COMMENT_MAX_LENGTH = 500;
const sectionTitleStyle = "text-xs font-semibold tracking-[0.72px] text-ink-muted";
const noteStyle = "py-6 text-center text-sm text-ink-muted";
// Acciones del Figma que aún no tienen endpoint: se muestran deshabilitadas.
const SOON = "Próximamente";
const STATE_FORBIDDEN = "Solo los roles oficiales pueden cambiar el estado";
const STATE_FINAL = "Este incidente ya está cerrado: su estado no se puede cambiar";
const stateOptionStyle = "rounded-full border px-3 py-1.5 text-sm font-semibold transition disabled:cursor-default";
const stateOptionTone = (selected: boolean) => selected ? "border-brand bg-brand text-white" : "border-line bg-white text-ink hover:bg-brand-subtle disabled:opacity-60";

interface IncidentDetailViewProps {
    reporteId: string
}

const PHOTO_ACCEPT = "image/jpeg,image/png,image/webp,image/heic,image/heif,.heic,.heif,.jpg,.jpeg,.png,.webp";

// "Panel · Detalle de incidente" del Figma (pantallas 9, 11 y 12): resumen, comentarios e historial.
// La cabecera usa el resumen que ya tiene ReportesContext, así se pinta al instante mientras llega el detalle.
export default function IncidentDetailView({ reporteId }: IncidentDetailViewProps) {
    const { user } = useAuth();
    const { reportes, categories } = useReportes();
    const { reporte, error, comentar, cambiarEstado, asignarDependencia, cambiarHistorico, agregarFoto, retirarFoto } = useReporteDetalle(reporteId);
    const { showMessage } = useSysMessage();

    const [tab, setTab] = useState(0);
    const [comment, setComment] = useState("");
    const [sending, setSending] = useState(false);
    const [stateMenuOpen, setStateMenuOpen] = useState(false);
    const [changingState, setChangingState] = useState(false);
    const [changingHistorico, setChangingHistorico] = useState(false);
    const [uploadingPhoto, setUploadingPhoto] = useState(false);
    const photoInputRef = useRef<HTMLInputElement>(null);
    // Un cambio a la vez: el de estado y el de histórico se bloquean entre sí (useReporteDetalle además los encola).
    const busy = changingState || changingHistorico;
    // Cierre (resolver o descartar) pendiente de confirmar: después ya no se puede cambiar.
    const [confirming, setConfirming] = useState<"Resuelto" | "Descartado" | null>(null);
    // "Asignado" elegido en el menú de estado: falta decir a qué dependencia.
    const [choosingDependencia, setChoosingDependencia] = useState(false);
    // null mientras cargan; con error, el menú lo dice y al abrirlo otra vez se vuelven a pedir.
    const [dependencias, setDependencias] = useState<ApiDependencia[] | null>(null);
    const [dependenciasError, setDependenciasError] = useState(false);

    const cargarDependencias = () => listarDependencias().then(
        (lista) => { setDependencias(lista); setDependenciasError(false) },
        () => setDependenciasError(true),
    );
    useEffect(() => { void cargarDependencias() }, []);

    const base = reporte ?? reportes?.find((item) => item.id === reporteId);
    const category = base ? categories.get(base.incidente_id) : undefined;
    const estado = base ? estadoVisible(base) : null;
    const color = base ? incidentColor(estado, category?.color) : "var(--color-ink-muted)";
    const icon = createElement(categoryIcon(category?.nombre ?? ""), { "aria-hidden": true });
    const photo = reporte?.multimedia[0];
    // Archivo abierto en el visor (null: cerrado). Se comprueba contra la lista por si cambió al recargar el detalle.
    const [viewerIndex, setViewerIndex] = useState<number | null>(null);
    const viewerOpen = viewerIndex !== null && !!reporte?.multimedia[viewerIndex];
    // Misma regla que el backend (PATCH /reportes/{id}/estado): cualquier rol menos ciudadano.
    const canChangeState = isOfficialRole(user?.rol_name);
    // Resuelto y descartado no tienen vuelta atrás en el backend.
    const isFinal = !!reporte && estaCerrado(reporte);
    const dependencia = dependencias?.find((item) => item.id === base?.dependencia_id);
    // Las mismas reglas para la fila de acciones y para "Más acciones" (teléfono).
    const stateDisabled = !reporte || !canChangeState || isFinal;
    const stateTooltip = !canChangeState ? STATE_FORBIDDEN : isFinal ? STATE_FINAL : undefined;
    const discardDisabled = !reporte || !canChangeState || busy || isFinal;
    const discardTooltip = !canChangeState ? STATE_FORBIDDEN : isFinal ? STATE_FINAL : "Quitar de la web y de la app (no se puede deshacer)";
    const toggleStateMenu = () => {
        setConfirming(null);
        setChoosingDependencia(false);
        setStateMenuOpen((open) => !open);
        if (dependenciasError) void cargarDependencias();
    };

    const changeState = async (cambio: () => Promise<void>) => {
        if (busy) return;
        setChangingState(true);
        try {
            await cambio();
            setStateMenuOpen(false);
            setChoosingDependencia(false);
        } catch (err) {
            showMessage(err instanceof Error ? err.message : "No se pudo cambiar el estado.", { color: "red", type: "float", title: "Estado" });
        } finally {
            setChangingState(false);
            setConfirming(null);
        }
    };

    const yaSubioFoto = !!reporte && !!user && reporte.multimedia.some((m) => m.user_id === user.id);
    const puedeAgregarFoto = !!reporte && !yaSubioFoto;

    const handlePickPhoto = () => {
        if (!puedeAgregarFoto || uploadingPhoto) return;
        photoInputRef.current?.click();
    };

    const handlePhotoSelected = async (e: ChangeEvent<HTMLInputElement>) => {
        const file = e.target.files?.[0];
        // Se vacía para poder volver a elegir el mismo archivo.
        e.target.value = "";
        if (!file || !reporte) return;

        setUploadingPhoto(true);
        try {
            const preparada = await prepararFoto(file);
            await agregarFoto(preparada.blob);
            showMessage("La foto se agregó al reporte.", { color: "green", type: "float", title: "Foto" });
        } catch (err) {
            const status = (err as { status?: number } | null)?.status;
            const message = status === 409
                ? "Ya se subió una foto para este reporte."
                : err instanceof Error ? err.message : "No se pudo subir la foto.";
            showMessage(message, { color: "red", type: "float", title: "Foto" });
        } finally {
            setUploadingPhoto(false);
        }
    };

    // Pasar a histórico se puede deshacer, así que no se pide confirmación.
    const handleHistorico = async () => {
        if (!reporte || busy) return;
        const esHistorico = !reporte.es_historico;
        setChangingHistorico(true);
        try {
            await cambiarHistorico(esHistorico);
            showMessage(esHistorico
                ? "El incidente pasó a histórico: ya no aparece en Incidentes y cuenta para el riesgo."
                : "El incidente volvió a Incidentes y dejó de contar para el riesgo.", { color: "green", type: "float", title: "Histórico" });
        } catch (err) {
            showMessage(err instanceof Error ? err.message : "No se pudo cambiar el incidente.", { color: "red", type: "float", title: "Histórico" });
        } finally {
            setChangingHistorico(false);
        }
    };

    // Con dependencia el reporte es Asignado; sin ella (null) vuelve a Recibido.
    const handleDependencia = (dependenciaId: string | null) => {
        if (!reporte || dependenciaId === reporte.dependencia_id) return;
        void changeState(() => asignarDependencia(dependenciaId, reporte.dependencia_id));
    };

    const handleSendComment = async (e: SubmitEvent<HTMLFormElement>) => {
        e.preventDefault();
        const text = comment.trim();
        if (!text || sending) return;

        setSending(true);
        try {
            await comentar(text);
            setComment("");
        } catch (err) {
            showMessage(err instanceof Error ? err.message : "No se pudo publicar el comentario.", { color: "red", type: "float", title: "Comentario" });
        } finally {
            setSending(false);
        }
    };

    const confirmations = base?.avistamientos ?? 0;
    const commentCount = reporte?.comentarios.length;

    // El backend devuelve el autor y su rol en cada comentario. CommentItem solo muestra el de los oficiales; los
    // ciudadanos y los de autor desconocido (respuestas antiguas) salen como "Anónimo".
    const authorOf = (item: ApiComentario): CommentAuthor | undefined =>
        item.username ? { name: item.username, rol: item.rol_name } : undefined;
    const isOfficial = (item: ApiComentario) => isOfficialRole(authorOf(item)?.rol);
    const comments = pinOfficialFirst(reporte?.comentarios ?? [], isOfficial);

    return (
        // Ancho fijo del Figma (440 px aprox.): con w-fit, un comentario largo ensancharía el panel.
        <div className="flex h-full min-h-0 w-full flex-col gap-2 font-ui overflow-y-auto [@media(min-height:741px)]:overflow-visible sm:w-[max(25rem,calc(25vw-2rem))]">
            <input
                ref={photoInputRef}
                type="file"
                accept={PHOTO_ACCEPT}
                className="hidden"
                aria-hidden="true"
                tabIndex={-1}
                onChange={(e) => { void handlePhotoSelected(e) }}
            />
            <DetailHero
                compactOnShortScreens
                color={color}
                icon={icon}
                photo={photo && fotoUrl(photo.path)}
                video={!!photo && esVideoPath(photo.path)}
                onOpen={() => setViewerIndex(0)}
            >
                {!!reporte?.multimedia.length &&
                    <span className="flex items-center gap-1.5 rounded-full bg-black/55 px-2.5 py-1.25 text-xs font-semibold text-white">
                        <LuImage className="size-3.5" aria-hidden />
                        {multimediaLabel(reporte.multimedia.map((item) => item.path))}
                    </span>
                }
                {base &&
                    <span className="ml-auto flex items-center gap-1.5 rounded-full bg-surface px-2.5 py-1.25 text-xs font-semibold text-brand-text">
                        <LuUsers className="size-3.5" aria-hidden />
                        {base.es_oficial
                            ? "Aviso oficial"
                            : confirmations
                                ? `Reporte ciudadano · ${confirmations} ${confirmations === 1 ? "vecino" : "vecinos"}`
                                : "Reporte ciudadano"}
                    </span>
                }
            </DetailHero>
            {viewerOpen &&
                <MediaViewer
                    items={reporte.multimedia}
                    index={viewerIndex}
                    onIndexChange={setViewerIndex}
                    onClose={() => setViewerIndex(null)}
                    place={reporte.direccion}
                    onRemoveMultimedia={canChangeState ? retirarFoto : undefined}
                />
            }

            <div className="flex flex-col gap-2.5 pt-2">
                <div className="flex items-center gap-3">
                    <span
                        className={`flex size-11 shrink-0 items-center justify-center rounded-full border-2 border-transparent text-white [&>svg]:size-5.5 ${base && sinAtender(base) ? PENDING_ICON_STYLE : ""}`}
                        style={{
                            backgroundColor: color,
                            borderColor: incidentBorderColor(estado),
                            color: base && incidentIconColor(estado, category?.color),
                        }}
                    >
                        {icon}
                    </span>
                    <div className="flex min-w-0 flex-1 flex-col gap-0.5">
                        <h2 className="truncate text-title font-bold text-ink max-sm:text-lg">{category?.etiqueta ?? "Incidente"}</h2>
                        {base &&
                            <span className="flex items-center gap-1 text-caption text-ink-muted">
                                <LuMapPin className="size-3.5 shrink-0" aria-hidden />
                                {/* La dirección la guarda quien crea el reporte; sin ella se muestran las coordenadas. */}
                                <span className="truncate">{base.direccion ?? `${base.latitude.toFixed(5)}, ${base.longitude.toFixed(5)}`}</span>
                            </span>
                        }
                    </div>
                    {/* En teléfono, el estado y el folio junto al título y las acciones en "Más acciones": deja más alto
                        para la información de abajo. */}
                    {base &&
                        <div className="flex shrink-0 flex-col items-end gap-1 sm:hidden">
                            <span className="flex items-center gap-1">
                                {reporte?.es_historico && <Badge tone="info">Histórico</Badge>}
                                <StatusBadge reporte={base} />
                            </span>
                            <span className="font-mono text-xs font-medium text-ink-muted">{folio(base.id)}</span>
                        </div>
                    }
                    <IncidentMoreActions
                        className="sm:hidden"
                        actions={[
                            { id: "estado", title: "Cambiar estado", icon: <LuCheck />, onClick: toggleStateMenu, disabled: stateDisabled, tooltip: stateTooltip },
                            {
                                id: "agregar-foto",
                                title: uploadingPhoto ? "Subiendo foto…" : "Añadir una foto",
                                icon: <LuImagePlus />,
                                onClick: handlePickPhoto,
                                disabled: !puedeAgregarFoto || uploadingPhoto || busy,
                                tooltip: yaSubioFoto ? "Ya agregaste una foto a este reporte" : undefined,
                            },
                            { id: "editar", title: "Editar incidente", icon: <LuPencil />, disabled: true, tooltip: SOON },
                            { id: "compartir", title: "Compartir enlace", icon: <LuShare />, disabled: true, tooltip: SOON },
                            { id: "exportar", title: "Exportar ficha (PDF)", icon: <LuDownload />, disabled: true, tooltip: SOON },
                            // Igual que el botón de pantallas grandes: cualquier rol menos ciudadano.
                            ...(reporte && canChangeState ? [{
                                id: "historico",
                                title: reporte.es_historico ? "Volver a activos" : "Pasar a histórico",
                                icon: reporte.es_historico ? <LuArchiveRestore /> : <LuArchive />,
                                onClick: () => { void handleHistorico() },
                                disabled: busy,
                            }] : []),
                            { id: "descartar", title: "Descartar incidente", icon: <LuTrash2 />, variant: "danger", onClick: () => setConfirming("Descartado"), disabled: discardDisabled, tooltip: discardTooltip },
                        ]}
                    />
                </div>
                {base &&
                    <div className="flex flex-wrap items-center gap-2 max-sm:hidden">
                        <StatusBadge reporte={base} />
                        {reporte?.es_historico && <Badge tone="info">Histórico</Badge>}
                        <span className="font-mono text-xs font-medium text-ink-muted">{folio(base.id)}</span>
                        {/* Misma regla que el backend (PUT/DELETE /reportes/{id}/historico): cualquier rol menos ciudadano. */}
                        {reporte && canChangeState &&
                            <span className="ml-auto">
                                <Button
                                    size="sm"
                                    variant="subtle"
                                    icon={reporte.es_historico ? <LuArchiveRestore /> : <LuArchive />}
                                    title={reporte.es_historico ? "Volver a activos" : "Pasar a histórico"}
                                    tooltip={reporte.es_historico
                                        ? "Vuelve a Incidentes y deja de contar para el riesgo"
                                        : "Sale de Incidentes y pasa a contar para el mapa de riesgo"}
                                    onClick={() => { void handleHistorico() }}
                                    disabled={busy}
                                />
                            </span>
                        }
                    </div>
                }
                <div className="flex justify-between pt-1 max-sm:hidden">
                    <IncidentAction
                        icon={<LuCheck />}
                        label="Estado"
                        tone="primary"
                        expanded={stateMenuOpen}
                        onClick={toggleStateMenu}
                        disabled={stateDisabled}
                        tooltip={stateTooltip}
                    />
                    <IncidentAction
                        icon={<LuImagePlus />}
                        label={uploadingPhoto ? "Subiendo" : "Añadir foto"}
                        onClick={handlePickPhoto}
                        disabled={!puedeAgregarFoto || uploadingPhoto || busy}
                        tooltip={yaSubioFoto ? "Ya agregaste una foto a este reporte" : undefined}
                    />
                    <IncidentAction icon={<LuPencil />} label="Editar" disabled tooltip={SOON} />
                    <IncidentAction icon={<LuShare />} label="Compartir" disabled tooltip={SOON} />
                    <IncidentAction icon={<LuDownload />} label="Exportar" disabled tooltip={SOON} />
                    <IncidentAction
                        icon={<LuTrash2 />}
                        label="Descartar"
                        tone="danger"
                        onClick={() => setConfirming("Descartado")}
                        disabled={discardDisabled}
                        tooltip={discardTooltip}
                    />
                </div>
                {base && estaDescartado(base) &&
                    <p className="rounded-2xl bg-subtle p-3 text-caption text-ink-secondary">Este incidente se descartó: ya no aparece en la web ni en la app.</p>
                }
                {confirming
                    ? <div role="group" aria-label="Confirmar cambio de estado" className="flex flex-col gap-2.5 rounded-2xl bg-subtle p-3">
                        <p className="text-caption text-ink-secondary">
                            {confirming === "Descartado"
                                ? "¿Descartar este incidente? Dejará de aparecer en la web y en la app, y no se puede deshacer."
                                : <>¿Marcar este incidente como <span className="font-semibold text-ink">Resuelto</span>? Después ya no se podrá cambiar.</>}
                        </p>
                        <div className="flex justify-end gap-2">
                            <Button size="sm" variant="secondary" title="Cancelar" onClick={() => setConfirming(null)} disabled={busy} />
                            <Button
                                size="sm"
                                variant={confirming === "Descartado" ? "danger" : "primary"}
                                title={confirming === "Descartado" ? "Descartar" : "Marcar como Resuelto"}
                                onClick={() => { void changeState(() => cambiarEstado(confirming)) }}
                                disabled={busy}
                            />
                        </div>
                    </div>
                    : stateMenuOpen && reporte && !isFinal &&
                    <div className="flex flex-col gap-2.5 rounded-2xl bg-subtle p-2.5">
                        <div role="group" aria-label="Cambiar estado" className="flex flex-wrap gap-2">
                            <button
                                type="button"
                                aria-pressed={estado === "Recibido"}
                                disabled={busy || estado === "Recibido"}
                                onClick={() => handleDependencia(null)}
                                className={`${stateOptionStyle} ${stateOptionTone(estado === "Recibido")}`}
                            >
                                Recibido
                            </button>
                            {/* Ya asignado también se puede pulsar, para pasarlo a otra dependencia. */}
                            <button
                                type="button"
                                aria-pressed={estado === "Asignado"}
                                aria-expanded={choosingDependencia}
                                disabled={busy}
                                onClick={() => setChoosingDependencia((open) => !open)}
                                className={`${stateOptionStyle} ${stateOptionTone(estado === "Asignado")}`}
                            >
                                Asignado
                            </button>
                            <button
                                type="button"
                                disabled={busy}
                                onClick={() => setConfirming("Resuelto")}
                                className={`${stateOptionStyle} ${stateOptionTone(false)}`}
                            >
                                Resuelto
                            </button>
                        </div>
                        {choosingDependencia &&
                            <div role="group" aria-label="Asignar a una dependencia" className="flex flex-col gap-2 border-t border-line pt-2.5">
                                <span className="text-xs font-semibold text-ink-muted">¿A qué dependencia?</span>
                                {!dependencias &&
                                    <span className="text-caption text-ink-muted">{dependenciasError ? "No se pudieron cargar las dependencias." : "Cargando dependencias…"}</span>
                                }
                                <div className="flex flex-wrap gap-2">
                                    {dependencias?.filter((item) => item.esta_activa).map((item) => {
                                        const selected = item.id === reporte.dependencia_id;
                                        return (
                                            <button
                                                key={item.id}
                                                type="button"
                                                aria-pressed={selected}
                                                disabled={busy || selected}
                                                onClick={() => handleDependencia(item.id)}
                                                className={`${stateOptionStyle} ${stateOptionTone(selected)}`}
                                            >
                                                {item.nombre}
                                            </button>
                                        );
                                    })}
                                </div>
                            </div>
                        }
                    </div>
                }
            </div>

            <SegmentedTabs className="shrink-0" format="row" activeTab={tab} onChange={setTab}>
                <TabItem tabTitle="Resumen" />
                <TabItem tabTitle="Comentarios" tabBadge={commentCount} />
                <TabItem tabTitle="Historial" />
            </SegmentedTabs>

            {/* En pantallas bajas se desplaza todo el panel para dejar espacio al resumen. */}
            <div className="flex min-h-0 flex-none flex-col gap-3.5 pb-4 pt-2 [@media(min-height:741px)]:flex-1 [@media(min-height:741px)]:overflow-y-auto">
                {error && <span className={noteStyle}>{error}</span>}
                {!error && !reporte && <span className={noteStyle}>Cargando detalle…</span>}

                {reporte && tab === 0 && <>
                    <h3 className={sectionTitleStyle}>ETIQUETAS DEL REPORTE</h3>
                    {reporte.tags.length
                        ? <div className="flex flex-wrap gap-2">
                            {reporte.tags.map((tag) => <Badge key={tag.id} tone="info">{`${tag.nombre} · ${tag.count}`}</Badge>)}
                        </div>
                        : <span className="text-caption text-ink-muted">Nadie ha agregado etiquetas todavía.</span>
                    }

                    <section className="flex flex-col gap-1 rounded-2xl bg-subtle px-4 py-3.5">
                        <h3 className="text-sm font-semibold text-ink">Confirmaciones de vecinos</h3>
                        <p className="text-caption text-ink-secondary">
                            {reporte.es_oficial
                                ? "Aviso oficial: no necesita confirmaciones de vecinos."
                                : confirmations
                                    ? `${confirmations} ${confirmations === 1 ? "persona confirmó" : "personas confirmaron"} que sigue ocurriendo.`
                                    : "Todavía nadie ha confirmado que sigue ocurriendo."}
                        </p>
                    </section>

                    <section className="flex flex-col divide-y divide-line rounded-2xl border border-line">
                        <DetailRow icon={<LuUser />} label="Primer reporte" value={formatDateTime(reporte.created_at)} />
                        {!!reporte.dependencia_id &&
                            <DetailRow icon={<LuBuilding2 />} label="Dependencia" value={dependencia?.nombre ?? (dependenciasError ? "No se pudo cargar" : "Cargando…")} />
                        }
                        {reporte.updated_at !== reporte.created_at &&
                            <DetailRow icon={<LuClock />} label="Última actualización" value={formatDateTime(reporte.updated_at)} />
                        }
                        {!!category?.radio &&
                            <DetailRow icon={<LuBell />} label="Alerta de proximidad" value={`Radio de ${category.radio} m`} />
                        }
                        <DetailRow icon={<LuMapPin />} label="Coordenadas" value={`${reporte.latitude.toFixed(5)}, ${reporte.longitude.toFixed(5)}`} />
                    </section>
                </>}

                {reporte && tab === 1 && (comments.length
                    ? comments.map((item) => <CommentItem key={item.id} comentario={item} author={authorOf(item)} />)
                    : <span className={noteStyle}>Todavía no hay comentarios.</span>
                )}

                {reporte && tab === 2 && <>
                    <ol className="flex flex-col">
                        {[
                            { title: "Reporte enviado", detail: formatDateTime(reporte.created_at) },
                            {
                                title: `${estado ? `Estado actual: ${estado}` : "Incidente descartado"}`,
                                detail: reporte.updated_at !== reporte.created_at ? `Actualizado ${formatDateTime(reporte.updated_at)}` : "Sin cambios desde que se envió",
                            },
                        ].map((step, index, steps) =>
                            <li key={step.title} className="relative flex gap-3 pb-4 last:pb-0">
                                {index < steps.length - 1 && <span className="absolute left-2.5 top-6 bottom-0 w-px bg-success" aria-hidden />}
                                <span className="flex size-5 shrink-0 items-center justify-center rounded-full bg-success text-white" aria-hidden>
                                    <LuCheck className="size-3" />
                                </span>
                                <div className="flex flex-col gap-0.5">
                                    <span className="text-sm font-semibold text-ink">{step.title}</span>
                                    <span className="text-xs text-ink-muted">{step.detail}</span>
                                </div>
                            </li>
                        )}
                    </ol>
                    {/* shortcut: solo creación y estado actual; mostrar todos los cambios cuando el backend exponga el historial. */}
                    <p className="flex gap-2 rounded-2xl bg-brand-subtle px-4 py-3 text-caption text-brand-text">
                        <LuInfo className="mt-0.5 size-4 shrink-0" aria-hidden />
                        El historial completo de cambios de estado llegará cuando el backend lo exponga.
                    </p>
                </>}
            </div>

            {reporte && tab === 1 &&
                <form onSubmit={handleSendComment} className="flex items-center gap-2 rounded-full bg-subtle py-1 pl-4 pr-1">
                    <input
                        type="text"
                        value={comment}
                        onChange={(e) => setComment(e.target.value)}
                        maxLength={COMMENT_MAX_LENGTH}
                        placeholder={user?.rol_name ? `Responder como ${rolLabel(user.rol_name)}…` : "Escribe un comentario"}
                        aria-label="Escribe un comentario"
                        className="min-w-0 flex-1 bg-transparent text-sm text-ink outline-none placeholder:text-ink-muted"
                    />
                    <Button
                        type="submit"
                        variant="report"
                        icon={<LuSend />}
                        ariaLabel="Enviar comentario"
                        disabled={sending || !comment.trim()}
                        className="rounded-full!"
                    />
                </form>
            }
        </div>
    );
}
