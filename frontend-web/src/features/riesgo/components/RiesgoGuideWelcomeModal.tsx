import { useState } from "react";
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

    const guardarPreferenciaSiAplica = () => {
        if (!noVolverAMostrar) return;
        setGuardando(true);
        try {
            setPrefs((actual) => ({ ...actual, noMostrarGuia: true }));
        } finally {
            setGuardando(false);
        }
    };

    const cerrar = () => {
        guardarPreferenciaSiAplica();
        closeModal();
    };

    const visitarGuia = () => {
        guardarPreferenciaSiAplica();
        closeModal();
        openPanel("Guia de riesgo");
        showMessage("Guía de Riesgo abierta.", {
            color: "green",
            showTime: 3000,
            title: "Guía de Riesgo",
            type: "float",
        });
    };

    return (
        <SubSection
            as="div"
            role="dialog"
            aria-modal="true"
            aria-labelledby="riesgo-guide-title"
            className="w-[min(28rem,calc(100vw-2rem))] flex-col gap-4 p-5"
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
                    onChange={(e) => setNoVolverAMostrar(e.target.checked)}
                    className="size-4 rounded border-line accent-brand"
                />
                No volver a mostrar este mensaje
            </label>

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
