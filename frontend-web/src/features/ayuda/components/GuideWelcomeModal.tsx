import { useState, type KeyboardEvent, type ReactNode } from "react";
import { LuBookOpen } from "react-icons/lu";
import Button from "@/components/ui/Button";
import SubSection from "@/components/layout/SubSection";
import { useSysMessage } from "@/components/ui/SysMessageContext";
import useModals from "@/panels/useModals";
import { useCommonPanel } from "@/panels/useCommonPanel";
import { useLocalStorage } from "@/lib/useLocalStorage";
import { GUIDE_WELCOME_STORAGE_KEY, type GuideWelcomeKey } from "@/types/localStorage-types";
import type { PanelViewKey } from "@/panels/panelTypes";

export type GuideWelcomeModalProps = {
    guideKey: GuideWelcomeKey;
    guidePanel: PanelViewKey;
    title: string;
    description: ReactNode;
    /** Etiqueta corta para mensajes/botón. Por defecto "guía". */
    guideLabel?: string;
    icon?: ReactNode;
};

// Modal reutilizable para ofrecer una guía la primera vez que se usa una función/panel.
// Si el usuario marca "No volver a mostrar", se guarda en localStorage (objeto compartido de guías).
export default function GuideWelcomeModal({
    guideKey,
    guidePanel,
    title,
    description,
    guideLabel = "guía",
    icon = <LuBookOpen className="size-5 text-brand-text" aria-hidden />,
}: GuideWelcomeModalProps) {
    const { closeModal } = useModals();
    const { openPanel } = useCommonPanel();
    const { showMessage } = useSysMessage();
    const [, setPrefs] = useLocalStorage(GUIDE_WELCOME_STORAGE_KEY);
    const [noVolverAMostrar, setNoVolverAMostrar] = useState(false);
    const [guardando, setGuardando] = useState(false);
    const [saveError, setSaveError] = useState<string | null>(null);
    const [pendingAction, setPendingAction] = useState<"cerrar" | "visitar" | null>(null);

    const guardarPreferenciaSiAplica = (): boolean => {
        if (!noVolverAMostrar) return true;
        setGuardando(true);
        try {
            const ok = setPrefs((actual) => ({ ...actual, [guideKey]: true }));
            if (!ok) {
                setSaveError("No se pudo guardar la preferencia.");
                showMessage("No se pudo guardar la preferencia. Puedes reintentar o continuar sin guardar.", {
                    color: "red",
                    showTime: 5000,
                    title,
                    type: "float",
                });
            }
            return ok;
        } finally {
            setGuardando(false);
        }
    };

    const ejecutarAccion = (action: "cerrar" | "visitar") => {
        if (action === "visitar") {
            closeModal();
            openPanel(guidePanel);
            showMessage(`${guideLabel} abierta.`, {
                color: "green",
                showTime: 3000,
                title,
                type: "float",
            });
            return;
        }
        closeModal();
    };

    const intentarAccion = (action: "cerrar" | "visitar") => {
        setPendingAction(action);
        if (!guardarPreferenciaSiAplica()) return;
        setSaveError(null);
        setPendingAction(null);
        ejecutarAccion(action);
    };

    const continuarSinGuardar = () => {
        const action = pendingAction ?? "cerrar";
        setSaveError(null);
        setPendingAction(null);
        ejecutarAccion(action);
    };

    const cerrar = () => intentarAccion("cerrar");
    const visitarGuia = () => intentarAccion("visitar");

    const handleKeyDown = (e: KeyboardEvent<HTMLDivElement>) => {
        if (e.key === "Escape") {
            e.preventDefault();
            cerrar();
        }
    };

    return (
        <SubSection
            as="div"
            role="dialog"
            aria-modal="true"
            aria-labelledby={`guide-welcome-${guideKey}`}
            className="w-[min(28rem,calc(100vw-2rem))] flex-col gap-4 p-5"
            onKeyDown={handleKeyDown}
        >
            <div className="flex flex-col gap-2">
                <div className="flex items-center gap-2">
                    {icon}
                    <h2 id={`guide-welcome-${guideKey}`} className="text-lg font-bold text-ink">
                        {title}
                    </h2>
                </div>
                <div className="flex flex-col gap-2 text-sm text-ink-muted leading-relaxed">
                    {description}
                </div>
            </div>

            <label className="flex cursor-pointer select-none items-center gap-2 text-sm text-ink-muted">
                <input
                    type="checkbox"
                    checked={noVolverAMostrar}
                    onChange={(e) => {
                        setNoVolverAMostrar(e.target.checked);
                        if (saveError) setSaveError(null);
                    }}
                    className="size-4 rounded border-line accent-brand"
                />
                No volver a mostrar este mensaje
            </label>

            {saveError && (
                <div className="rounded-xl border border-danger/30 bg-danger-subtle px-3 py-2 text-sm text-danger" role="alert">
                    <p>{saveError}</p>
                    <div className="mt-2 flex flex-wrap gap-2">
                        <Button size="sm" variant="subtle" title="Reintentar" onClick={() => intentarAccion(pendingAction ?? "cerrar")} disabled={guardando}>
                            Reintentar
                        </Button>
                        <Button size="sm" variant='subtle' title="Continuar sin guardar" onClick={continuarSinGuardar} disabled={guardando}>
                            Continuar sin guardar
                        </Button>
                    </div>
                </div>
            )}

            <div className="flex flex-col-reverse justify-end gap-2 sm:flex-row">
                <Button title="Ahora no" disabled={guardando} variant="subtle" onClick={cerrar}>
                    Ahora no
                </Button>
                <Button title="Visitar guía" icon={<LuBookOpen />} variant="primary" disabled={guardando} onClick={visitarGuia}>
                    Visitar guía
                </Button>
            </div>
        </SubSection>
    );
}
