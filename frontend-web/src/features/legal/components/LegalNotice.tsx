import type { ReactNode } from "react";
import { LuTriangleAlert } from "react-icons/lu";

interface LegalNoticeProps {
    titulo: string
    children: ReactNode
}

// Tarjeta de aviso de "Avisos" con la barra roja; aquí es contenido fijo, sin botón de cerrar.
export default function LegalNotice({ titulo, children }: LegalNoticeProps) {
    return (
        <aside role="note" className="relative my-4 flex gap-3.5 overflow-hidden rounded-[14px] border border-line bg-surface py-4 pl-4.5 pr-4 text-left shadow-raised">
            <span aria-hidden className="absolute inset-y-0 left-0 w-1 bg-danger" />
            <LuTriangleAlert aria-hidden className="size-5 shrink-0 text-danger" />
            <div className="flex min-w-0 flex-col gap-1">
                <p className="text-sm font-semibold text-ink">{titulo}</p>
                <p className="text-caption leading-5.5 text-ink-secondary">{children}</p>
            </div>
        </aside>
    );
}
