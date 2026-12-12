import { LuTriangleAlert } from "react-icons/lu";
import GuideWelcomeModal from "@/features/ayuda/components/GuideWelcomeModal";

export default function IncidentesGuideWelcomeModal() {
    return (
        <GuideWelcomeModal
            guideKey="incidentes"
            guidePanel="Guia de incidentes"
            title="¿Conoces la sección de Incidentes?"
            guideLabel="Guía de Incidentes"
            icon={<LuTriangleAlert className="size-5 text-brand-text" aria-hidden />}
            description={
                <>
                    <p>
                        En <span className="font-medium text-ink">Incidentes</span> puedes consultar reportes, ver su detalle,
                        filtrar por estado/categoría y (según tu rol) crear o actualizar incidentes.
                    </p>
                    <p>
                        ¿Quieres ver la <span className="font-medium text-ink">Guía de Incidentes</span> para conocer cómo usar esta sección?
                    </p>
                </>
            }
        />
    );
}
