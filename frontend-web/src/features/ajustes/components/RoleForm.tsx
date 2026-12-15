import { useState } from "react";
import SubSection from "@/components/layout/SubSection";
import Input from "@/components/ui/Input";
import Button from "@/components/ui/Button";
import { useSysMessage, SysMessage } from "@/components/ui/SysMessageContext";
import type { subsectionProps } from "@/types/utils-types";
import { agregarRol, cambiarRol } from "../roles.services";
import type {
  ApiRol,
  ApiListarRolesResponse,
} from "@/types/api-types";

interface RoleFormProps extends subsectionProps {
  roles: ApiListarRolesResponse;
  selectedRole?: Pick<ApiRol, "id" | "nombre">;
  catalogReady: boolean;
  onClose?: () => void;
  onSaveRole?: () => void;
}

export default function RoleForm({
  format,
  debug,
  roles,
  selectedRole,
  catalogReady,
  onClose,
  onSaveRole,
}: RoleFormProps) {
  const { showMessage, cleanMessage } = useSysMessage();
  const [nombre, setNombre] = useState(selectedRole?.nombre ?? "");
  const [submitting, setSubmitting] = useState(false);

  const isEditing = Boolean(selectedRole);

  const handleSubmit = async () => {

    if(!catalogReady) {
      showMessage("Espera a que se actualice el catalogo de roles.", {
        color: "red",
        showTime: 3000,
        type: "inline",
      });
      return;
    }

    if (submitting) return;

    const trimmedName = nombre.trim();
    const normalizedName = trimmedName.toLocaleLowerCase();

    if (!trimmedName) {
      showMessage("Ingresa un nombre para el rol.", {
        color: "red",
        showTime: 3000,
        type: "inline",
      });
      return;
    }

    if (trimmedName.length > 50) {
      showMessage("El nombre del rol no puede superar los 50 caracteres.", {
        color: "red",
        showTime: 3000,
        type: "inline",
      });
      return;
    }

    const roleExists = roles.some(
      (item) =>
        item.id !== selectedRole?.id &&
        item.nombre.trim().toLocaleLowerCase() === normalizedName,
    );

    if (roleExists || normalizedName === "administrador") {
      showMessage("Ya existe un rol con ese nombre.", {
        color: "red",
        showTime: 3000,
        type: "inline",
      });
      return;
    }

    setSubmitting(true);

    try {
      if (isEditing && selectedRole) {
        await cambiarRol(String(selectedRole.id), { nombre: trimmedName });

        showMessage("Rol actualizado correctamente.", {
          color: "green",
          showTime: 3000,
          type: "float",
        });
      } else {
        await agregarRol({ nombre: trimmedName });

        showMessage("Rol creado exitosamente.", {
          color: "green",
          showTime: 3000,
          type: "float",
        });
      }

      onSaveRole?.();
    } catch (error) {
      console.error(
        isEditing ? "Error al actualizar el rol:" : "Error al crear el rol:",
        error,
      );

      showMessage(
        error instanceof Error
          ? error.message
          : isEditing
            ? "No se pudo actualizar el rol."
            : "No se pudo crear el rol.",
        {
          color: "red",
          showTime: 3000,
          type: "inline",
        },
      );
    } finally {
      setSubmitting(false);
    }
  };

  return (
    <SubSection
      format={format}
      debug={debug}
      className="flex-col items-start justify-center bg-subtle rounded-xl px-2 py-4 max-w-100 min-w-70"
    >
      <form
        className="flex w-full flex-col gap-4"
        onSubmit={(event) => {
          event.preventDefault();
          void handleSubmit();
        }}
      >
        <div className="flex flex-col">
          <span className="text-lg font-bold text-ink">
            {isEditing ? "Editar rol" : "Nuevo rol"}
          </span>
          <span className="font-medium text-ink-muted">
            {isEditing
              ? "Modifica el nombre del rol."
              : "Agrega un rol al sistema."}
          </span>
        </div>

        <SysMessage />

        <Input
          type="text"
          name="nombre"
          format="col"
          label="Nombre del rol"
          value={nombre}
          disabled={submitting}
          onChange={(event) => {
            setNombre(event.target.value);
            cleanMessage();
          }}
        />

        <SubSection
          format={format}
          className="flex-row gap-2 justify-end"
        >
          <Button
            type="button"
            title="Cancelar"
            onClick={onClose}
            disabled={submitting}
          />

          <Button
            type="submit"
            variant="primary"
            title={
              submitting
                ? isEditing ? "Guardando..." : "Creando..."
                : isEditing ? "Guardar cambios" : "Crear rol"
            }
            disabled={submitting || !catalogReady}
          />
        </SubSection>
      </form>
    </SubSection>
  );
}
