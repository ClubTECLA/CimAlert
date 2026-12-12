import { useGuideWelcome } from "@/features/ayuda/useGuideWelcome";

/**
 * Ofrece visitar la Guía de Riesgo la primera vez que el usuario abre el panel "Riesgo".
 * La preferencia se guarda en el objeto compartido de guías (localStorage).
 */
export function useRiesgoGuideWelcome() {
    return useGuideWelcome("riesgo", "Bienvenida guia de riesgo");
}
