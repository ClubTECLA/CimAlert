import { useCallback, useMemo, useState, type ReactNode } from "react";
import { validateChildren } from "@/lib/validateChildren";
import {
    backPanel as navigateBack,
    closePanel as resetPanel,
    createPanelRouterState,
    hasPreviousPanel,
    openPanel as navigateToPanel,
} from "./panelRouter";
import { CommonPanelContext } from "./CommonPanelContext.ts";
import { createLeaveGuardCoordinator, type LeaveGuard } from "./leaveGuard";
import type { OpenPanel, PanelEntry } from "./panelTypes";
import { useAuth } from "@/features/sesion/useAuth";
import { puedeAbrirPanel } from "@/lib/panel-roles";

export function CommonPanelProvider({ children }: { children: ReactNode }) {
    validateChildren(children, "CommonPanelProvider");

    const { user } = useAuth();
    const [routerState, setRouterState] = useState(createPanelRouterState);
    // Guard de salida que registra la vista con borrador. Todas las navegaciones pasan por él, vengan de openPanel,
    // de backView, de closePanel o de una acción como cerrar sesión que envuelva requestLeave.
    const leaveGuard = useMemo(() => createLeaveGuardCoordinator(), []);

    const registerLeaveGuard = useCallback((guard: LeaveGuard | null) => {
        leaveGuard.register(guard);
    }, [leaveGuard]);

    const requestLeave = useCallback((action: () => void) => {
        leaveGuard.request(action);
    }, [leaveGuard]);

    // El Provider adapta la API pública al router puro; las decisiones de historial viven en panelRouter.
    // Identidad estable: AuthPage y otros efectos usan closePanel como dependencia; una identidad nueva en cada render
    // provoca resuscripciones y, si el efecto cierra el panel, un bucle de actualizaciones. requestLeave también es
    // estable porque el coordinador se crea una sola vez con useMemo.
    const openPanel: OpenPanel = useCallback((view, ...args) => {
        // Segunda defensa: si el usuario no tiene el rol autorizado para la vista,
        // se abre el aviso de "Acceso Denegado" en lugar de la vista solicitada.
        if (view !== "Acceso Denegado" && !puedeAbrirPanel(view, user)) {
            const deniedEntry = { view: "Acceso Denegado", props: {} } as PanelEntry;
            return requestLeave(() =>
                setRouterState((state) => navigateToPanel(state, deniedEntry, { replace: true })),
            );
        }
        const [props, options] = args;
        const entry = { view, props: props ?? {} } as PanelEntry;
        requestLeave(() => setRouterState((state) => navigateToPanel(state, entry, options)));
    }, [requestLeave, user]);

    const backView = useCallback(() => requestLeave(() => setRouterState((state) => navigateBack(state))), [requestLeave]);
    const closePanel = useCallback(() => requestLeave(() => setRouterState((state) => resetPanel(state))), [requestLeave]);

    return (
        <CommonPanelContext.Provider
            value={{
                currentPanelView: routerState.current?.view ?? null,
                currentPanel: routerState.current,
                openPanel,
                backView,
                hasPrevView: hasPreviousPanel(routerState),
                closePanel,
                registerLeaveGuard,
                requestLeave,
            }}
        >
            {/* El chrome se monta en main.tsx (PanelChromeMount), dentro de todos los providers de vistas. */}
            {children}
        </CommonPanelContext.Provider>
    );
}
