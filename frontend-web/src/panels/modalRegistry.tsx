import UserMenu from "@/features/perfil/views/UserMenu";
import NotificationsMenu from "@/features/notificaciones/views/NotificationsMenu";
import DeleteIncidentConfirmation from "@/features/ajustes/components/DeleteIncidentConfirmation";
import DiscardChangesConfirmation from "@/features/perfil/components/DiscardChangesConfirmation";
import DeleteDatasetConfirmation from "@/features/riesgo/components/DeleteDatasetConfirmation";
import RetirarFotoConfirmation from "@/features/reportes/components/RetirarFotoConfirmation";
import RiesgoGuideWelcomeModal from "@/features/riesgo/components/RiesgoGuideWelcomeModal";
import AreaSelectionGuideWelcomeModal from "@/features/mapa/components/AreaSelectionGuideWelcomeModal";
import IncidentesGuideWelcomeModal from "@/features/reportes/components/IncidentesGuideWelcomeModal";
import CentrosGuideWelcomeModal from "@/features/centros/components/CentrosGuideWelcomeModal";
import DeleteCentroConfirmation from "@/features/centros/components/DeleteCentroConfirmation";
import EditCapacidadModal from "@/features/centros/components/EditCapacidadModal";
import InvitePersonnelModal from "@/features/usuarios/components/InvitePersonnelModal";
import DeleteRoleConfirmation from "@/features/ajustes/components/DeleteRoleConfirmation";

// Se guardan componentes para que ModalChrome los monte con las props de cada apertura.
export const modalRegistry = {
    "Menu de Usuario": UserMenu,
    "Menu de Notificaciones": NotificationsMenu,
    "Confirmar eliminación de incidente": DeleteIncidentConfirmation,
    "Confirmar eliminación de rol": DeleteRoleConfirmation,
    "Confirmar eliminación de centro": DeleteCentroConfirmation,
    "Editar capacidad de centro": EditCapacidadModal,
    "Confirmar descarte de cambios": DiscardChangesConfirmation,
    "Confirmar eliminación de dataset": DeleteDatasetConfirmation,
    "Confirmar retiro de foto": RetirarFotoConfirmation,
    "Bienvenida guia de riesgo": RiesgoGuideWelcomeModal,
    "Bienvenida guia de area seleccionada": AreaSelectionGuideWelcomeModal,
    "Bienvenida guia de incidentes": IncidentesGuideWelcomeModal,
    "Bienvenida guia de centros": CentrosGuideWelcomeModal,
    "Invitar personal autorizado": InvitePersonnelModal,
} as const;
