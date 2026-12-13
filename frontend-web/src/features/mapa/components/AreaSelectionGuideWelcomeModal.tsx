import { LuPentagon } from "react-icons/lu";
import GuideWelcomeModal from "@/features/ayuda/components/GuideWelcomeModal";

// Modal de bienvenida que se ofrece la primera vez que se usa "Seleccionar área".
export default function AreaSelectionGuideWelcomeModal() {
    return (
        <GuideWelcomeModal
            guideKey="areaSeleccionada"
            guidePanel="Guia de area seleccionada"
            title="¿Conoces Seleccionar área?"
            guideLabel="Guía de área seleccionada"
            icon={<LuPentagon className="size-5 text-brand-text" aria-hidden />}
            description={
                <>
                    <p>
                        <span className="font-medium text-ink">Seleccionar área</span> te permite dibujar un polígono en el mapa
                        para ver qué incidentes y centros de ayuda quedan dentro de esa zona.
                    </p>
                    <p>
                        ¿Te gustaría ver la <span className="font-medium text-ink">Guía de área seleccionada</span> para aprender a usarla?
                    </p>
                </>
            }
        />
    );
}
