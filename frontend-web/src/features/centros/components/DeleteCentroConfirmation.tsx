import { useState } from "react";
import { MdDeleteForever } from "react-icons/md";
import Button from "@/components/ui/Button";
import SubSection from "@/components/layout/SubSection";
import { useSysMessage } from "@/components/ui/SysMessageContext";
import { useCentros } from "@/features/centros/useCentros";
import useModals from "@/panels/useModals";
import type { ApiCentro } from "@/types/api-types";

interface DeleteCentroConfirmationProps {
    centro: Pick<ApiCentro, "id" | "nombre">
    onDeleted: () => void
}

export default function DeleteCentroConfirmation({ centro, onDeleted }: DeleteCentroConfirmationProps) {
    const { closeModal } = useModals();
    const { showMessage } = useSysMessage();
    const { eliminar } = useCentros();
    const [deleting, setDeleting] = useState(false);

    const handleDelete = async () => {
        setDeleting(true);
        try {
            await eliminar(centro.id);
            closeModal();
            onDeleted();
            showMessage("Ya no aparece en la app ni en el mapa.", { color: "green", type: "float", title: "Centro eliminado" });
        } catch (error) {
            showMessage(
                error instanceof Error ? error.message : "No se pudo eliminar el centro.",
                { color: "red", type: "float", title: "Error al eliminar" },
            );
            setDeleting(false);
        }
    };

    return (
        <SubSection
            as="div"
            role="alertdialog"
            aria-modal="true"
            aria-labelledby="delete-centro-title"
            aria-describedby="delete-centro-text"
            className="w-[min(26rem,calc(100vw-2rem))] flex-col gap-4 p-5"
        >
            <div className="flex flex-col gap-2">
                <h2 id="delete-centro-title" className="text-lg font-bold text-ink">Eliminar centro</h2>
                <p id="delete-centro-text" className="text-sm text-ink-muted">
                    ¿Seguro que quieres eliminar “{centro.nombre}” definitivamente? Dejará de verse en la app. Esta acción no se
                    puede deshacer.
                </p>
            </div>
            <div className="flex justify-end gap-2">
                <Button title="Cancelar" disabled={deleting} onClick={closeModal} />
                <Button
                    title={deleting ? "Eliminando…" : "Eliminar"}
                    icon={<MdDeleteForever />}
                    variant="danger"
                    disabled={deleting}
                    onClick={handleDelete}
                />
            </div>
        </SubSection>
    );
}
