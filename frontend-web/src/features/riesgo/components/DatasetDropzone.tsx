import { useState, type DragEvent } from "react";
import { LuFileSpreadsheet } from "react-icons/lu";
import LoadingIcon from "@/components/ui/LoadingIcon";
import { ARCHIVOS_ACEPTADOS } from "../datasets";

interface DatasetDropzoneProps {
    /** Se está subiendo un archivo. */
    busy?: boolean
    onSelect: (file: File) => void
}

// Zona para elegir o arrastrar el archivo del dataset; mismo estilo que PhotoDropzone. Los límites (tamaño) los
// revisa DatasetsView y el formato lo valida el backend.
export default function DatasetDropzone({ busy = false, onSelect }: DatasetDropzoneProps) {
    const [dragging, setDragging] = useState(false);

    const handleDrop = (event: DragEvent<HTMLLabelElement>) => {
        event.preventDefault();
        setDragging(false);
        const file = event.dataTransfer.files[0];
        if (file && !busy) onSelect(file);
    };

    return (
        <label
            onDragOver={(event) => { event.preventDefault(); if (!busy) setDragging(true) }}
            onDragLeave={() => setDragging(false)}
            onDrop={handleDrop}
            className={`
                flex w-full shrink-0 flex-col items-center gap-1.5 rounded-2xl
                border border-dashed p-4.5 text-center
                focus-within:outline-2 focus-within:outline-offset-2 focus-within:outline-brand
                ${dragging ? "border-brand bg-brand-subtle" : "border-line-strong bg-subtle"}
                ${busy ? "cursor-not-allowed opacity-60" : "cursor-pointer hover:bg-line-soft/60"}
            `}
        >
            <input
                type="file"
                accept={ARCHIVOS_ACEPTADOS}
                disabled={busy}
                className="sr-only"
                onChange={(event) => {
                    const file = event.target.files?.[0];
                    // Se vacía para que volver a elegir el mismo archivo (ya corregido) también dispare onChange.
                    event.target.value = "";
                    if (file) onSelect(file);
                }}
            />
            {busy
                ? <LoadingIcon label="Importando archivo" />
                : <LuFileSpreadsheet className="size-6 text-brand-text" />}
            <span className="text-sm font-semibold text-brand-text">
                {busy ? "Importando…" : "Arrastra un .xlsx o .csv, o haz clic para elegirlo"}
            </span>
            <span className="text-xs text-ink-muted">Formato de importación · máximo 1 MiB y 50 000 filas</span>
        </label>
    );
}
