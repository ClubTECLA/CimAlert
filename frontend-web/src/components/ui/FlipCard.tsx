import { useState, type CSSProperties, type ReactNode } from "react";
import { LuRotateCw } from "react-icons/lu";
import { cn } from "@/lib/utils";
import SubSection from "@/components/layout/SubSection";

type FlipCardProps = {
    title: string;
    icon?: ReactNode;
    /** Contenido que se muestra al voltear la tarjeta. */
    children: ReactNode;
    /** Contenido breve visible en la cara frontal (opcional). */
    summary?: ReactNode;
    className?: string;
    /** Inicia volteada. */
    defaultFlipped?: boolean;
};

/**
 * Tarjeta interactiva con animación de volteo.
 * - Frente: título, ícono opcional y resumen.
 * - Reverso: información detallada (se expande según el contenido).
 * Usa grid + backface-visibility para que la altura se adapte a la cara más grande.
 */
export default function FlipCard({ title, icon, children, summary, className, defaultFlipped = false }: FlipCardProps) {
    const [flipped, setFlipped] = useState(defaultFlipped);

    return (
        <div className={cn("w-full [perspective:1200px]", className)}>
            <button
                type="button"
                onClick={() => setFlipped((v) => !v)}
                aria-pressed={flipped}
                aria-label={`${flipped ? "Ocultar" : "Ver"} información de ${title}`}
                className="w-full text-left rounded-2xl focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-brand"
            >
                <div
                    className={cn(
                        "grid w-full transition-transform duration-500 [transform-style:preserve-3d]",
                        flipped && "[transform:rotateY(180deg)]",
                    )}
                    style={{ gridTemplateAreas: '"face"' }}
                >
                    {/* Frente */}
                    <SubSection
                        format="col"
                        className={cn(
                            "gap-3 rounded-2xl border border-line bg-white p-4 shadow-sm [backface-visibility:hidden]",
                            "hover:border-line-strong",
                        )}
                        style={{ gridArea: "face" } as CSSProperties}
                    >
                        <div className="flex items-start justify-between gap-3">
                            <div className="flex items-center gap-2 min-w-0">
                                {icon && (
                                    <span className="flex size-8 shrink-0 items-center justify-center rounded-full bg-brand-subtle text-brand-text">
                                        {icon}
                                    </span>
                                )}
                                <h3 className="text-sm font-bold text-ink">{title}</h3>
                            </div>
                            <span className="flex shrink-0 items-center gap-1 rounded-full bg-subtle px-2 py-1 text-[11px] font-medium text-ink-muted">
                                <LuRotateCw className="size-3" aria-hidden />
                                Ver
                            </span>
                        </div>
                        {summary && <div className="text-sm text-ink-muted leading-relaxed">{summary}</div>}
                        {!summary && <p className="text-xs text-ink-muted">Haz clic para ver la información.</p>}
                    </SubSection>

                    {/* Reverso */}
                    <SubSection
                        format="col"
                        className={cn(
                            "gap-3 rounded-2xl border border-brand/30 bg-white p-4 shadow-sm [backface-visibility:hidden] [transform:rotateY(180deg)]",
                        )}
                        style={{ gridArea: "face" } as CSSProperties}
                    >
                        <div className="flex items-start justify-between gap-3">
                            <div className="flex items-center gap-2 min-w-0">
                                {icon && (
                                    <span className="flex size-8 shrink-0 items-center justify-center rounded-full bg-brand-subtle text-brand-text">
                                        {icon}
                                    </span>
                                )}
                                <h3 className="text-sm font-bold text-ink">{title}</h3>
                            </div>
                            <span className="flex shrink-0 items-center gap-1 rounded-full bg-brand-subtle px-2 py-1 text-[11px] font-medium text-brand-text">
                                <LuRotateCw className="size-3" aria-hidden />
                                Volver
                            </span>
                        </div>
                        <div className="text-sm text-ink-muted leading-relaxed">
                            {children}
                        </div>
                    </SubSection>
                </div>
            </button>
        </div>
    );
}
