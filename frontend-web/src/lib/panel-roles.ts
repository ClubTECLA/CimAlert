import type { PanelViewKey } from "@/panels/panelTypes"
import type { SessionUser } from "@/types/api-types"
import { isOfficialRole } from "@/features/sesion/users"

/**
 * Política de acceso por vista de panel.
 * - "public": sin restricciones (p. ej. el propio aviso de acceso denegado).
 * - "authenticated": cualquier usuario con sesión iniciada.
 * - "official": rol distinto de ciudadano (misma regla que el backend).
 * - "admin": solo el rol administrador.
 */
export type PanelRolePolicy = "public" | "authenticated" | "official" | "admin"

const PANEL_ROLES: Record<PanelViewKey, PanelRolePolicy> = {
    "Mi perfil": "authenticated",
    "Ayudas y guias": "public",
    "Notificaciones": "authenticated",
    "Ajustes": "authenticated",
    "Resumen": "authenticated",
    "Nuevo Incidente": "authenticated",
    "Incidentes": "authenticated",
    "Detalle Incidente": "authenticated",
    "Usuarios": "admin",
    "Capas y filtros": "authenticated",
    "Busqueda": "authenticated",
    "Riesgo": "official",
    "Datasets históricos": "official",
    "Guia de riesgo": "official",
    "Centros": "authenticated",
    "Detalle Centro": "authenticated",
    "Nuevo Centro": "admin",
    "Área seleccionada": "authenticated",
    "Acceso Denegado": "public",
}

const POLICY_DEFAULT: PanelRolePolicy = "authenticated"

/** Indica si el usuario autenticado puede abrir la vista de panel indicada. */
export function puedeAbrirPanel(view: PanelViewKey, user: SessionUser | null): boolean {
    const policy = PANEL_ROLES[view] ?? POLICY_DEFAULT
    switch (policy) {
        case "public":
            return true
        case "authenticated":
            return !!user
        case "official":
            return isOfficialRole(user?.rol_name)
        case "admin":
            return user?.rol_name === "admin"
    }
}
