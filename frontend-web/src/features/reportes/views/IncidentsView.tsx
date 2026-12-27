import { useState } from "react";
import { LuPlus } from "react-icons/lu";
import ColSection from "@/components/layout/ColSection";
import CategoryChip from "@/components/ui/CategoryChip";
import IncidentRow from "@/features/reportes/components/IncidentRow";
import Button from "@/components/ui/Button";
import ExportarMenu from "@/components/ui/ExportarMenu";
import { SegmentedTabs, TabItem } from "@/components/ui/SegmentedTabs";
import { useAuth } from "@/features/sesion/useAuth";
import { useCommonPanel } from "@/panels/useCommonPanel";
import { useReportes } from "@/features/reportes/useReportes";
import { useGuideWelcome } from "@/features/ayuda/useGuideWelcome";
import {
    exportaAbiertosJuntos, exportQuery, filterReportes, TAB_STATUSES, tabOf, toggled, type ReportFilters, type ReportTab as Tab,
} from "@/features/reportes/reportFilters";
import { masRecientes } from "@/features/resumen/resumen";
import { exportarReportes } from "@/features/reportes/reportes.services";
import { canPublishIncidents, isOfficialRole } from "@/features/sesion/users";
import type { ApiFormatoExportacion } from "@/types/api-types";
import type { EstadoVisible } from "@/features/reportes/estadoVisible";

// Filas por tanda de "Cargar N más" (Figma: 7 filas visibles). El backend no pagina: se pagina aquí.
const PAGE_SIZE = 5;

const noteStyle = "py-6 text-center text-sm text-ink-muted";

// "19. Incidente - ListaCompleta" del Figma. Lista los mismos reportes que pinta el mapa (el filtro de ReportesContext);
// las pestañas y chips son atajos sobre ese filtro, así que también cambian el mapa y "Capas y filtros".
export default function IncidentsView() {
    const { user } = useAuth();
    const { openPanel } = useCommonPanel();
    const { reportes, categories, error, filteredReportes: filtered, filters, setFilters } = useReportes();
    useGuideWelcome("incidentes", "Bienvenida guia de incidentes");
    const [visibleCount, setVisibleCount] = useState(PAGE_SIZE);

    const all = reportes ?? [];
    // Los contadores respetan el resto del filtro (categorías, oficiales y periodo), igual que la lista.
    const countWith = (statuses: EstadoVisible[]) => filterReportes(all, { ...filters, statuses }).length;
    const activeCount = countWith(TAB_STATUSES.activos);
    const resolvedCount = countWith(["Resuelto"]);
    // Se ordena antes de paginar: "Cargar más" añade siempre los siguientes más antiguos.
    const shown = masRecientes(filtered, visibleCount);
    const remaining = filtered.length - shown.length;

    // Cambiar el filtro vuelve a la primera tanda.
    const update = (changes: Partial<ReportFilters>) => { setFilters({ ...filters, ...changes }); setVisibleCount(PAGE_SIZE) };
    const selectTab = (next: Tab) => update({ statuses: TAB_STATUSES[next] });
    const toggleStatus = (status: EstadoVisible) => update({ statuses: toggled(filters.statuses, status) });
    const toggleOfficial = () => update({ onlyOfficial: !filters.onlyOfficial });
    const activeTab = tabOf(filters.statuses);

    const tabs: { key: Tab; label: string }[] = [
        { key: "activos", label: reportes ? `Activos · ${activeCount}` : "Activos" },
        { key: "todos", label: "Todos" },
    ];

    // Mismo criterio que el dock del mapa: sin botón para el analista (solo lectura) ni para el ciudadano.
    const newButton = canPublishIncidents(user?.rol_name) &&
        <Button variant="report" size="lg" icon={<LuPlus />} title="Nuevo" onClick={() => openPanel("Nuevo Incidente")} />;

    // Exporta lo que se ve en la lista. El filtro se traduce al pulsar, para que el periodo cuente desde ese momento.
    const queryExportar = () => exportQuery(filters);
    const exportar = async (formato: ApiFormatoExportacion) => {
        const query = queryExportar();
        // El botón ya está deshabilitado en este caso; sin esto, una petición sin filtro exportaría todo.
        if (!query) throw new Error("No hay incidentes con estos filtros.");
        return exportarReportes(formato, query);
    };
    // Sin resultados no hay nada que descargar. Con un área dibujada no se puede saber: la lista puede traer solo lo de
    // dentro y la exportación ignora el área, así que el botón queda activo.
    const sinResultados = !!reportes && !filters.polygon && filterReportes(all, filters).length === 0;
    const avisos = [
        filters.polygon && "El área dibujada no se aplica: se exportan también los incidentes de fuera.",
        exportaAbiertosJuntos(filters) && "Recibido y Asignado se exportan juntos.",
    ].filter(Boolean);
    const exportButton = isOfficialRole(user?.rol_name) &&
        <ExportarMenu
            exportar={exportar}
            disabled={!reportes || sinResultados || queryExportar() === null}
            tooltip={sinResultados ? "No hay incidentes con estos filtros" : "Exportar los incidentes filtrados"}
            aviso={avisos.join(" ") || undefined}
        />;

    return (
        <ColSection
            title="Incidentes"
            subtitle={reportes ? `${activeCount} activos · ${resolvedCount} resueltos` : "Cargando…"}
            headerActions={<>{exportButton}{newButton}</>}
            arrangementSubsections="toUp"
            className="min-h-0 overflow-visible"
        >
            {/* Mismo ancho fijo que "Nuevo incidente" y el detalle: con solo un mínimo, el panel (w-fit) crecía hasta
                el título más largo en vez de recortarlo con "…". */}
            <div className="flex min-h-0 w-full flex-1 flex-col gap-3.5 font-ui sm:w-[max(25rem,calc(25vw-2rem))]">
                {/* La pestaña sale de los estados del filtro (ver tabOf). */}
                <SegmentedTabs
                    format="row"
                    activeTab={tabs.findIndex(({ key }) => key === activeTab)}
                    onChange={(index) => selectTab(tabs[index].key)}
                >
                    {tabs.map(({ key, label }) => <TabItem key={key} tabTitle={label} />)}
                </SegmentedTabs>

                <div className="flex flex-wrap gap-1">
                    {/* "Resuelto" solo tiene chip en Todos: al marcarlo, la pestaña es esa (ver tabOf). */}
                    {TAB_STATUSES[activeTab].map((status) =>
                        <CategoryChip
                            key={status}
                            label={status}
                            isSelected={filters.statuses.includes(status)}
                            onPress={() => toggleStatus(status)}
                        />
                    )}
                    <CategoryChip label="Solo oficiales" isSelected={filters.onlyOfficial} onPress={toggleOfficial} />
                </div>

                {/* El scroll se extiende sobre el relleno del panel para quedar pegado a su borde derecho. Por eso
                    ColSection va con overflow-visible: con scroll propio, ese sobrante le daría una barra horizontal. */}
                <div className="-mr-3 flex min-h-0 flex-1 flex-col gap-2 overflow-y-auto p-0.5 pr-3.5 sm:-mr-4 sm:pr-4.5">
                    {error && <span className={noteStyle}>{error}</span>}
                    {!error && !reportes && <span className={noteStyle}>Cargando incidentes…</span>}
                    {reportes && filtered.length === 0 &&
                        <span className={noteStyle}>
                            {all.length === 0 ? "Todavía no hay incidentes." : "No hay incidentes con estos filtros."}
                        </span>
                    }
                    {shown.map((reporte) =>
                        <IncidentRow
                            key={reporte.id}
                            reporte={reporte}
                            incidente={categories.get(reporte.incidente_id)}
                            onClick={() => openPanel("Detalle Incidente", { reporteId: reporte.id })}
                        />
                    )}
                </div>

                {remaining > 0 &&
                    <button
                        type="button"
                        onClick={() => setVisibleCount((prev) => prev + PAGE_SIZE)}
                        className="w-full shrink-0 rounded-full bg-canvas py-2 text-sm font-semibold text-ink transition-colors hover:bg-line-soft"
                    >
                        Cargar {Math.min(PAGE_SIZE, remaining)} más
                    </button>
                }
            </div>
        </ColSection>
    );
}
