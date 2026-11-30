import { useAuth } from "@/features/sesion/useAuth";
import { SysMessage, useSysMessage } from "@/components/ui/SysMessageContext";
import { FiUser } from "react-icons/fi";
import { IoIosClose } from "react-icons/io";
import { useCommonPanel } from "@/panels/useCommonPanel";
import useModals from "@/panels/useModals";
import { MdLogout } from "react-icons/md";
import ColSection from "@/components/layout/ColSection";
import RowSection from "@/components/layout/RowSection";
import Button from "@/components/ui/Button";
import { ListTile, OptionList } from "@/components/ui/OptionsList";
import UserCard from "@/features/perfil/components/UserCard";

export default function UserMenu() {
    const { user, logout } = useAuth();
    const { showMessage } = useSysMessage();
    const { openPanel, closePanel, requestLeave } = useCommonPanel();
    const { closeModal } = useModals();

    return (
        <ColSection
            className="px-4 pb-2"
        >
            <RowSection arrangementSubsections="toLeft">
                <UserCard
                    format="row"
                    username={user?.username || "Usuario"}
                    email={user?.email || "email@email.com"}
                    rolName={user?.rol_name || "Rol"}
                />
                <Button
                    icon={<IoIosClose />}
                    ariaLabel="Cerrar menú"
                    variant="subtle"
                    onClick={closeModal}
                />
            </RowSection>

            <OptionList format="col">
                <ListTile
                    tileName="Mi perfil y contraseña"
                    onClick={() => {
                        // El menú se cierra antes: si el perfil tiene borrador, openPanel abre la confirmación y
                        // cerrar el menú después la dejaría invisible.
                        closeModal();
                        openPanel("Mi perfil");
                    }}
                    icon={<FiUser />}
                />
                <ListTile
                    tileName="Cerrar Sesion"
                    onClick={() => requestLeave(() => {
                        void logout().then(() => {
                            closeModal();
                            closePanel();
                        }).catch(() => {
                            showMessage('No se pudo cerrar la sesión. Inténtalo de nuevo.', {
                                type: 'inline', color: 'red', title: 'Sesión',
                            });
                        });
                    })}
                    icon={<MdLogout />}
                    color='red'
                />
            </OptionList>
            <SysMessage />
        </ColSection>
    );
}