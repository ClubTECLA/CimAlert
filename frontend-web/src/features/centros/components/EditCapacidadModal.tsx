import { useState, type FormEvent } from "react";
import Button from "@/components/ui/Button";
import { useSysMessage } from "@/components/ui/SysMessageContext";
import { leerOcupacion } from "@/features/centros/ocupacion";
import { useCentros } from "@/features/centros/useCentros";
import useModals from "@/panels/useModals";
import type { ApiCentro } from "@/types/api-types";

const inputStyle = "h-11 w-full rounded-full border border-line bg-white px-3 text-sm text-ink outline-none focus:border-brand";

interface EditCapacidadModalProps {
    centro: Pick<ApiCentro, "id" | "nombre" | "capacidad" | "cantidad">
}

// La app muestra los lugares libres (capacidad menos personas): por eso se editan los dos juntos.
export default function EditCapacidadModal({ centro }: EditCapacidadModalProps) {
    const { closeModal } = useModals();
    const { showMessage } = useSysMessage();
    const { actualizar } = useCentros();
    // Texto y no número: el campo puede quedar vacío mientras se escribe.
    const [capacidad, setCapacidad] = useState(centro.capacidad?.toString() ?? "");
    const [personas, setPersonas] = useState(centro.cantidad?.toString() ?? "");
    const [error, setError] = useState<string | null>(null);
    const [saving, setSaving] = useState(false);

    const handleSubmit = async (event: FormEvent) => {
        event.preventDefault();
        const leida = leerOcupacion(capacidad, personas, centro);
        if ("error" in leida) {
            setError(leida.error);
            return;
        }
        // Sin cambios no hay nada que guardar (el backend rechaza un cuerpo vacío).
        if (Object.keys(leida.cambios).length === 0) {
            closeModal();
            return;
        }
        setError(null);
        setSaving(true);
        try {
            await actualizar(centro.id, leida.cambios);
            closeModal();
            showMessage("Los lugares disponibles ya se actualizaron.", { color: "green", type: "float", title: "Capacidad guardada" });
        } catch (failure) {
            setError(failure instanceof Error ? failure.message : "No se pudo guardar la capacidad.");
            setSaving(false);
        }
    };

    return (
        <form
            role="dialog"
            aria-modal="true"
            aria-labelledby="edit-capacidad-title"
            // Los errores se muestran en el formulario, no en el globo del navegador.
            noValidate
            onSubmit={handleSubmit}
            className="flex w-[min(26rem,calc(100vw-2rem))] flex-col gap-4 p-5 font-ui"
        >
            <div className="flex flex-col gap-1">
                <h2 id="edit-capacidad-title" className="text-lg font-bold text-ink">Editar capacidad</h2>
                <p className="text-sm text-ink-muted">{centro.nombre}</p>
            </div>
            <div className="flex flex-col gap-1.5">
                <label htmlFor="edit-capacidad" className="text-sm font-semibold text-ink">Capacidad total</label>
                <input
                    id="edit-capacidad"
                    type="number"
                    inputMode="numeric"
                    min={0}
                    step={1}
                    value={capacidad}
                    onChange={(event) => setCapacidad(event.target.value)}
                    className={inputStyle}
                />
            </div>
            <div className="flex flex-col gap-1.5">
                <label htmlFor="edit-personas" className="text-sm font-semibold text-ink">Personas actualmente</label>
                <input
                    id="edit-personas"
                    type="number"
                    inputMode="numeric"
                    min={0}
                    step={1}
                    value={personas}
                    onChange={(event) => setPersonas(event.target.value)}
                    aria-describedby="edit-personas-ayuda"
                    className={inputStyle}
                />
                <span id="edit-personas-ayuda" className="text-xs text-ink-muted">
                    La app muestra los lugares libres: la capacidad menos las personas.
                </span>
            </div>
            {error && <p role="alert" className="text-sm font-medium text-danger">{error}</p>}
            <div className="flex justify-end gap-2">
                <Button title="Cancelar" disabled={saving} onClick={closeModal} />
                <Button type="submit" variant="primary" title={saving ? "Guardando…" : "Guardar"} disabled={saving} />
            </div>
        </form>
    );
}
