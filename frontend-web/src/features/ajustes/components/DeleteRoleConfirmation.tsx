
import { useState } from "react";
import Button from "@/components/ui/Button";
import SubSection from "@/components/layout/SubSection";
import { useSysMessage } from "@/components/ui/SysMessageContext";
import { borrarRol } from "../roles.services";
import type { ApiRol } from "@/types/api-types";
import useModals from "@/panels/useModals";
import { MdDeleteForever } from "react-icons/md";

interface DeleteRoleConfirmationProps {
    role: Pick<ApiRol, "id" | "nombre">;
    onDeleted: (roleId: number) => void;
}

export default function DeleteRoleConfirmation({
    role,
    onDeleted,
}: DeleteRoleConfirmationProps) {
    const { closeModal } = useModals();
    const { showMessage } = useSysMessage();
    const [deleting, setDeleting] = useState(false);

    const handleDelete = async () => {
        if (deleting) return;

        setDeleting(true);

        try {
            await borrarRol(role.id);
            onDeleted(role.id);
            closeModal();

            showMessage("Rol eliminado correctamente.", {
                color: "green",
                showTime: 3000,
                title: "Rol eliminado",
                type: "float",
            });
        } catch (error) {
            console.error("Error al eliminar rol:", error);

            showMessage(
                error instanceof Error
                    ? error.message
                    : "No se pudo eliminar el rol. Comprueba que no esté asignado a usuarios.",
                {
                    color: "red",
                    showTime: 3000,
                    title: "Error",
                    type: "float",
                }
            );
        } finally {
            setDeleting(false);
        }
    };

    return (
        <SubSection
            as="div"
            role="alertdialog"
            aria-modal="true"
            aria-labelledby="delete-role-title"
            className="w-[min(26rem,calc(100vw-2rem))] gap-4 p-5 flex-col"
        >
            <div className="flex flex-col gap-2">
                <h2 id="delete-role-title" className="text-lg font-bold text-ink">
                    Eliminar rol
                </h2>

                <p className="text-sm text-ink-muted">
                    ¿Seguro que quieres eliminar el rol “{role.nombre}”?
                    Esta acción no se puede deshacer.
                </p>
            </div>

            <div className="flex justify-end gap-2">
                <Button
                    title="Cancelar"
                    disabled={deleting}
                    onClick={closeModal}
                />

                <Button
                    title={deleting ? "Eliminando..." : "Eliminar"}
                    icon={<MdDeleteForever />}
                    variant="danger"
                    disabled={deleting}
                    onClick={handleDelete}
                />
            </div>
        </SubSection>
    );
}
