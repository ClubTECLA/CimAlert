import { useEffect } from "react";
import { useModals } from "@/panels/useModals";
import { useLocalStorage } from "@/lib/useLocalStorage";
import { RIESGO_GUIDE_STORAGE_KEY } from "@/types/localStorage-types";

/**
 * Ofrece visitar la Guía de Riesgo la primera vez que el usuario abre el panel
 * "Riesgo" en el navegador. El valor se guarda en localStorage con la clave
 * "Guia de riesgo" y, una vez el usuario elige "No volver a mostrar", el modal
 * deja de aparecer al abrir el panel.
 */
export function useRiesgoGuideWelcome() {
    const [prefs, setPrefs] = useLocalStorage(RIESGO_GUIDE_STORAGE_KEY);
    const { openModal } = useModals();

    // Solo al montar el panel Riesgo: si aún no se ha descartado, se ofrece la guía.
    useEffect(() => {
        if (!prefs.noMostrarGuia) {
            openModal("Bienvenida guia de riesgo");
        }
    }, []);

    const aceptarVisitarGuia = () => {
        // Ya se le ofreció la guía y el usuario fue a verla: no molestar más.
        setPrefs((actual) => ({ ...actual, noMostrarGuia: true }));
    };

    const noMostrarMas = () => {
        setPrefs((actual) => ({ ...actual, noMostrarGuia: true }));
    };

    return {
        noMostrarGuia: prefs.noMostrarGuia,
        aceptarVisitarGuia,
        noMostrarMas,
    };
}
