import type { IconType } from "react-icons";
import { GiHole } from "react-icons/gi";
import { LuGrid3X3, LuTreeDeciduous, LuTriangleAlert, LuZap } from "react-icons/lu";
import { MdFlood, MdLandslide, MdLocalFireDepartment } from "react-icons/md";

export const DEFAULT_ICON = "generico";

// Iconos del sistema: el backend solo guarda su clave (tabla iconos, sin imagen) y cada cliente los dibuja.
const systemIcons = new Map<string, IconType>([
    [DEFAULT_ICON, LuTriangleAlert],
    ["inundacion", MdFlood],
    ["deslave", MdLandslide],
    ["arbol", LuTreeDeciduous],
    ["socavon", GiHole],
    ["drenaje", LuGrid3X3],
    ["luz", LuZap],
    ["incendio", MdLocalFireDepartment],
]);

/** Icono del sistema con esa clave; undefined si es uno subido, que se pinta con su imagen. */
export function systemIcon(clave: string): IconType | undefined {
    return systemIcons.get(clave);
}
