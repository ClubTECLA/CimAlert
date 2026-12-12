import { LuTent } from "react-icons/lu";
import GuideWelcomeModal from "@/features/ayuda/components/GuideWelcomeModal";

export default function CentrosGuideWelcomeModal() {
    return (
        <GuideWelcomeModal
            guideKey="centros"
            guidePanel="Guia de centros"
            title="¿Conoces la sección de Centros?"
            guideLabel="Guía de Centros"
            icon={<LuTent className="size-5 text-brand-text" aria-hidden />}
            description={
                <>
                    <p>
                        En <span className="font-medium text-ink">Centros de ayuda</span> puedes consultar refugios y otros centros,
                        ver su disponibilidad y ubicación, y (si eres admin) registrar nuevos centros.
                    </p>
                    <p>
                        ¿Quieres ver la <span className="font-medium text-ink">Guía de Centros</span> para aprender a usar esta sección?
                    </p>
                </>
            }
        />
    );
}
