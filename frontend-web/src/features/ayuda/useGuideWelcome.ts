import { useCallback, useEffect, useRef } from "react";
import useModals from "@/panels/useModals";
import { useLocalStorage } from "@/lib/useLocalStorage";
import { GUIDE_WELCOME_STORAGE_KEY, type GuideWelcomeKey } from "@/types/localStorage-types";
import type { ModalViewKey } from "@/panels/modalTypes";

const LEGACY_RIESGO_GUIDE_KEY = "Guia de riesgo";

/**
 * Muestra un modal de bienvenida de guía la primera vez (según localStorage).
 * Se guarda en un objeto compartido "Guias de bienvenida".
 */
export function useGuideWelcome(guideKey: GuideWelcomeKey, modal: ModalViewKey) {
    const [prefs, setPrefs] = useLocalStorage(GUIDE_WELCOME_STORAGE_KEY);
    const openModal = useModals().openModal;
    const attemptedRef = useRef(false);
    const migratedRef = useRef(false);

    // Migra preferencia legacy de Riesgo ("Guia de riesgo" -> "Guias de bienvenida".riesgo).
    useEffect(() => {
        if (migratedRef.current || guideKey !== "riesgo" || prefs.riesgo) return;
        migratedRef.current = true;
        try {
            const raw = localStorage.getItem(LEGACY_RIESGO_GUIDE_KEY);
            if (!raw) return;
            const legacy = JSON.parse(raw) as { noMostrarGuia?: boolean } | null;
            if (legacy?.noMostrarGuia === true) {
                setPrefs((actual) => ({ ...actual, riesgo: true }));
            }
        } catch {
            // Ignora datos legacy inválidos.
        }
    }, [guideKey, prefs.riesgo, setPrefs]);

    let legacyDismissed = false;
    if (guideKey === "riesgo" && !prefs.riesgo) {
        try {
            const raw = localStorage.getItem(LEGACY_RIESGO_GUIDE_KEY);
            legacyDismissed = raw ? (JSON.parse(raw) as { noMostrarGuia?: boolean } | null)?.noMostrarGuia === true : false;
        } catch {
            legacyDismissed = false;
        }
    }
    const dismissed = prefs[guideKey] === true || legacyDismissed;

    useEffect(() => {
        if (attemptedRef.current || dismissed) return;
        attemptedRef.current = true;
        openModal(modal, undefined, { fullFocus: true });
    }, [dismissed, modal, openModal]);

    const showIfNeeded = useCallback(() => {
        if (prefs[guideKey] === true) return false;
        openModal(modal, undefined, { fullFocus: true });
        return true;
    }, [guideKey, modal, openModal, prefs]);

    return { dismissed, showIfNeeded };
}
