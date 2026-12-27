import { createElement } from "react";
import { DEFAULT_ICON, systemIcon } from "../systemIcons";
import { urlImagenIcono } from "../iconos.services";

interface CategoryIconProps {
    /** incidente.icono; sin él (categoría aún sin cargar) se pinta la alerta genérica. */
    icono?: string
    /** Imagen local de un icono que todavía no se sube. */
    src?: string
    className?: string
}

// Icono de una categoría. Lo comparten la tarjeta de categoría, la fila de incidente, el pin del mapa, el detalle y
// Ajustes. Los del sistema son trazos y los subidos, una máscara: los dos toman el color del texto, así que contrastan
// igual sobre cualquier color de categoría. Siempre es decorativo: el nombre va aparte.
export default function CategoryIcon({ icono = DEFAULT_ICON, src, className = "" }: CategoryIconProps) {
    const SystemIcon = src ? undefined : systemIcon(icono);
    if (SystemIcon) return createElement(SystemIcon, { className, "aria-hidden": true });

    return (
        <span
            className={`inline-block shrink-0 bg-current ${className}`}
            style={{ mask: `url("${src ?? urlImagenIcono(icono)}") center / contain no-repeat` }}
            aria-hidden
        />
    );
}
