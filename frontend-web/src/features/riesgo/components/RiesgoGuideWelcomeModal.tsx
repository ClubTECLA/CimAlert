import { useState, type KeyboardEvent } from "react";
import { LuBookOpen } from "react-icons/lu";
import Button from "@/components/ui/Button";
import SubSection from "@/components/layout/SubSection";
import { useSysMessage } from "@/components/ui/SysMessageContext";
import useModals from "@/panels/useModals";
import { useCommonPanel } from "@/panels/useCommonPanel";
import { useLocalStorage } from "@/lib/useLocalStorage";
import { RIESGO_GUIDE_STORAGE_KEY } from "@/types/localStorage-types";

// Modal de bienvenida que se ofrece al abrir el panel "Riesgo".
// Si el usuario marca "No volver a mostrar", se guarda en localStorage y no vuelve a aparecer.
export default function RiesgoGuideWelcomeModal() {
    const { closeModal } = useModals();
    const { openPanel } = useCommonPanel();
    const { showMessage } = useSysMessage();
    const [, setPrefs] = useLocalStorage(RIESGO_GUIDE_STORAGE_KEY);
    const [noVolverAMostrar, setNoVolverAMostrar] = useState(false);
    const [guardando, setGuardando] = useState(false);
    const [saveError, setSaveError] = useState<string | null>(null);
    const [pendingAction, setPendingAction] = useState<"cerrar" | "visitar" | null>(null);

    const guardarPreferenciaSiAplica = (): boolean => {
        if (!noVolverAMostrar) return true;
        setGuardando(true);
        try {
            const ok = setPrefs((actual) => ({ ...actual, noMostrarGuia: true }));
            if (!ok) {
                setSaveError("No se pudo guardar la preferencia.");
                showMessage("No se pudo guardar la preferencia. Puedes reintentar o continuar sin guardar.", {
                    color: "red",
                    showTime: 5000,
                    title: "Guía de Riesgo",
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
            openPanel("Guia de riesgo");
            showMessage("Guía de Riesgo abierta.", {
                color: "green",
                showTime: 3000,
                title: "Guía de Riesgo",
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
            closeModal();
        }
    };

    return (
        <SubSection
            as="div"
            role="dialog"
            aria-modal="true"
            aria-labelledby="riesgo-guide-title"
            className="w-[min(28rem,calc(100vw-2rem))] flex-col gap-4 p-5"
            onKeyDown={handleKeyDown}
        >
            <div className="flex flex-col gap-2">
                <div className="flex items-center gap-2">
                    <LuBookOpen className="size-5 text-brand-text" aria-hidden />
                    <h2 id="riesgo-guide-title" className="text-lg font-bold text-ink">
                        ¿Conoces el panel de Riesgo?
                    </h2>
                </div>
                <p className="text-sm text-ink-muted leading-relaxed">
                    El panel <span className="font-medium text-ink">Riesgo</span> estima qué zonas de Tijuana tienen más
                    riesgo a partir de los reportes históricos, y las muestra en el mapa como calor y zonas.
                </p>
                <p className="text-sm text-ink-muted leading-relaxed">
                    ¿Te gustaría ver la <span className="font-medium text-ink">Guía de Riesgo</span> para aprender a usarlo correctamente?
                </p>
            </div>

            <label className="flex items-center gap-2 text-sm text-ink-muted select-none cursor-pointer">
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
                        <Button size="sm" variant="ghost" title="Continuar sin guardar" onClick={continuarSinGuardar} disabled={guardando}>
                            Continuar sin guardar
                        </Button>
                    </div>
                </div>
            )}

            <div className="flex flex-col-reverse sm:flex-row gap-2 justify-end">
                <Button
                    title="Ahora no"
                    disabled={guardando}
                    variant="subtle"
                    onClick={cerrar}
                >
                    Ahora no
                </Button>
                <Button
                    title="Visitar guía"
                    icon={<LuBookOpen />}
                    variant="primary"
                    disabled={guardando}
                    onClick={visitarGuia}
                >
                    Visitar guía
                </Button>
            </div>
        </SubSection>
    );
}
