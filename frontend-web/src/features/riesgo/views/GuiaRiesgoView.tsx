import { LuAlertTriangle, LuBarChart2, LuMap, LuDownload, LuDatabase, LuInfo, LuShieldAlert } from "react-icons/lu";
import ColSection from "@/components/layout/ColSection";
import SubSection from "@/components/layout/SubSection";
import { formatCount } from "../riesgo";

const sectionTitleStyle = "text-xs font-semibold tracking-[0.72px] text-ink-muted";
const noteStyle = "py-4 text-center text-sm text-ink-muted";

// Guía de uso del panel "Riesgo". Se abre desde "Mi perfil → Ayudas y guías → Guía de riesgo".
export default function GuiaRiesgoView() {
    return (
        <ColSection
            arrangementSubsections="toDown"
            title="Guía de Riesgo"
            subtitle="Cómo usar correctamente el panel de Riesgo"
            footerElement="CimAlert · consola v1.0 · sep 2026"
        >
            {/* 1. Qué es */}
            <SubSection format="col" className="gap-3">
                <h3 className={sectionTitleStyle}>1. ¿Qué es el panel Riesgo?</h3>
                <p className="text-sm text-ink leading-relaxed">
                    El panel <span className="font-medium">Riesgo</span> estima qué zonas de Tijuana tienen más
                    riesgo a partir de los <span className="font-medium">reportes históricos</span>. Es una ayuda para
                    priorizar atención y ver tendencias de incidentes por categoría.
                </p>
                <p className="text-sm text-ink leading-relaxed">
                    Los datos provienen de reportes pasados a histórico por roles oficiales, o de archivos que tú mismo
                    importas en la sección <span className="font-medium">Datasets históricos</span>.
                </p>
            </SubSection>

            {/* 2. Quién puede verlo */}
            <SubSection format="col" className="gap-3">
                <h3 className={sectionTitleStyle}>2. Quién puede verlo</h3>
                <p className="text-sm text-ink leading-relaxed">
                    Solo los roles oficiales del equipo pueden abrir el panel Riesgo y ver sus datos. El rol{" "}
                    <span className="font-medium">ciudadano</span> no tiene acceso.
                </p>
            </SubSection>

            {/* 3. Qué se ve */}
            <SubSection format="col" className="gap-3">
                <h3 className={sectionTitleStyle}>3. Qué verás al abrirlo</h3>

                <div className="flex gap-2.5 p-0.5">
                    <div className="flex-1 rounded-[20px] bg-white px-3.5 py-3 shadow-raised">
                        <span className="text-2xl font-bold text-danger">—</span>
                        <span className="text-xs font-medium text-ink-muted">Zonas alto riesgo</span>
                    </div>
                    <div className="flex-1 rounded-[20px] bg-white px-3.5 py-3 shadow-raised">
                        <span className="text-2xl font-bold text-ink">—</span>
                        <span className="text-xs font-medium text-ink-muted">Reportes históricos</span>
                    </div>
                </div>
                <p className="text-xs text-ink-muted">
                    Las cifras se actualizan cuando se agregan nuevos reportes históricos.
                </p>

                <h4 className={sectionTitleStyle}><LuBarChart2 className="mr-1.5 size-4" aria-hidden /> Pestañas</h4>
                <div className="grid grid-cols-1 sm:grid-cols-2 gap-2 text-sm">
                    <div className="flex gap-2 items-start">
                        <span className="shrink-0 text-ink-muted">Zonas</span>
                        <span className="min-w-0 text-ink">Lista de "Zonas con mayor riesgo" ordenadas por índice. Cada fila muestra su posición, nombre, barra del índice, puntuación, nivel (Alto/Medio/Bajo) y cuántos reportes la forman. Al hacer clic en una zona, el mapa la centra.</span>
                    </div>
                    <div className="flex gap-2 items-start">
                        <span className="shrink-0 text-ink-muted">Histórico</span>
                        <span className="min-w-0 text-ink">Lista de "Colonias con más incidentes" con el mismo formato de fila. Sirve para ver qué colonias concentran más reportes históricos.</span>
                    </div>
                </div>

                <h4 className={`${sectionTitleStyle} mt-4`}><LuBarChart2 className="mr-1.5 size-4" aria-hidden /> Incidentes por categoría</h4>
                <p className="text-sm text-ink leading-relaxed">
                    Barras horizontales ordenadas de mayor a menor. Cada barra muestra el nombre y color de la categoría,
                    su longitud proporcional a la más grande y el conteo (miles con espacio fino, ej.{" "}
                    <span className="font-mono">{formatCount(1842)}</span>).
                </p>
            </SubSection>

            {/* 4. Mapa */}
            <SubSection format="col" className="gap-3">
                <h3 className={sectionTitleStyle}>4. Mapa de calor y zonas</h3>
                <p className="text-sm text-ink leading-relaxed">
                    Mientras el panel está abierto, el mapa dibuja:
                </p>
                <ul className="list-disc list-inside text-sm text-ink space-y-1">
                    <li><span className="font-medium">Mapa de calor:</span> densidad de reportes históricos en el área visible. De más claro a más rojo, mayor concentración.</li>
                    <li><span className="font-medium">Zonas de riesgo:</span> círculos punteados del color de su nivel (Alto rojo, Medio ámbar, Bajo gris). Cada uno tiene su nombre y puntuación.</li>
                </ul>
                <p className="text-sm text-ink leading-relaxed">
                    Al mover el mapa se pide el calor del área nueva (con una pequeña espera para no saturar). Al elegir una zona en la lista o en el mapa, esta se centra en la vista.
                </p>
            </SubSection>

            {/* 5. Modo mapa */}
            <SubSection format="col" className="gap-3">
                <h3 className={sectionTitleStyle}>5. Modo mapa (teléfono)</h3>
                <p className="text-sm text-ink leading-relaxed">
                    En teléfono el panel cubre todo el mapa, así que existe el <span className="font-medium">modo mapa</span>:
                </p>
                <ul className="list-disc list-inside text-sm text-ink space-y-1">
                    <li>Pulsa <span className="font-medium">"Ver en el mapa"</span> desde el panel Riesgo: el panel se cierra y el riesgo sigue visible sobre el mapa completo.</li>
                    <li>Aparece una píldora flotante "Mapa de riesgo" con la leyenda de densidad y dos botones: <span className="font-medium">Ver panel</span> para volver, y <span className="font-medium">Salir del mapa de riesgo</span> para terminar.</li>
                    <li>Abrir cualquier otro panel termina el modo mapa automáticamente.</li>
                </ul>
            </SubSection>

            {/* 6. Exportar */}
            <SubSection format="col" className="gap-3">
                <h3 className={sectionTitleStyle}>6. Exportar el histórico</h3>
                <p className="text-sm text-ink leading-relaxed">
                    Desde el encabezado del panel Riesgo pulsa <span className="font-medium">Exportar</span> y elige{" "}
                    <span className="font-medium">CSV (Excel, UTF-8)</span> o <span className="font-medium">XLSX</span>.
                </p>
                <ul className="list-disc list-inside text-sm text-ink space-y-1">
                    <li>Se descargan todos los reportes históricos (sin filtros en el panel).</li>
                    <li>El archivo usa las mismas columnas del formato de importación, por lo que se puede exportar y volver a importar sin perder datos.</li>
                    <li>El nombre del archivo lo pone el servidor.</li>
                </ul>
            </SubSection>

            {/* 7. Importar datasets */}
            <SubSection format="col" className="gap-3">
                <h3 className={sectionTitleStyle}>7. Importar un dataset (archivo de reportes históricos)</h3>
                <p className="text-sm text-ink leading-relaxed">
                    En <span className="font-medium">Datasets históricos</span> puedes subir un archivo para convertir cada fila en un reporte histórico que cuenta para el riesgo.
                </p>

                <h4 className={sectionTitleStyle}>Archivos aceptados</h4>
                <p className="text-sm text-ink leading-relaxed">
                    <span className="font-medium">.xlsx o .csv</span> (máximo <span className="font-mono">1 MiB</span> y <span className="font-mono">50 000 filas</span>). Arrastra el archivo al área de subida o haz clic para elegirlo.
                </p>

                <h4 className={sectionTitleStyle}>Columnas del archivo</h4>
                <p className="text-sm text-ink leading-relaxed">
                    La primera fila debe ser el encabezado con los nombres exactos de las columnas. Las obligatorias son:
                </p>
                <table className="w-full text-left text-xs text-ink divide-y divide-line-soft">
                    <thead className="bg-subtle text-ink-muted">
                        <tr>
                            <th className="px-2 py-1.5 font-semibold w-1/3">Columna</th>
                            <th className="px-2 py-1.5 font-semibold w-1/3">¿Obligatoria?</th>
                            <th className="px-2 py-1.5 font-semibold w-1/3">Descripción</th>
                        </tr>
                    </thead>
                    <tbody className="divide-y divide-line-soft">
                        <tr>
                            <td className="px-2 py-1.5 font-mono">Latitud</td>
                            <td className="px-2 py-1.5">Sí</td>
                            <td className="px-2 py-1.5">Latitud del reporte.</td>
                        </tr>
                        <tr>
                            <td className="px-2 py-1.5 font-mono">Longitud</td>
                            <td className="px-2 py-1.5">Sí</td>
                            <td className="px-2 py-1.5">Longitud del reporte.</td>
                        </tr>
                        <tr>
                            <td className="px-2 py-1.5 font-mono">Mes/año del Incidente</td>
                            <td className="px-2 py-1.5">Sí</td>
                            <td className="px-2 py-1.5">Fecha del incidente (AAAA-MM, MM/AAAA o DD/MM/AAAA).</td>
                        </tr>
                        <tr>
                            <td className="px-2 py-1.5 font-mono">Categoria</td>
                            <td className="px-2 py-1.5">Sí</td>
                            <td className="px-2 py-1.5">Nombre de la categoría de incidente.</td>
                        </tr>
                        <tr>
                            <td className="px-2 py-1.5 font-mono">Colonia</td>
                            <td className="px-2 py-1.5">No</td>
                            <td className="px-2 py-1.5">Colonia de la dirección del reporte.</td>
                        </tr>
                        <tr>
                            <td className="px-2 py-1.5 font-mono">Personas afectadas (total)</td>
                            <td className="px-2 py-1.5">No</td>
                            <td className="px-2 py-1.5">Número de personas afectadas.</td>
                        </tr>
                        <tr>
                            <td className="px-2 py-1.5 font-mono">Fallecidos</td>
                            <td className="px-2 py-1.5">No</td>
                            <td className="px-2 py-1.5">Número de fallecidos.</td>
                        </tr>
                    </tbody>
                </table>
                <p className="text-xs text-ink-muted mt-1">
                    Las columnas opcionales se pueden omitir. Si faltan columnas obligatorias, el archivo no se importa.
                </p>

                <h4 className={sectionTitleStyle} mt={4}>¿Qué pasa al importar?</h4>
                <ul className="list-disc list-inside text-sm text-ink space-y-1">
                    <li>Cada fila válida se guarda como un reporte histórico.</li>
                    <li>Si alguna fila tiene un error, <span className="font-medium">no se guarda nada</span> y se muestra una lista con las filas y columnas afectadas para que corrijas el archivo y lo subas de nuevo.</li>
                    <li>Cada archivo se identifica por su huella (sha256). Si ya se importó, se avisa de que es un duplicado.</li>
                    <li>Puedes borrar un dataset en cualquier momento: se eliminan todos sus reportes históricos y dejan de contar en el mapa y las zonas.</li>
                </ul>
            </SubSection>

            {/* 8. Nota importante */}
            <SubSection format="col" className="gap-3 border-all border-line bg-brand-subtle p-4 rounded-2xl">
                <div className="flex gap-2 items-start">
                    <LuAlertTriangle className="mt-0.5 size-4 text-brand-text shrink-0" aria-hidden />
                    <span className="text-sm text-brand-text leading-relaxed">
                        <span className="font-semibold">Importante:</span> el riesgo es una{" "}
                        <span className="font-medium">estimación del sistema</span>, no un incidente confirmado. Las zonas salen de los
                        reportes históricos cercanos entre sí. Un reporte cuenta para el riesgo cuando un rol oficial lo pasa a
                        histórico desde su detalle, o cuando se importa un dataset.
                    </span>
                </div>
            </SubSection>
        </ColSection>
    );
}
