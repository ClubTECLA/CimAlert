import { createPortal } from "react-dom";
import {
  useEffect,
  useId,
  useLayoutEffect,
  useRef,
  useState,
  type FormEvent,
  type KeyboardEvent,
  type RefObject,
} from "react";
import { FiUser, FiX } from "react-icons/fi";
import { IoChevronDown, IoPaperPlaneOutline } from "react-icons/io5";
import Button from "@/components/ui/Button";
import ColSection from "@/components/layout/ColSection";
import Input from "@/components/ui/Input";
import RowSection from "@/components/layout/RowSection";
import SubSection from "@/components/layout/SubSection";
import { SysMessage, useSysMessage } from "@/components/ui/SysMessageContext";
import useModals from "@/panels/useModals";
import { roleLabel } from "@/lib/roles";
import { esCuentaAdministradoraProtegida } from "../adminProtection";
import type {
  ApiBuscarUsuarioResponse,
  ApiCambiarRolResponse,
  ApiListarUsuariosResponse,
} from "@/types/api-types";
import {
  buscarUsuarioPorCorreo,
  cambiarRolUsuario,
  listarRoles,
  listarUsuarios,
} from "../usuarios.services";

interface InvitePersonnelModalProps {
  roles: string[] | null;
  onRoleChanged: (user: ApiCambiarRolResponse) => void;
}

const authorizedDomains = ["tijuana.gob.mx", "pc.bc.gob.mx"];
const emailPattern = /^[^\s@]+@[^\s@]+\.[^\s@]+$/;
const suggestionLimit = 6;
// La cuenta definida en ADMIN_EMAIL / ADMIN_USERNAME no puede perder su rol
// desde la web: el backend no lo impide, así que se bloquea aquí.
const protectedAccountMessage =
  "No puedes cambiar el rol de la cuenta administradora protegida.";

type SuggestionField = "name" | "email";
type UserLookup =
  | { email: string; status: "loading" | "not-found" | "error" }
  | { email: string; status: "found"; user: ApiBuscarUsuarioResponse };

function normalizeSearchValue(value: string) {
  return value
    .normalize("NFD")
    .replace(/[\u0300-\u036f]/g, "")
    .toLocaleLowerCase("es-MX");
}

function isAuthorizedEmail(email: string) {
  const domain = email.trim().toLowerCase().split("@").pop();
  // POR AHORA NO SE SABE SI SE USARÁN CORREOS ESPECÍFICOS
  // Se hará que siempre mande true para no eliminar la función
  // así si piden solo dominios autorizados simplemente se quite el true 
  // y se agreguen los dominios
  return domain !== undefined && authorizedDomains.includes(domain) || true;
}

interface UserSuggestionsProps {
  id: string;
  anchorRef: RefObject<HTMLDivElement | null>;
  users: ApiListarUsuariosResponse;
  activeIndex: number;
  onSelect: (user: ApiListarUsuariosResponse[number]) => void;
}

function UserSuggestions({
  id,
  anchorRef,
  users,
  activeIndex,
  onSelect,
}: UserSuggestionsProps) {
  const menuRef = useRef<HTMLDivElement>(null);

  useLayoutEffect(() => {
    const updatePosition = () => {
      const anchor = anchorRef.current?.getBoundingClientRect();
      const menu = menuRef.current;
      if (!anchor || !menu) return;

      const gutter = 8;
      const gap = 4;
      const viewportWidth =
        document.documentElement.clientWidth || window.innerWidth;
      const viewportHeight =
        document.documentElement.clientHeight || window.innerHeight;
      const width = Math.min(anchor.width, viewportWidth - gutter * 2);
      menu.style.width = `${width}px`;
      menu.style.maxWidth = `${Math.max(0, viewportWidth - gutter * 2)}px`;

      const menuHeight = menu.scrollHeight;
      const spaceBelow = Math.max(
        0,
        viewportHeight - anchor.bottom - gap - gutter,
      );
      const spaceAbove = Math.max(0, anchor.top - gap - gutter);
      const openAbove = menuHeight > spaceBelow && spaceAbove > spaceBelow;
      const availableHeight = openAbove ? spaceAbove : spaceBelow;
      const maxHeight = Math.min(
        menuHeight,
        availableHeight,
        Math.max(0, viewportHeight - gutter * 2),
      );
      menu.style.maxHeight = `${maxHeight}px`;

      const visibleHeight = Math.min(menuHeight, maxHeight);
      const preferredTop = openAbove
        ? anchor.top - gap - visibleHeight
        : anchor.bottom + gap;
      const top = Math.max(
        gutter,
        Math.min(preferredTop, viewportHeight - gutter - visibleHeight),
      );
      const maxLeft = Math.max(gutter, viewportWidth - gutter - width);
      const left = Math.min(Math.max(gutter, anchor.left), maxLeft);

      menu.style.top = `${top}px`;
      menu.style.left = `${left}px`;
      menu.style.visibility = "visible";
    };

    updatePosition();
    window.addEventListener("resize", updatePosition);
    window.addEventListener("scroll", updatePosition, true);

    const observer = new ResizeObserver(updatePosition);
    if (anchorRef.current) observer.observe(anchorRef.current);
    if (menuRef.current) observer.observe(menuRef.current);

    return () => {
      window.removeEventListener("resize", updatePosition);
      window.removeEventListener("scroll", updatePosition, true);
      observer.disconnect();
    };
  }, [anchorRef, users.length]);

  // Mantiene visible la opción resaltada al navegar con flechas.
  useEffect(() => {
    if (activeIndex < 0) return;
    document
      .getElementById(`${id}-option-${activeIndex}`)
      ?.scrollIntoView({ block: "nearest" });
  }, [activeIndex, id]);

  return createPortal(
    <SubSection
      ref={menuRef}
      id={id}
      role="listbox"
      // Evita que el input pierda el foco (y cierre la lista) al hacer clic
      // en una opción o al arrastrar la barra de scroll del listbox.
      onMouseDown={(event) => event.preventDefault()}
      className="fixed z-[1000] max-h-56 flex-col overflow-y-auto rounded-2xl border border-line bg-surface p-1 shadow-float"
      style={{
        top: 0,
        left: 0,
        width: "max-content",
        maxWidth: "calc(100vw - 1rem)",
        visibility: "hidden",
      }}
    >
      {users.map((user, index) => (
        <SubSection
          key={user.id}
          id={`${id}-option-${index}`}
          as="button"
          type="button"
          role="option"
          tabIndex={-1}
          aria-selected={index === activeIndex}
          onClick={() => onSelect(user)}
          className={`w-full flex-col items-start gap-0.5 rounded-xl px-3 py-2 text-left hover:bg-subtle focus-visible:outline-2 focus-visible:outline-brand ${
            index === activeIndex ? "bg-subtle" : ""
          }`}
        >
          <span className="font-semibold text-ink">{user.username}</span>
          {user.email && (
            <span className="text-sm text-ink-muted">{user.email}</span>
          )}
        </SubSection>
      ))}
    </SubSection>,
    document.body,
  );
}

export default function InvitePersonnelModal({
  roles,
  onRoleChanged,
}: InvitePersonnelModalProps) {
  const { closeModal } = useModals();
  const { showMessage, cleanMessage } = useSysMessage();
  const nameSuggestionsId = useId();
  const emailSuggestionsId = useId();
  const nameFieldRef = useRef<HTMLDivElement>(null);
  const emailFieldRef = useRef<HTMLDivElement>(null);
  // Recuerda si el mensaje inline visible es el de protección, para no limpiar
  // mensajes ajenos (por ejemplo, el aviso flotante de éxito) al desmontar.
  const showingProtectionRef = useRef(false);
  const [loadedRoles, setLoadedRoles] = useState<string[] | null>(null);
  const availableRoles = roles ?? loadedRoles;
  const [users, setUsers] = useState<ApiListarUsuariosResponse>([]);
  const [name, setName] = useState("");
  const [email, setEmail] = useState("");
  const [role, setRole] = useState("");
  const [activeSuggestion, setActiveSuggestion] =
    useState<SuggestionField | null>(null);
  const [userLookup, setUserLookup] = useState<UserLookup | null>(null);
  const [submitting, setSubmitting] = useState(false);
  const [highlightedIndex, setHighlightedIndex] = useState(-1);

  useEffect(() => {
    let cancelled = false;
    listarUsuarios()
      .then((response) => {
        if (!cancelled) setUsers(response);
      })
      .catch((error: unknown) => {
        if (cancelled) return;
        console.error("Error al listar usuarios para sugerencias:", error);
        showMessage("No se pudieron cargar las sugerencias de usuarios.", {
          color: "red",
          showTime: 3000,
          title: "Error",
          type: "float",
        });
      });

    return () => {
      cancelled = true;
    };
  }, [showMessage]);

  useEffect(() => {
    if (roles !== null) return;

    let cancelled = false;
    listarRoles()
      .then((response) => {
        if (!cancelled) {
          setLoadedRoles(
            response
              .map((item) => item.nombre)
              .filter((name) => name !== "ciudadano"),
          );
        }
      })
      .catch((error: unknown) => {
        if (cancelled) return;
        console.error("Error al listar roles para invitación:", error);
        setLoadedRoles([]);
        showMessage("No se pudieron cargar los roles disponibles.", {
          color: "red",
          showTime: 3000,
          title: "Error",
          type: "float",
        });
      });

    return () => {
      cancelled = true;
    };
  }, [roles, showMessage]);

  const normalizedEmail = email.trim().toLowerCase();
  useEffect(() => {
    if (
      !emailPattern.test(normalizedEmail) ||
      !isAuthorizedEmail(normalizedEmail)
    ) {
      return;
    }

    let cancelled = false;
    const timeoutId = window.setTimeout(() => {
      setUserLookup({ email: normalizedEmail, status: "loading" });
      buscarUsuarioPorCorreo(normalizedEmail)
        .then((user) => {
          if (!cancelled) {
            setUserLookup({ email: normalizedEmail, status: "found", user });
            setName(user.username);
          }
        })
        .catch((error: unknown) => {
          if (cancelled) return;
          if (
            typeof error === "object" &&
            error !== null &&
            "status" in error &&
            error.status === 404
          ) {
            setUserLookup({ email: normalizedEmail, status: "not-found" });
            return;
          }

          console.error("Error al buscar usuario por correo:", error);
          setUserLookup({ email: normalizedEmail, status: "error" });
          showMessage("No se pudo verificar el correo del usuario.", {
            color: "red",
            showTime: 3000,
            title: "Error",
            type: "float",
          });
        });
    }, 350);

    return () => {
      cancelled = true;
      window.clearTimeout(timeoutId);
    };
  }, [normalizedEmail, showMessage]);

  const selectedRole = availableRoles?.includes(role)
    ? role
    : availableRoles?.includes("moderador")
      ? "moderador"
      : (availableRoles?.[0] ?? "");
  const currentLookup =
    userLookup?.email === normalizedEmail ? userLookup : null;
  // Se protege tanto al usuario ya encontrado por correo como a lo que haya
  // escrito el administrador, para bloquear antes de que termine la búsqueda.
  const accountBeingEdited =
    currentLookup?.status === "found"
      ? currentLookup.user
      : { username: name, email };
  const isProtectedTarget = esCuentaAdministradoraProtegida(accountBeingEdited);

  useEffect(() => {
    if (isProtectedTarget) {
      showingProtectionRef.current = true;
      showMessage(protectedAccountMessage, {
        color: "red",
        showTime: null,
        title: "Cuenta protegida",
        type: "inline",
      });
      return;
    }

    if (showingProtectionRef.current) {
      showingProtectionRef.current = false;
      cleanMessage();
    }
  }, [isProtectedTarget, showMessage, cleanMessage]);

  // Al cerrar el modal, quita el aviso inline para que no reaparezca al volver
  // a abrirlo (el estado de los mensajes es global).
  useEffect(() => {
    return () => {
      if (showingProtectionRef.current) {
        showingProtectionRef.current = false;
        cleanMessage();
      }
    };
  }, [cleanMessage]);

  const nameQuery = normalizeSearchValue(name.trim());
  const emailQuery = normalizeSearchValue(email.trim());
  const nameSuggestions =
    activeSuggestion === "name" && nameQuery
      ? users
          .filter((user) =>
            normalizeSearchValue(user.username).includes(nameQuery),
          )
          .slice(0, suggestionLimit)
      : [];
  const emailSuggestions =
    activeSuggestion === "email" && emailQuery
      ? users
          .filter(
            (user) =>
              user.email &&
              normalizeSearchValue(user.email).includes(emailQuery),
          )
          .slice(0, suggestionLimit)
      : [];

  const selectUser = (user: ApiListarUsuariosResponse[number]) => {
    setName(user.username);
    setEmail(user.email ?? "");
    setActiveSuggestion(null);
    setHighlightedIndex(-1);
  };

  const closeSuggestions = () => {
    setActiveSuggestion(null);
    setHighlightedIndex(-1);
  };

  const handleSuggestionKeyDown =
    (field: SuggestionField) => (event: KeyboardEvent<HTMLInputElement>) => {
      const list = field === "name" ? nameSuggestions : emailSuggestions;
      if (list.length === 0) return;

      switch (event.key) {
        case "ArrowDown":
          event.preventDefault();
          setHighlightedIndex((i) => (i + 1) % list.length);
          break;
        case "ArrowUp":
          event.preventDefault();
          setHighlightedIndex((i) => (i <= 0 ? list.length - 1 : i - 1));
          break;
        case "Enter": {
          const user =
            highlightedIndex >= 0 && highlightedIndex < list.length
              ? list[highlightedIndex]
              : undefined;
          if (user) {
            // Evita enviar el formulario al elegir una sugerencia.
            event.preventDefault();
            selectUser(user);
          }
          break;
        }
        case "Escape":
          event.preventDefault();
          closeSuggestions();
          break;
      }
    };

  const activeDescendantFor = (field: SuggestionField) => {
    const list = field === "name" ? nameSuggestions : emailSuggestions;
    const id = field === "name" ? nameSuggestionsId : emailSuggestionsId;
    return list.length > 0 &&
      highlightedIndex >= 0 &&
      highlightedIndex < list.length
      ? `${id}-option-${highlightedIndex}`
      : undefined;
  };

  const handleSubmit = async (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault();
    if (submitting) return;

    if (isProtectedTarget) {
      showingProtectionRef.current = true;
      showMessage(protectedAccountMessage, {
        color: "red",
        showTime: null,
        title: "Cuenta protegida",
        type: "inline",
      });
      return;
    }

    if (!isAuthorizedEmail(email)) {
      showMessage("Usa un correo de tijuana.gob.mx o pc.bc.gob.mx.", {
        color: "red",
        showTime: 3000,
        title: "Dominio no autorizado",
        type: "float",
      });
      return;
    }

    if (currentLookup?.status !== "found" || !selectedRole) return;

    setSubmitting(true);
    try {
      const updatedUser = await cambiarRolUsuario(currentLookup.user.id, {
        rol: selectedRole,
      });
      onRoleChanged(updatedUser);
      closeModal();
      showMessage("El rol del usuario se actualizó correctamente.", {
        color: "green",
        showTime: 3000,
        title: "Rol actualizado",
        type: "float",
      });
    } catch (error) {
      console.error("Error al cambiar el rol del usuario:", error);
      showMessage(
        error instanceof Error
          ? error.message
          : "No se pudo completar la asignación del rol.",
        {
          color: "red",
          showTime: 4000,
          title: "No se pudo actualizar el rol",
          type: "float",
        },
      );
    } finally {
      setSubmitting(false);
    }
  };

  const emailDescription =
    currentLookup?.status === "loading"
      ? "Buscando usuario..."
      : currentLookup?.status === "found"
        ? `Usuario encontrado: ${currentLookup.user.username}`
        : currentLookup?.status === "not-found"
          ? "No se encontró un usuario con este correo."
          : currentLookup?.status === "error"
            ? "No se pudo verificar el correo. Inténtalo de nuevo."
            : "Solo dominios autorizados: tijuana.gob.mx, pc.bc.gob.mx (EN PROGRESO)";

  return (
    <SubSection
      as="div"
      role="dialog"
      aria-modal="true"
      aria-labelledby="invite-personnel-title"
      className="w-[min(48rem,calc(100vw-2rem))] overflow-hidden rounded-[2rem] bg-surface shadow-float"
    >
      <form
        onSubmit={handleSubmit}
        autoComplete="off"
        className="flex w-full flex-col"
      >
        <ColSection className="w-full">
          <RowSection className="items-start gap-4 px-6 pt-6">
            <SubSection
              as="span"
              aria-hidden="true"
              className="size-16 shrink-0 items-center justify-center rounded-2xl bg-brand-subtle text-3xl text-brand"
            >
              <FiUser />
            </SubSection>
            <SubSection className="min-w-0 flex-1 flex-col gap-1">
              <h2
                id="invite-personnel-title"
                className="text-2xl font-bold text-ink"
              >
                Agregar personal autorizado
              </h2>
              <p className="text-base text-ink-muted">
                Selecciona un usuario existente y asígnale el rol
                correspondiente.
              </p>
            </SubSection>
            <Button
              icon={<FiX />}
              ariaLabel="Cerrar"
              onClick={closeModal}
              disabled={submitting}
              className="size-12 rounded-full bg-subtle text-ink-muted hover:bg-line"
            />
          </RowSection>

          <ColSection className="w-full gap-2 px-6 py-5">
            <SysMessage />
            <SubSection ref={nameFieldRef} className="relative w-full flex-col">
              <Input
                label="Nombre completo"
                name="invite-name"
                autoComplete="off"
                value={name}
                onChange={(event) => {
                  setName(event.target.value);
                  setEmail("");
                  setActiveSuggestion("name");
                  setHighlightedIndex(-1);
                }}
                onKeyDown={handleSuggestionKeyDown("name")}
                onBlur={closeSuggestions}
                aria-activedescendant={activeDescendantFor("name")}
                placeholder="Nombre y apellidos"
                required
                role="combobox"
                aria-expanded={nameSuggestions.length > 0}
                aria-controls={
                  nameSuggestions.length > 0 ? nameSuggestionsId : undefined
                }
                aria-autocomplete="list"
                format="col"
              />
              {nameSuggestions.length > 0 && (
                <UserSuggestions
                  id={nameSuggestionsId}
                  anchorRef={nameFieldRef}
                  users={nameSuggestions}
                  activeIndex={highlightedIndex}
                  onSelect={selectUser}
                />
              )}
            </SubSection>
            <SubSection ref={emailFieldRef} className="relative w-full flex-col">
              <Input
                label="Correo institucional"
                type="email"
                name="invite-email"
                autoComplete="off"
                value={email}
                onChange={(event) => {
                  setEmail(event.target.value);
                  setName("");
                  setActiveSuggestion("email");
                  setHighlightedIndex(-1);
                }}
                onKeyDown={handleSuggestionKeyDown("email")}
                onBlur={closeSuggestions}
                aria-activedescendant={activeDescendantFor("email")}
                placeholder="nombre@tijuana.gob.mx"
                description={emailDescription}
                required
                role="combobox"
                aria-expanded={emailSuggestions.length > 0}
                aria-controls={
                  emailSuggestions.length > 0 ? emailSuggestionsId : undefined
                }
                aria-autocomplete="list"
                format="col"
              />
              {emailSuggestions.length > 0 && (
                <UserSuggestions
                  id={emailSuggestionsId}
                  anchorRef={emailFieldRef}
                  users={emailSuggestions}
                  activeIndex={highlightedIndex}
                  onSelect={selectUser}
                />
              )}
            </SubSection>
            <SubSection className="w-full flex-col gap-1.5 px-2">
              <label
                htmlFor="invite-personnel-role"
                className="text-base font-bold text-ink"
              >
                Rol
              </label>
              <SubSection className="relative w-full">
                <select
                  id="invite-personnel-role"
                  name="role"
                  value={selectedRole}
                  onChange={(event) => setRole(event.target.value)}
                  disabled={!availableRoles?.length}
                  required
                  className="h-[3.75rem] w-full appearance-none rounded-full border border-line-strong bg-surface px-4 pr-12 text-base text-ink outline-none focus:border-brand focus:ring-1 focus:ring-brand disabled:opacity-60"
                >
                  {availableRoles?.length ? (
                    availableRoles.map((roleName) => (
                      <option key={roleName} value={roleName}>
                        {roleLabel(roleName)}
                      </option>
                    ))
                  ) : (
                    <option value="">
                      {availableRoles === null
                        ? "Cargando roles..."
                        : "Sin roles disponibles"}
                    </option>
                  )}
                </select>
                <IoChevronDown
                  aria-hidden="true"
                  className="pointer-events-none absolute right-5 top-1/2 -translate-y-1/2 text-xl text-ink-muted"
                />
              </SubSection>
            </SubSection>
            {/*
            <SubSection className="w-full items-center gap-3 px-2 py-1">
              <input
                id="invite-personnel-two-factor"
                type="checkbox"
                className="size-6 shrink-0 accent-brand"
              />
              <label
                htmlFor="invite-personnel-two-factor"
                className="text-base text-ink-muted"
              >
                Pedir verificación en dos pasos (recomendado)
              </label>
            </SubSection>
            */}
          </ColSection>
        </ColSection>

        <RowSection
          arrangementSubsections="toLeft"
          className="gap-3 bg-subtle px-6 py-4"
        >
          <Button title="Cancelar" size="lg" onClick={closeModal} disabled={submitting} />
          <Button
            title={submitting ? "Completando..." : "Completar"}
            icon={<IoPaperPlaneOutline />}
            variant="primary"
            size="lg"
            type="submit"
            disabled={
              !availableRoles?.length ||
              currentLookup?.status !== "found" ||
              isProtectedTarget ||
              submitting
            }
          />
        </RowSection>
      </form>
    </SubSection>
  );
}