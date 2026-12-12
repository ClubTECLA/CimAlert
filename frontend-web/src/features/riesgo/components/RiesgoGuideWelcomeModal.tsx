import { LuBookOpen } from "react-icons/lu";
import GuideWelcomeModal from "@/features/ayuda/components/GuideWelcomeModal";

// Modal de bienvenida que se ofrece al abrir el panel "Riesgo".
export default function RiesgoGuideWelcomeModal() {
    return (
        <GuideWelcomeModal
            guideKey="riesgo"
            guidePanel="Guia de riesgo"
            title="¿Conoces el panel de Riesgo?"
            guideLabel="Guía de Riesgo"
            icon={<LuBookOpen className="size-5 text-brand-text" aria-hidden />}
            description={
                <>
                    <p>
                        El panel <span className="font-medium text-ink">Riesgo</span> estima qué zonas de Tijuana tienen más
                        riesgo a partir de los reportes históricos, y las muestra en el mapa como calor y zonas.
                    </p>
                    <p>
                        ¿Te gustaría ver la <span className="font-medium text-ink">Guía de Riesgo</span> para aprender a usarlo correctamente?
                    </p>
                </>
            }
        />
    );
}
