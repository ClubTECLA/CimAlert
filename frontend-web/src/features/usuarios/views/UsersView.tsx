import SearchBar from "@/app/SearchBar";
import ColSection from "@/components/layout/ColSection";
import RowSection from "@/components/layout/RowSection";
import FilterSelected from "@/components/ui/FilterSelected";
import type { OptionTileProps } from "@/components/ui/OptionsMenu";
import { useCallback, useEffect, useRef, useState, useMemo } from "react";
import { listarRoles, listarUsuarios, eliminarUsuario } from "../usuarios.services";
import type {
  ApiListarRolesResponse,
  ApiListarUsuariosResponse,
} from "@/types/api-types";
import { useSysMessage } from "@/components/ui/SysMessageContext";
import {
  Table,
  TRow,
  TCell,
  TdButton,
  SimpleStatistics,
} from "@/components/ui/Tables";
import UserCard from "@/features/perfil/components/UserCard";
import ColorBadge, { type ColorBadgeColor } from "@/components/ui/ColorBadge";
import { IoIosMore } from "react-icons/io";
import Button from "@/components/ui/Button";
import { BiPlus } from "react-icons/bi";
import FooterUsersView from "../components/FooterUsersView";
import { roleLabel } from "@/lib/roles";
import { SegmentedTabs, TabItem } from "@/components/ui/SegmentedTabs";
import SubSection from "@/components/layout/SubSection";
import { FaUserMinus } from "react-icons/fa"; // Agregar FaUserEdit
import useModals from "@/panels/useModals";

const EXCLUDED_ROLE = "ciudadano";

const roleColors: Record<string, ColorBadgeColor> = {
  admin: "blue",
  moderador: "amber",
  proteccion_civil: "green",
  rescatista: "red",
  analista: "gray",
  ciudadano: "gray",
};

function getRoleOptions(roleNames: string[]): OptionTileProps[] {
  return [
    { id: "all", title: "Todos" },
    ...Array.from(new Set(roleNames), (role) => ({
      id: role,
      title: roleLabel(role),
    })),
  ];
}

function getUserKey(username: string, email?: string | null) {
  return `${username}-${email ?? ""}`;
}

export default function UserView() {
  const [users, setUsers] = useState<ApiListarUsuariosResponse>([]);
  const [userOptionsOpen, setUserOptionsOpen] = useState("");
  const [searchQuery, setSearchQuery] = useState("");
  const [roleFilter, setRoleFilter] = useState("all");
  const [currentPage, setCurrentPage] = useState(1);
  const [, setDeletingUser] = useState(false);
  const deletingUserRef = useRef(false);
  const pageSize = 8;
  const usersFilter = users.filter(
    (user) =>
      (searchQuery.trim() !== "" || user.rol_name !== EXCLUDED_ROLE) &&
      (roleFilter === "all" || user.rol_name === roleFilter) &&
      (searchQuery === "" ||
        user.username.toLowerCase().includes(searchQuery.toLowerCase()) ||
        user.email?.toLowerCase().includes(searchQuery.toLowerCase())),
  );

  const totalPages = Math.max(1, Math.ceil(usersFilter.length / pageSize));
  const safePage = Math.min(currentPage, totalPages);

  const [roles, setRoles] = useState<ApiListarRolesResponse | null>(null);
  const rolesOptions = useMemo<OptionTileProps[]>(
    () =>
      roles
        ? getRoleOptions(
            roles
              .map((role) => role.nombre)
              .filter((nombre) => nombre !== EXCLUDED_ROLE), // esta vista no lista ciudadanos
          ) // catálogo completo, sin ciudadano
        : getRoleOptions(
            users
              .map((user) => user.rol_name)
              .filter((name) => name !== EXCLUDED_ROLE),
          ), // respaldo si /roles falla o aún no llega
    [roles, users],
  );

  const roleColor = (role: string): ColorBadgeColor =>
    Object.hasOwn(roleColors, role) ? roleColors[role] : "gray";
  const { showMessage } = useSysMessage();

  const usersRef = useRef(users);
  useEffect(() => {
    usersRef.current = users;
  }, [users]);

  const latestRequestRef = useRef(0);

  const cargarUsuarios = useCallback(async () => {
    const requestId = ++latestRequestRef.current;

    try {
      const res = await listarUsuarios();
      if (requestId !== latestRequestRef.current) return;
      setUsers(res);
    } catch (err) {
      if (requestId !== latestRequestRef.current) return;
      console.error("Error al listar usuarios: ", err);
      showMessage("Error al obtener la lista de usuarios", {
        color: "red",
        showTime: 3000,
        title: "Error",
        type: "float",
      });
    }
  }, [showMessage]);

  const { openModal } = useModals();

  const tableBoxRef = useRef<HTMLDivElement | null>(null);

  useEffect(() => {
    const closeUserOptions = (event: PointerEvent) => {
      if (!tableBoxRef) return;

      const target = event.target as Node;

      if (!tableBoxRef.current?.contains(target)) {
        setUserOptionsOpen("");
      }
    };

    document.addEventListener("pointerdown", closeUserOptions);

    return () => document.removeEventListener("pointerdown", closeUserOptions);
  }, []);

  useEffect(() => {
    void cargarUsuarios();
    const latestRequest = latestRequestRef;
    return () => {
      latestRequest.current++;
    };
  }, [cargarUsuarios]);

  const handleChangeSearch = (query: string) => {
    setCurrentPage(1);
    setSearchQuery(query);
  };

  const handleChangePage = (page: number) => {
    setCurrentPage(page);
  };

  useEffect(() => {
    listarRoles()
      .then(setRoles)
      .catch((err) => {
        console.error("Error al listar roles: ", err);
        showMessage("Error al obtener la lista de roles", {
          color: "red",
          showTime: 3000,
          title: "Error",
          type: "float",
        });
      });
  }, [showMessage]);

  const handleRoleChange = (roleId: string) => {
    setCurrentPage(1);
    setRoleFilter(roleId);
  };

  const handleDeleteUser = async (
    userId: string,
    username: string,
  ) => {
    if (deletingUserRef.current) return;

    const confirmed = window.confirm(
      `¿Estás seguro de que deseas eliminar la cuenta de ${username}? Esta acción no se puede deshacer.`,
    );

    if (!confirmed) return;

    deletingUserRef.current = true;
    setDeletingUser(true);

    try {
      await eliminarUsuario(userId);

      // Invalida cualqueir carga de usuarios que siga pendiente.
      latestRequestRef.current += 1;

      setUsers((currentUsers) =>
        currentUsers.filter((user) => user.id !== userId),
      );

      setUserOptionsOpen("");

      showMessage(`La cuenta de ${username} fue eliminada correctamente.`, {
        color: "green",
        showTime: 3000,
        title: "Usuario eliminado",
        type: "float",
      });
    } catch (error) {
      console.log("Error al eliminar usuario:",error);

      showMessage(
        error instanceof Error
          ? error.message
          : "No se pudo eliminar la cuenta.",
        {
          color: "red",
          showTime: 4000,
          title: "Error al eliminar",
          type: "float",
        },
      );
    } finally {
      deletingUserRef.current = false;
      setDeletingUser(false);
    }
  };

  return (
    <ColSection
      title="Usuarios"
      subtitle={`${usersFilter.length} cuentas de personal`}
      className="gap-4 flex-1 min-h-0"
      headerActions={
        <Button
          icon={<BiPlus />}
          title="Agregar personal"
          variant="primary"
          onClick={() =>
            openModal(
              "Invitar personal autorizado",
              {
                roles:
                  roles
                    ?.map((role) => role.nombre) ?? null,
                onRoleChanged: (updatedUser) => {
                  if (usersRef.current.some((user) => user.id === updatedUser.id)) {
                    setUsers((currentUsers) =>
                      currentUsers.map((user) =>
                        user.id === updatedUser.id
                          ? { ...user, rol_name: updatedUser.rol_name }
                          : user,
                      ),
                    );
                  } else {
                    void cargarUsuarios();
                  }
                },
              },
              { fullFocus: true },
            )
          }
        />
      }
      footerElement={
        <FooterUsersView
          userLenght={usersFilter.length}
          onChangePage={handleChangePage}
          currentPage={safePage}
          pageSize={pageSize}
        />
      }
    >
      <RowSection className="gap-4">
        <SegmentedTabs>
          <TabItem tabTitle="Personal Autorizado" />
        </SegmentedTabs>
        <SearchBar
          onChangeQuery={handleChangeSearch}
          placeholder="Buscar por nombre o correo electrónico"
        />
        <FilterSelected
          label="Rol"
          options={rolesOptions}
          value={roleFilter}
          onChangeOption={handleRoleChange}
        />
      </RowSection>
      <SubSection
        ref={tableBoxRef}
        className="flex-col flex-1 min-h-0 justify-between h-fit"
      >
        {usersFilter.length !== 0 ? (
          <Table
            maxh="35rem"
            headers={[
              {
                title: "Usuario",
              },
              {
                title: "Rol",
              },
              {
                title: "Reportes",
              },
              {
                title: "",
              }
            ]}
            format="col"
          >
            {usersFilter
              .slice((safePage - 1) * pageSize, safePage * pageSize)
              .map((user) => (
                <TRow key={getUserKey(user.username, user.email)}>
                  <TCell>
                    <UserCard username={user.username} email={user.email} />
                  </TCell>
                  <TCell>
                    <ColorBadge
                      color={roleColor(user.rol_name)}
                      text={roleLabel(user.rol_name)}
                    />
                  </TCell>
                  <TCell>
                    <SimpleStatistics
                      statistics={String(user.reportes_count)}
                    />
                  </TCell>

                  {getUserKey(user.username, user.email) !== userOptionsOpen ? (
                    <TCell className="flex items-center justify-center w-full">
                      <TdButton
                        ariaLabel={`Más opciones para ${user.username}`}
                        content={{
                          icon: <IoIosMore />,
                        }}
                        onClick={() =>
                          setUserOptionsOpen(
                            getUserKey(user.username, user.email),
                          )
                        }
                      />
                    </TCell>
                  ) : (
                    <TCell className="flex flex-row items-center justify-center w-full">
                    {/**
                     * 
                      <TdButton
                        ariaLabel={`Editar ${user.username}`}
                        content={{
                          icon: <FaUserEdit className="text-brand" />,
                        }}
                      />
                     */}
                     {user.rol_name === EXCLUDED_ROLE && (
                       <TdButton
                         ariaLabel={`Eliminar ${user.username}`}
                         content={{
                           icon: <FaUserMinus className="text-danger" />,
                         }}
                         onClick={() => handleDeleteUser(user.id, user.username)}
                       />
                     )}
                    </TCell>
                  )}
                </TRow>
              ))}
          </Table>
        ) : (
          <span className="text-body font-normal text-ink-muted">
            Sin resultados
          </span>
        )}
      </SubSection>
    </ColSection>
  );
}
