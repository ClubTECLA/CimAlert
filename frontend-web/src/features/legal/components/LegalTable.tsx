import type { ReactNode } from "react";

interface LegalTableProps {
    /** Texto accesible de la tabla (solo para lectores de pantalla). */
    caption: string
    /** Cabecera, incluida la de la primera columna. Sin ella, la tabla es de pares etiqueta / valor. */
    columnas?: string[]
    /** Cada fila: su etiqueta (primera columna) y sus valores. */
    filas: [ReactNode, ...ReactNode[]][]
}

const cell = "px-4 py-2 text-left align-top";

// Diseño de toda tabla de las páginas legales. En teléfono cada fila se apila (etiqueta arriba, valores debajo) para no
// tener scroll horizontal; los valores llevan entonces el nombre de su columna.
export default function LegalTable({ caption, columnas, filas }: LegalTableProps) {
    const labelWidth = (columnas?.length ?? 2) > 2 ? "sm:w-1/4" : "sm:w-[38%]";

    return (
        <div className="my-4 overflow-hidden rounded-2xl border border-line">
            <table className="w-full border-collapse text-caption text-ink max-sm:block">
                <caption className="sr-only">{caption}</caption>
                {columnas &&
                    <thead className="max-sm:sr-only">
                        <tr className="border-b border-line">
                            {columnas.map((columna) =>
                                <th key={columna} scope="col" className={`${cell} bg-subtle font-bold`}>{columna}</th>
                            )}
                        </tr>
                    </thead>
                }
                <tbody className="max-sm:block">
                    {filas.map(([etiqueta, ...valores], fila) =>
                        <tr key={fila} className="border-t border-line first:border-t-0 max-sm:block">
                            <th scope="row" className={`${cell} ${labelWidth} bg-subtle font-bold max-sm:block`}>{etiqueta}</th>
                            {valores.map((valor, i) =>
                                <td key={i} className={`${cell} wrap-anywhere bg-surface max-sm:block`}>
                                    {columnas && <span className="mb-0.5 block font-semibold text-ink-muted sm:hidden">{columnas[i + 1]}</span>}
                                    {valor}
                                </td>
                            )}
                        </tr>
                    )}
                </tbody>
            </table>
        </div>
    );
}
