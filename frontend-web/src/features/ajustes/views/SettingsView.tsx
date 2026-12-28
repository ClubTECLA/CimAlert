import { FiLayers } from "react-icons/fi";
import ColSection from "@/components/layout/ColSection";
import RowSection from "@/components/layout/RowSection";
import { SideNav, SideNavItem } from "@/components/ui/SideNav";
import { useEffect, useRef, useState } from "react"; // Agregar type ChangeEvent para codigo comentado
import { LuShieldCheck } from "react-icons/lu";
import SubsectionTitle from "@/components/ui/SubsectionTitle";
import Button from "@/components/ui/Button";
import { BiPlus } from "react-icons/bi";
import {
  SimpleStatistics,
  SimpleText,
  Table,
  TdButton,
  TCell,
  TRow,
} from "@/components/ui/Tables"; //Importar Checkbox para codigo comentado
import { GoPencil } from "react-icons/go";
import type { ApiIncidente, ApiRol, ApiListarRolesResponse } from "@/types/api-types";
import CategoryForm from "@/features/categorias/components/CategoryForm";
import { iconColorOn } from "@/features/reportes/reportFormat";
import CategoryIcon from "@/features/categorias/components/CategoryIcon";
import SubSection from "@/components/layout/SubSection";
import type { subsectionProps } from "@/types/utils-types";
import { listarIncidentes } from "@/features/categorias/incidentes.services";
import { roleLabel } from "@/lib/roles";
import { listarRoles } from "@/features/usuarios/usuarios.services";
import { useSysMessage } from "@/components/ui/SysMessageContext";
import { MdDeleteForever } from "react-icons/md";
import useModals from "@/panels/useModals";
import RoleForm from '../components/RoleForm';

// Cambiar a true cuando exista DELETE /incidentes/{id}
const CAN_DELETE_INCIDENTS = false;
const ROLES_PROTEGIDOS = ["admin", "ciudadano"];

function CategoriesSection({ debug }: subsectionProps) {
  const { showMessage } = useSysMessage();
  const { openModal } = useModals();
  const [categories, setCategories] = useState<ApiIncidente[]>([]);
  const [openForm, setOpenForm] = useState(false);
  const [selectedCategory, setSelectedCategory] = useState<ApiIncidente | null>(
    null,
  );
  const [categoryReloadGeneration, setCategoryReloadGeneration] = useState(0);
  const categoryReloadGenerationRef = useRef(0);
  const [isLoadingCategories, setIsLoadingCategories] = useState(true);
  const editorSessionRef = useRef(0);
  const [editorSession, setEditorSession] = useState(0);

  const requestCategoryReload = () => {
    const nextGeneration = categoryReloadGenerationRef.current + 1;
    categoryReloadGenerationRef.current = nextGeneration;
    setCategoryReloadGeneration(nextGeneration);
    setIsLoadingCategories(true);
  };

  const openCategoryForm = (category: ApiIncidente | null) => {
    const nextSession = editorSessionRef.current + 1;
    editorSessionRef.current = nextSession;
    setEditorSession(nextSession);
    setSelectedCategory(category);
    setOpenForm(true);
  };

  useEffect(() => {
    const generation = categoryReloadGeneration;
    let isCurrentRequest = true;

    const isLatestRequest = () =>
      isCurrentRequest && generation === categoryReloadGenerationRef.current;

    const fetchCategories = async () => {
      try {
        const res = await listarIncidentes({ incluir_inactivos: true });
        if (!isLatestRequest()) return;
        setCategories(res);
      } catch (err) {
        if (!isLatestRequest()) return;
        console.error(err);
        showMessage("Error al cargar las categorias", {
          color: "red",
          showTime: 3000,
          title: "Error",
        });
      } finally {
        if (isLatestRequest()) setIsLoadingCategories(false);
      }
    };
    void fetchCategories();

    return () => {
      isCurrentRequest = false;
    };
  }, [categoryReloadGeneration, showMessage]);

/*   const handleChangeIsActive = (e: ChangeEvent<HTMLInputElement>) => {
    setCategories((prev) =>
      prev.map((c) =>
        c.id.toString() === e.target.id
          ? { ...c, esta_activo: e.target.checked }
          : c,
      ),
    ); 

    //change esta_activo in db(send complete incident)
  }; */

  return (
    <ColSection
      arrangementSubsections="between"
      className="min-h-0 min-w-0 w-full gap-2"
      debug={debug}
    >
      <SubSection className="shrink-0 gap-3 p-2 flex-row justify-between w-full">
        <SubsectionTitle
          title="Categorias de incidentes"
          format="col"
          description={
            "Lo que el ciudadano puede elegir al reportar · " +
            categories.filter((c) => c.esta_activo).length +
            " activas, " +
            categories.filter((c) => !c.esta_activo).length +
            " inactivas"
          }
        />
        <Button
          title="Nueva categoria"
          variant="primary"
          format="both-fit"
          icon=<BiPlus />
          onClick={() => openCategoryForm(null)}
        />
      </SubSection>
      <RowSection className="min-h-0 min-w-0 w-full max-w-full flex-1 flex-col items-stretch gap-2 overflow-y-auto sm:flex-row sm:items-start sm:overflow-x-auto">
        <SubSection
          format={"nothing"}
          className="min-w-0 w-fit max-w-full overflow-x-hidden"
          aria-busy={isLoadingCategories}
        >
          <Table
            format="col"
            headers={[
              {
                title: "Categoria",
              },
              {
                title: "Etiquetas",
              },
/*               {
                title: "Reportes 30 D",
              },
              {
                title: "Activa",
              }, */
            ]}
          >
            {categories.map((c) => (
              <TRow key={c.id}>
                <SimpleText
                  icon={
                    <span
                      className="flex size-7 items-center justify-center rounded-full text-white"
                      style={{ background: c.color, color: iconColorOn(c.color) }}
                    >
                      <CategoryIcon icono={c.icono} className="size-4" />
                    </span>
                  }
                  text={c.etiqueta}
                />
                <SimpleStatistics statistics={c.tags?.length ?? 0} />
                {/* <SimpleStatistics statistics="N/A" /> */}
                <TCell className="flex flex-row items-center justify-end p-2">
{/*                   <Checkbox
                    id={`${c.id}`}
                    name={c.etiqueta}
                    checked={c.esta_activo}
                    onChange={(e) => handleChangeIsActive(e)}
                  /> */}
                  <TdButton
                    ariaLabel={`Editar ${c.etiqueta}`}
                    content={{
                      icon: <GoPencil />,
                    }}
                    onClick={() => {
                      openCategoryForm(c);
                    }}
                  />
                  {CAN_DELETE_INCIDENTS && (
                    <TdButton
                      ariaLabel={`Eliminar ${c.etiqueta}`}
                      content={{
                        icon: <MdDeleteForever />,
                      }}
                      onClick={() => {
                        openModal(
                          "Confirmar eliminación de incidente",
                          {
                            incident: { id: c.id, etiqueta: c.etiqueta },
                            onDeleted: (incidentId) => {
                              setCategories((prev) =>
                                prev.filter(
                                  (category) => category.id !== incidentId,
                                ),
                              );
                              requestCategoryReload();
                            },
                          },
                          { fullFocus: true },
                        );
                      }}
                    />
                  )}
                </TCell>
              </TRow>
            ))}
          </Table>
        </SubSection>
        {openForm && (
          <CategoryForm
            key={`${selectedCategory ? `edit-${selectedCategory.id}` : "create"}-${editorSession}`}
            format="col"
            category={selectedCategory}
            onClose={() => {
              if (editorSession !== editorSessionRef.current) return;
              const nextSession = editorSessionRef.current + 1;
              editorSessionRef.current = nextSession;
              setEditorSession(nextSession);
              setOpenForm(false);
            }}
            onSaveCategory={requestCategoryReload}
          />
        )}
      </RowSection>
    </ColSection>
  );
}

function RolesSection({ debug }: subsectionProps) {
  const { showMessage } = useSysMessage();
  const [roles, setRoles] = useState<ApiListarRolesResponse | null>(null);
  const [openForm, setOpenForm] = useState(false);
  const [reloadGeneration, setReloadGeneration] = useState(0);
  const { openModal } = useModals();
  const [selectedRole, setSelectedRole] = useState<ApiRol | null>(null);
  const [isLoadingRoles, setIsLoadingRoles] = useState(true);
  const [rolesLoadError, setRolesLoadError] = useState(false);
  const editorSessionRef = useRef(0);
  const [editorSession, setEditorSession] = useState(0);

  useEffect(() => {
    let cancelled = false;

    setIsLoadingRoles(true);
    setRolesLoadError(false);
    
    listarRoles()
      .then((res) => {
        if (cancelled) return;
        setRoles(res);
      })
      .catch((error: unknown) => {
        if (cancelled) return;

        console.error("Error al cargar los roles:", error);

        setRolesLoadError(true);

        showMessage("No se pudieron cargar los roles.", {
          color: "red",
          showTime: 3000,
          title: "Error",
        });
      })
      .finally(() => {
        if (!cancelled) setIsLoadingRoles(false);
      });

    return () => {
      cancelled = true;
    };
  }, [showMessage, reloadGeneration]);

  const openRolForm = (role: ApiRol | null) => {
    if (roles === null || isLoadingRoles || rolesLoadError) return;

    const nextSession = editorSessionRef.current + 1;
    editorSessionRef.current = nextSession;

    setEditorSession(nextSession);
    setSelectedRole(role)
    setOpenForm(true);
  };

  const closeRolForm = (session: number) => {
    if (session !== editorSessionRef.current) return;

    const nextSession = editorSessionRef.current + 1;
    editorSessionRef.current = nextSession;

    setEditorSession(nextSession);
    setSelectedRole(null);
    setOpenForm(false);
  }

  const handleDeleteRole = (role: ApiRol) => {
    openModal(
      "Confirmar eliminación de rol",
      {
        role: {
          id: role.id,
          nombre: role.nombre,
        },
        onDeleted: () => {
          requestRolesReload();
        },
      },
      { fullFocus: true }
    );
  };

  const requestRolesReload = () => {
    setRolesLoadError(false);
    setIsLoadingRoles(true);
    setReloadGeneration((prev) => prev + 1);
  };

  return (
    <ColSection
      arrangementSubsections="between"
      className="min-h-0 min-w-0 w-full gap-2"
      debug={debug}
    >
      <SubSection className="shrink-0 gap-3 p-2 flex-row justify-between w-full">
        <SubsectionTitle
          title="Roles"
          format="col"
          description="Roles del sistema · para asignarlos, usa Usuarios → Agregar personal"
        />
        <Button
          title="Nuevo rol"
          variant="primary"
          format="both-fit"
          icon=<BiPlus />
          disabled={roles === null || isLoadingRoles || rolesLoadError}
          onClick={() => openRolForm(null)}
        />
      </SubSection>
      <RowSection className="min-h-0 min-w-0 w-full max-w-full flex-1 flex-col items-stretch gap-4 overflow-y-auto sm:flex-row sm:items-start sm:overflow-x-auto">
        <SubSection
          format={"nothing"}
          className="min-w-0 w-fit max-w-full overflow-x-hidden sm:flex-1"
          aria-busy={isLoadingRoles}
        >
          {rolesLoadError ? (
            <div className="flex flex-col gap-3 p-3">
              <p className="text-sm text-ink-muted">
                No se pudieron cargar los roles. Es necesario cargar el catálogo
                antes de crear o editar roles.
              </p>

              <Button
                title="Reintentar"
                variant="primary"
                disabled={isLoadingRoles}
                onClick={requestRolesReload}
              />
            </div>
          ) : isLoadingRoles || roles === null ? (
            <p className="p-3 text-sm text-ink-muted">
              Cargando roles...
            </p>
          ) : (
          <Table format="col" headers={[{ title: "Rol" }, { title: "" }]}>
            {(roles ?? []).map((role) => {
              const isProtected = ROLES_PROTEGIDOS.includes(role.nombre);

              return (
              <TRow key={role.id}>
                <SimpleText 
                  icon={
                    isProtected ? (
                      <LuShieldCheck />
                    ) : undefined
                  } 
                  text={roleLabel(role.nombre)} 
                />

                <TCell className="flex flex-row items-center justify-end p-2">
                  {!isProtected && (
                    <>
                      <TdButton
                        ariaLabel={`Editar ${roleLabel(role.nombre)}`}
                        content={{ icon: <GoPencil /> }}
                        onClick={() => openRolForm(role)}
                      />
                      <TdButton
                        ariaLabel={`Eliminar ${roleLabel(role.nombre)}`}
                        content={{ icon: <MdDeleteForever /> }}
                        onClick={() => handleDeleteRole(role)} 
                      />
                    </>
                  )}
                </TCell>
              </TRow>
              );
            })}
          </Table>
          )
        }
        </SubSection>

        {openForm && roles !== null && (
          <RoleForm
            key={`${selectedRole ? `edit-${selectedRole.id}` : "create"}-${editorSession}`}
            format="col"
            roles={roles}
            selectedRole={selectedRole ?? undefined}
            catalogReady={!isLoadingRoles && !rolesLoadError}
            onClose={() => closeRolForm(editorSession)}
            onSaveRole={() => {
              requestRolesReload();
              closeRolForm(editorSession);
            }}
          />
        )}
      </RowSection>
    </ColSection>
  );
}

const SideNavItems = {
  Categorias: {
    icon: <FiLayers />,
    node: <CategoriesSection />,
  },
  "Roles": {
    icon: <LuShieldCheck />,
    node: <RolesSection />,
  },
};

type nodesName = keyof typeof SideNavItems;

export default function SettingView() {
  const [secSelected, setSecSelected] = useState<nodesName>("Categorias");
  const sideNavItems = Object.keys(SideNavItems) as nodesName[];

  return (
    <RowSection
      title="Ajustes"
      subtitle="Configuración general del sistema · solo administradores"
      debug={false}
      className="h-full min-h-0 min-w-0 gap-2 max-sm:flex-col font-ui"
    >
      <ColSection
        border={["right"]}
        className="max-sm:border-r-0 max-sm:border-b-2 h-full"
      >
        <SideNav format="col">
          {sideNavItems.map((item) => (
            <SideNavItem
              key={item}
              title={item}
              icon={SideNavItems[item].icon}
              isSelected={item === secSelected}
              onClick={() => setSecSelected(item)}
            />
          ))}
        </SideNav>
      </ColSection>
      {SideNavItems[secSelected].node}
    </RowSection>
  );
}
