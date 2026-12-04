import { useState } from "react";
import { LuTrash2 } from "react-icons/lu";
import Button from "@/components/ui/Button";
import SubSection from "@/components/layout/SubSection";
import { useSysMessage } from "@/components/ui/SysMessageContext";
import useModals from "@/panels/useModals";
import type { ApiDatasetHistorico } from "@/types/api-types";
import { eliminarDataset } from "../riesgo.services";
import { shaCorto } from "../datasets";
import { formatCount } from "../riesgo";

interface DeleteDatasetConfirmationProps {
    dataset: ApiDatasetHistorico;
    onDeleted: (sha256: string) => void;
}

// Confirmación antes de borrar un dataset: se van todos sus reportes históricos y no se puede deshacer.
export default function DeleteDatasetConfirmation({ dataset, onDeleted }: DeleteDatasetConfirmationProps) {
    const { closeModal } = useModals();
    const { showMessage } = useSysMessage();
    const [deleting, setDeleting] = useState(false);
    const reportes = dataset.reportes === 1 ? "su reporte histórico" : `sus ${formatCount(dataset.reportes)} reportes históricos`;

    const handleDelete = async () => {
        setDeleting(true);
        try {
            await eliminarDataset(dataset.sha256);
            onDeleted(dataset.sha256);
            closeModal();
            showMessage("Dataset borrado.", { color: "green", showTime: 3000, title: "Dataset borrado", type: "float" });
        } catch (error) {
            // 404: ya lo había borrado otra persona; la lista se recarga igual.
            if (typeof error === "object" && error !== null && "status" in error && error.status === 404) {
                onDeleted(dataset.sha256);
                closeModal();
                return;
            }
            showMessage(error instanceof Error ? error.message : "No se pudo borrar el dataset.", {
                color: "red", showTime: 4000, title: "No se pudo borrar", type: "float",
            });
        } finally {
            setDeleting(false);
        }
    };

    return (
        <SubSection
            as="div"
            role="alertdialog"
            aria-modal="true"
            aria-labelledby="delete-dataset-title"
            className="w-[min(26rem,calc(100vw-2rem))] flex-col gap-4 p-5"
        >
            <div className="flex flex-col gap-2">
                <h2 id="delete-dataset-title" className="text-lg font-bold text-ink">¿Borrar este dataset?</h2>
                <p className="text-sm text-ink-muted">
                    Se borran {reportes} (archivo <span className="font-mono" title={dataset.sha256}>{shaCorto(dataset.sha256)}</span>)
                    y dejan de contar en el mapa y en las zonas. No se puede deshacer: para recuperarlos hay que volver a
                    importar el archivo.
                </p>
            </div>
            <div className="flex justify-end gap-2">
                <Button title="Cancelar" disabled={deleting} onClick={closeModal} />
                <Button
                    title={deleting ? "Borrando…" : "Borrar"}
                    icon={<LuTrash2 />}
                    variant="danger"
                    disabled={deleting}
                    onClick={handleDelete}
                />
            </div>
        </SubSection>
    );
}
