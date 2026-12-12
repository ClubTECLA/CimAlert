import { LuShieldAlert } from "react-icons/lu"
import ColSection from "@/components/layout/ColSection"
import Button from "@/components/ui/Button"
import { useCommonPanel } from "@/panels/useCommonPanel"

/**
 * Segunda defensa del control de roles: se muestra cuando se intenta abrir un panel
 * sin el rol autorizado (o sin sesión). No debería llegarse a ver en condiciones
 * normales porque la primera defensa (deshabilitar opciones del nav) ya impide el acceso.
 */
export default function AccesoDenegadoView() {
    const { closePanel } = useCommonPanel()

    return (
        <ColSection
            title="Acceso denegado"
            subtitle="No tienes permiso para abrir esta sección"
            className="flex flex-col items-center justify-center gap-4 text-center"
            arrangementSubsections="center"
        >
            <LuShieldAlert className="text-4xl text-danger" />
            <p className="text-ink text-sm max-w-xs leading-relaxed">
                Tu rol actual no tiene autorización para acceder a esta sección del panel.
            </p>
            <Button
                title="Volver"
                variant="secondary"
                size="md"
                onClick={() => closePanel()}
                ariaLabel="Cerrar aviso de acceso denegado"
            />
        </ColSection>
    )
}
