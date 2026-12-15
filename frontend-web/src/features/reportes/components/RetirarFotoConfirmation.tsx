import { useState } from "react";
import Button from "@/components/ui/Button";
import SubSection from "@/components/layout/SubSection";
import { useSysMessage } from "@/components/ui/SysMessageContext";
import useModals from "@/panels/useModals";
import { LuTrash2 } from "react-icons/lu";

interface RetirarFotoConfirmationProps {
    /** ID del archivo (foto o video) a retirar. */
    multimediaId: number;
    /** Si el archivo es un video, para ajustar el texto. */
    video: boolean;
    /** Se llama tras confirmar: ejecuta el borrado y cierra el visor. */
    onConfirmed: (multimediaId: number) => Promise<void>;
}

// Confirmación antes de retirar una foto o video de un reporte: no se puede deshacer.
export default function RetirarFotoConfirmation({ multimediaId, video, onConfirmed }: RetirarFotoConfirmationProps) {
    const { closeModal } = useModals();
    const { showMessage } = useSysMessage();
    const [removing, setRemoving] = useState(false);

    const handleRemove = async () => {
        setRemoving(true);
        try {
            await onConfirmed(multimediaId);
            closeModal();
            showMessage("Foto retirada del reporte.", { color: "green", showTime: 3000, title: "Foto retirada", type: "float" });
        } catch (error) {
            showMessage(error instanceof Error ? error.message : "No se pudo retirar la foto.", { color: "red", showTime: 4000, title: "No se pudo retirar", type: "float" });
        } finally {
            setRemoving(false);
        }
    };

    return (
        <SubSection
            as="div"
            role="alertdialog"
            aria-modal="true"
            aria-labelledby="retirar-foto-title"
            className="w-[min(26rem,calc(100vw-2rem))] gap-4 p-5 flex-col"
        >
            <div className="flex flex-col gap-2">
                <h2 id="retirar-foto-title" className="text-lg font-bold text-ink">¿Retirar {video ? "video" : "foto"}?</h2>
                <p className="text-sm text-ink-muted">
                    Se quitará este archivo del reporte. Esta acción no se puede deshacer.
                </p>
            </div>
            <div className="flex justify-end gap-2">
                <Button title="Cancelar" disabled={removing} onClick={closeModal} />
                <Button
                    title={removing ? "Retirando…" : "Retirar"}
                    icon={<LuTrash2 />}
                    variant="danger"
                    disabled={removing}
                    onClick={handleRemove}
                />
            </div>
        </SubSection>
    );
}
