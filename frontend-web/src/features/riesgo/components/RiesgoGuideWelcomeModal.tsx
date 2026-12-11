import { useState } from "react";
import { LuGuide, LuX } from "react-icons/lu";
import Button from "@/components/ui/Button";
import SubSection from "@/components/layout/SubSection";
import { useSysMessage } from "@/components/ui/SysMessageContext";
import useModals from "@/panels/useModals";
import { useCommonPanel } from "@/panels/useCommonPanel";
import { useLocalStorage } from "@/lib/useLocalStorage";
import { RIESGO_GUIDE_STORAGE_KEY } from "@/types/localStorage-types";
import { formatCount } from "../riesgo";

// Modal de bienvenida que se ofrece la primera vez que se abre el panel "Riesgo".
// Pregunta si el usuario quiere visitar la guía de uso y deja la opción de no
// volver a mostrarlo, guardando la decisión en localStorage.
export default function RiesgoGuideWelcomeModal() {
    const { closeModal } = useModals();
    const { openPanel } = useCommonPanel();
    const { showMessage } = useSysMessage();
    const [prefs, setPrefs] = useLocalStorage(RIESGO_GUIDE_STORAGE_KEY);
    const [guardando, setGuardando] = useState(false);

    const marcarYCerrar = async (visitarGuia: boolean) => {
        setGuardando(true);
        try {
            await setPrefs((actual) => ({ ...actual, noMostrarGuia: true }));
            if (visitarGuia) {
                closeModal();
                openPanel("Guia de riesgo");
                showMessage("Guía de Riesgo abierta.", {
                    color: "green",
                    showTime: 3000,
                    title: "Guía de Riesgo",
                    type: "float",
                });
            } else {
                closeModal();
            }
        } finally {
            setGuardando(false);
        }
    };

    return (
        <SubSection
            as="div"
            role="alertdialog"
            aria-modal="true"
            aria-labelledby="riesgo-guide-title"
            className="w-[min(26rem,calc(100vw-2rem))] flex-col gap-4 p-5"
        >
            <div className="flex flex-col gap-2">
                <div className="flex items-center gap-2">
                    <LuGuide className="size-5 text-brand-text" aria-hidden />
                    <h2 id="riesgo-guide-title" className="text-lg font-bold text-ink">
                        ¿Conoces el panel de Riesgo?
                    </h2>
                </div>
                <p className="text-sm text-ink-muted leading-relaxed">
                    El panel <span className="font-medium">Riesgo</span> estima qué zonas de Tijuana tienen más
                    riesgo a partir de los reportes históricos, y las muestra en el mapa como calor y zonas. Sirve
                    para priorizar atención y ver tendencias de incidentes por categoría.
                </p>
                <p className="text-sm text-ink-muted leading-relaxed">
                    ¿Te gustaría ver la{" "}
                    <span className="font-medium">Guía de Riesgo</span> para aprender a usarlo correctamente?
                </p>
            </div>

            <div className="flex flex-col sm:flex-row gap-2 justify-end">
                <Button
                    title="Ahora no"
                    disabled={guardando}
                    variant="subtle"
                    onClick={() => closeModal()}
                >
                    Ahora no
                </Button>
                <Button
                    title={guardando ? "Guardando…" : "No volver a mostrar"}
                    icon={<LuX />}
                    variant="subtle"
                    disabled={guardando}
                    onClick={() => void marcarYCerrar(false)}
                >
                    No volver a mostrar
                </Button>
                <Button
                    title={guardando ? "Abriendo guía…" : "Visitar guía"}
                    icon={<LuGuide />}
                    variant="primary"
                    disabled={guardando}
                    onClick={() => void marcarYCerrar(true)}
                >
                    Visitar guía
                </Button>
            </div>
        </SubSection>
    );
}
