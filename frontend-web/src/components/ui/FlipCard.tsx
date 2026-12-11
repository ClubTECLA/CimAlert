import { useState, type ReactNode } from "react";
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
    /** Inicia mostrando el contenido de atrás. */
    defaultFlipped?: boolean;
};

/**
 * Tarjeta interactiva con animación de volteo.
 * - Frente: título, ícono opcional y resumen.
 * - Reverso: información detallada (se expande según el contenido).
 * Anima con un giro en Y y cambia el contenido al llegar a la mitad, para que
 * la altura se adapte al contenido visible.
 */
export default function FlipCard({ title, icon, children, summary, className, defaultFlipped = false }: FlipCardProps) {
    const [flipped, setFlipped] = useState(defaultFlipped);
    const [phase, setPhase] = useState<"idle" | "out" | "in">("idle");

    const toggle = () => {
        if (phase !== "idle") return;
        setPhase("out");
        window.setTimeout(() => {
            setFlipped((v) => !v);
            setPhase("in");
            window.setTimeout(() => setPhase("idle"), 180);
        }, 180);
    };

    const transform =
        phase === "out" ? "[transform:rotateY(90deg)]"
        : phase === "in" ? "[transform:rotateY(0deg)]"
        : "[transform:rotateY(0deg)]";

    const showingBack = flipped;

    return (
        <div className={cn("w-full [perspective:1200px]", className)}>
            <button
                type="button"
                onClick={toggle}
                aria-pressed={flipped}
                aria-label={`${flipped ? "Ocultar" : "Ver"} información de ${title}`}
                className="w-full text-left rounded-2xl focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-brand"
            >
                <div className={cn("w-full transition-transform duration-200 ease-in-out [transform-style:preserve-3d]", transform)}>
                    <SubSection
                        format="col"
                        className={cn(
                            "gap-3 rounded-2xl border bg-white p-4 shadow-sm hover:border-line-strong",
                            showingBack ? "border-brand/30" : "border-line",
                        )}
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
                            <span className={cn(
                                "flex shrink-0 items-center gap-1 rounded-full px-2 py-1 text-[11px] font-medium",
                                showingBack ? "bg-brand-subtle text-brand-text" : "bg-subtle text-ink-muted",
                            )}>
                                <LuRotateCw className="size-3" aria-hidden />
                                {showingBack ? "Volver" : "Ver"}
                            </span>
                        </div>

                        {!showingBack ? (
                            summary ? <div className="text-sm text-ink-muted leading-relaxed">{summary}</div>
                                : <p className="text-xs text-ink-muted">Haz clic para ver la información.</p>
                        ) : (
                            <div className="text-sm text-ink-muted leading-relaxed">{children}</div>
                        )}
                    </SubSection>
                </div>
            </button>
        </div>
    );
}
