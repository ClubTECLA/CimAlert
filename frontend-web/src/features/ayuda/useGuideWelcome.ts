import { useCallback, useEffect, useRef } from "react";
import useModals from "@/panels/useModals";
import { useLocalStorage } from "@/lib/useLocalStorage";
import { GUIDE_WELCOME_STORAGE_KEY, type GuideWelcomeKey } from "@/types/localStorage-types";
import type { ModalViewKey } from "@/panels/modalTypes";

/**
 * Muestra un modal de bienvenida de guía la primera vez (según localStorage).
 * Se guarda en un objeto compartido "Guias de bienvenida".
 */
export function useGuideWelcome(guideKey: GuideWelcomeKey, modal: ModalViewKey) {
    const [prefs] = useLocalStorage(GUIDE_WELCOME_STORAGE_KEY);
    const openModal = useModals().openModal;
    const attemptedRef = useRef(false);

    const dismissed = prefs[guideKey] === true;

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
