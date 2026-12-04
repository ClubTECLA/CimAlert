import { useEffect, useId, useRef, useState } from "react";
import { LuDownload } from "react-icons/lu";
import Button from "@/components/ui/Button";
import { OptionsMenu, OptionsTile } from "@/components/ui/OptionsMenu";
import { useSysMessage } from "@/components/ui/SysMessageContext";
import { exportarRiesgo, type FormatoExportacion } from "../riesgo.services";

// El navegador guarda el archivo: un enlace temporal al Blob con el nombre que puso el backend.
function guardarArchivo(contenido: Blob, nombre: string) {
    const url = URL.createObjectURL(contenido);
    const enlace = document.createElement("a");
    enlace.href = url;
    enlace.download = nombre;
    document.body.append(enlace);
    enlace.click();
    enlace.remove();
    // Se libera después: algunos navegadores leen el enlace de forma asíncrona tras el clic.
    setTimeout(() => URL.revokeObjectURL(url), 1000);
}

// "Exportar" del encabezado de Riesgo: menú CSV / XLSX que descarga los reportes históricos con las columnas del
// formato de importación (el archivo se puede volver a importar). Sin filtros en el panel, exporta todo.
export default function ExportarMenu() {
    const { showMessage } = useSysMessage();
    const [open, setOpen] = useState(false);
    const [exportando, setExportando] = useState(false);
    const menuId = useId();
    const wrapperRef = useRef<HTMLDivElement>(null);

    // Mismo cierre que IncidentMoreActions: al pulsar fuera del botón y del menú.
    useEffect(() => {
        if (!open) return;
        const closeOnOutsideClick = (event: PointerEvent) => {
            if (!wrapperRef.current?.contains(event.target as Node)) setOpen(false);
        };
        document.addEventListener("pointerdown", closeOnOutsideClick);
        return () => document.removeEventListener("pointerdown", closeOnOutsideClick);
    }, [open]);

    const exportar = async (formato: FormatoExportacion) => {
        setOpen(false);
        setExportando(true);
        try {
            const archivo = await exportarRiesgo(formato);
            guardarArchivo(archivo.contenido, archivo.nombre);
        } catch (error) {
            showMessage(error instanceof Error ? error.message : "No se pudo exportar.", {
                color: "red",
                title: "No se pudo exportar",
                showTime: 4000,
                type: "float",
            });
        } finally {
            setExportando(false);
        }
    };

    // Como IncidentMoreActions: al cerrar con Escape o Tab, el foco vuelve al botón (el visible: hay uno para
    // teléfono y otro para escritorio) en lugar de perderse con la opción que desaparece.
    const cerrar = () => {
        setOpen(false);
        const botones = wrapperRef.current?.querySelectorAll<HTMLButtonElement>(":scope > button") ?? [];
        Array.from(botones).find((boton) => boton.offsetParent !== null)?.focus();
    };

    const titulo = exportando ? "Exportando…" : "Exportar";
    const toggle = () => setOpen((value) => !value);

    return (
        <div ref={wrapperRef} className="relative shrink-0">
            {/* En teléfono solo el ícono, como los demás botones del encabezado. */}
            <Button size="md" variant="subtle" icon={<LuDownload />} ariaLabel={titulo} tooltip={titulo} disabled={exportando}
                className="sm:hidden" onClick={toggle} />
            <Button size="md" variant="subtle" icon={<LuDownload />} title={titulo} disabled={exportando}
                className="max-sm:hidden" onClick={toggle} />
            {open &&
                <div className="absolute right-0 top-full z-20 mt-2">
                    <OptionsMenu id={menuId} ariaLabel="Formato de exportación" onClose={cerrar}>
                        <OptionsTile id="csv" title="CSV (Excel, UTF-8)" onClick={() => void exportar("csv")} />
                        <OptionsTile id="xlsx" title="XLSX" onClick={() => void exportar("xlsx")} />
                    </OptionsMenu>
                </div>
            }
        </div>
    );
}
