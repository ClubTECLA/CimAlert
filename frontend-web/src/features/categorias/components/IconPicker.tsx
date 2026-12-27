import { useEffect, useRef, useState, type ChangeEvent, type ReactNode } from "react";
import { FiUpload } from "react-icons/fi";
import type { ApiIcono } from "@/types/api-types";
import { listarIconos } from "../iconos.services";
import { ICON_ACCEPT, prepararIcono, type PreparedIcon } from "../prepararIcono";
import { DEFAULT_ICON } from "../systemIcons";
import CategoryIcon from "./CategoryIcon";

interface IconPickerProps {
    /** Clave del icono de la categoría. */
    icono: string
    /** Icono elegido del equipo, aún sin subir; si lo hay, es el seleccionado. */
    nuevo: PreparedIcon | null
    disabled?: boolean
    /** Se eligió un icono del catálogo. */
    onSelect: (icono: string) => void
    /** Se eligió un archivo: el formulario lo sube al guardar, para no dejar iconos sueltos si se cancela. */
    onUpload: (nuevo: PreparedIcon) => void
    /** Avisa mientras se prepara el archivo elegido, para que no se guarde sin él. */
    onPreparing: (preparing: boolean) => void
}

interface IconOptionProps {
    nombre: string
    selected: boolean
    onClick: () => void
    children: ReactNode
}

function IconOption({ nombre, selected, onClick, children }: IconOptionProps) {
    return (
        <button
            type="button"
            title={nombre}
            aria-label={nombre}
            aria-pressed={selected}
            onClick={onClick}
            className={`
                flex size-10 items-center justify-center rounded-lg transition-colors
                focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-brand
                ${selected ? "bg-brand text-white" : "bg-surface text-ink hover:bg-brand-subtle"}
            `}
        >
            {children}
        </button>
    );
}

/** Lista de iconos guardados en el sistema, con un botón al final para subir otro. */
export default function IconPicker({ icono, nuevo, disabled = false, onSelect, onUpload, onPreparing }: IconPickerProps) {
    const inputRef = useRef<HTMLInputElement>(null);
    // Número de la última elección: el resultado de un archivo solo vale si después no se eligió otra cosa.
    const choice = useRef(0);
    const [iconos, setIconos] = useState<ApiIcono[] | null>(null);
    const [failed, setFailed] = useState(false);
    const [attempt, setAttempt] = useState(0);
    const [error, setError] = useState<string | null>(null);

    useEffect(() => {
        let current = true;
        listarIconos().then(
            (lista) => { if (current) setIconos(lista) },
            () => { if (current) setFailed(true) },
        );
        return () => { current = false };
    }, [attempt]);

    const handleFile = async (e: ChangeEvent<HTMLInputElement>) => {
        const file = e.target.files?.[0];
        // Se limpia para que elegir otra vez el mismo archivo vuelva a disparar el evento.
        e.target.value = "";
        if (!file) return;
        const current = ++choice.current;
        setError(null);
        onPreparing(true);
        try {
            const preparado = await prepararIcono(file);
            if (current === choice.current) onUpload(preparado);
        } catch (err) {
            if (current === choice.current) setError(err instanceof Error ? err.message : "No se pudo usar la imagen.");
        } finally {
            if (current === choice.current) onPreparing(false);
        }
    };

    const handleSelect = (clave: string) => {
        choice.current++;
        setError(null);
        onPreparing(false);
        onSelect(clave);
    };

    return (
        <fieldset className="w-full min-w-0 text-ink" disabled={disabled}>
            <legend className="font-semibold">Icono</legend>
            <div className="mt-2 grid max-h-40 grid-cols-[repeat(auto-fill,2.5rem)] gap-2 overflow-y-auto p-1">
                {/* Mientras carga la lista (o si falla) se ve al menos el icono actual. */}
                {(iconos ?? [{ clave: icono, nombre: icono === DEFAULT_ICON ? "Alerta" : "Icono actual", subido: false }]).map((i) =>
                    <IconOption key={i.clave} nombre={i.nombre} selected={!nuevo && i.clave === icono} onClick={() => handleSelect(i.clave)}>
                        <CategoryIcon icono={i.clave} className="size-6" />
                    </IconOption>
                )}
                {nuevo && (
                    <IconOption nombre={`${nuevo.nombre} (nuevo)`} selected onClick={() => inputRef.current?.click()}>
                        <CategoryIcon src={nuevo.preview} className="size-6" />
                    </IconOption>
                )}
                <button
                    type="button"
                    title="Subir icono"
                    aria-label="Subir icono"
                    onClick={() => inputRef.current?.click()}
                    className="
                        flex size-10 items-center justify-center rounded-lg border-2 border-dashed border-line-strong
                        text-ink-muted transition-colors hover:border-brand hover:text-brand
                        focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-brand
                    "
                >
                    <FiUpload className="size-5" aria-hidden />
                </button>
            </div>
            <input ref={inputRef} type="file" accept={ICON_ACCEPT} className="hidden" onChange={handleFile} />
            {failed && !iconos && (
                <p role="alert" className="text-sm text-ink">
                    No se pudo cargar la lista de iconos.{" "}
                    <button type="button" className="font-semibold underline" onClick={() => { setFailed(false); setAttempt(n => n + 1) }}>
                        Reintentar
                    </button>
                </p>
            )}
            {error
                ? <p role="alert" className="text-sm text-red-600">{error}</p>
                : <p className="text-sm text-ink-muted">Para subir uno, usa un dibujo de un solo color (PNG o SVG). Solo se guarda su silueta.</p>
            }
        </fieldset>
    );
}
