import type { ReactNode } from "react";
import type { ApiReporteResumen } from "@/types/api-types";
import { estadoVisible, type EstadoVisible } from "@/features/reportes/estadoVisible";

// "Web/Etiqueta" del Figma: píldora con tono y, opcionalmente, un punto del mismo color.
const tones = {
    neutral: "bg-canvas text-ink-secondary",
    info: "bg-brand-subtle text-brand-text",
    success: "bg-success-subtle text-success",
    warning: "bg-warning-subtle text-warning",
    danger: "bg-danger-subtle text-danger",
} as const satisfies Record<string, string>;

export type BadgeTone = keyof typeof tones;

interface BadgeProps {
    children: ReactNode
    tone?: BadgeTone
    dot?: boolean
}

export function Badge({ children, tone = "neutral", dot = false }: BadgeProps) {
    return (
        <span className={`flex shrink-0 items-center gap-1.5 whitespace-nowrap rounded-full px-3 py-1.25 text-xs font-semibold ${tones[tone]}`}>
            {dot && <span className="size-1.5 rounded-full bg-current" aria-hidden />}
            {children}
        </span>
    );
}

// Tono de cada estado del reporte. Mismos nombres y tonos que la app móvil (`estadoStyles` en perfilTokens.ts).
const statusTones: Record<EstadoVisible, BadgeTone> = { Recibido: "neutral", Asignado: "warning", Resuelto: "info" };

/** Estado visible del reporte; nada si está descartado. */
export function StatusBadge({ reporte }: { reporte: Pick<ApiReporteResumen, "estado_actual" | "dependencia_id"> }) {
    const estado = estadoVisible(reporte);
    return estado && <Badge tone={statusTones[estado]} dot>{estado}</Badge>;
}
