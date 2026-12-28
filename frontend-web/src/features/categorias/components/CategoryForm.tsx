import type { ApiActualizarIncidenteRequest, ApiCrearIncidenteRequest, ApiIncidente } from "@/types/api-types";
import type { subsectionProps } from "@/types/utils-types";
import SubSection from "@/components/layout/SubSection";
import { FiPlus, FiTrash2 } from "react-icons/fi";
import Input from "@/components/ui/Input";
import { ColorSwatchSelector, CustomColorPickerButton, SwatchItem } from "@/components/ui/ColorSwatchSelector";
import { useEffect, useRef, useState, type ChangeEvent } from "react";
import { categorySlug } from "../categoryName";
import { prepareTags, tagDrafts } from "../categoryTags";
import { subirIcono } from "../iconos.services";
import type { PreparedIcon } from "../prepararIcono";
import { DEFAULT_ICON } from "../systemIcons";
import { iconColorOn } from "@/features/reportes/reportFormat";
import CategoryIcon from "./CategoryIcon";
import IconPicker from "./IconPicker";
import Button from "@/components/ui/Button";
import { useSysMessage, SysMessage } from "@/components/ui/SysMessageContext";
import { actualizarIncidente, crearIncidente, obtenerIncidente } from "@/features/categorias/incidentes.services";

interface CategoryFormProp extends subsectionProps {
    category?: ApiIncidente | null
    onClose?: () => void
    onSaveCategory?: () => void
}

export default function CategoryForm({format, debug, category, onClose, onSaveCategory } : CategoryFormProp) {
    const {showMessage} = useSysMessage();
    const isEdit = !!category;
    const [ submitting, setSubmitting ] = useState(false);
    const [ categoryForEdit, setCategoryForEdit] = useState<ApiIncidente>(
        () => category ?? {
                id: 0,
                nombre: "",
                etiqueta: "",
                color: '#066ed6',
                icono: DEFAULT_ICON,
                tiempo_limite: 0,
                radio: 0,
                tags: [],
                esta_activo: false,
                version_tags: 0
            },
    );

    const handleChangeInputs = (e: ChangeEvent<HTMLInputElement>) => {
        const { name, value } = e.target;
        
        setCategoryForEdit(prev => ({
            ...prev,
            [name]: name === 'radio'
                ? value === '' ? null : Number(value)
                : value,
        }))
    }

    // Icono elegido del equipo; se sube al guardar.
    const [newIcon, setNewIcon] = useState<PreparedIcon | null>(null);
    const [preparingIcon, setPreparingIcon] = useState(false);
    const mounted = useRef(true);
    useEffect(() => {
        mounted.current = true;
        return () => { mounted.current = false; };
    }, []);
    const [baseline, setBaseline] = useState(category);
    const [latest, setLatest] = useState<ApiIncidente | null>(null);
    const [drafts, setDrafts] = useState(() => tagDrafts(category?.tags ?? []));
    const nextKey = useRef(-1);
    const maxTags = baseline ? Math.max(50, baseline.tags.length) : 20;

    const reloadCategory = () => {
        if (!latest) return;
        setBaseline(latest);
        setCategoryForEdit(latest);
        setNewIcon(null);
        setDrafts(tagDrafts(latest.tags));
        setLatest(null);
    };

    const changeTag = (key: number, field: "nombre" | "peso", value: string) => {
        setDrafts(prev => prev.map(tag => tag.key === key ? { ...tag, [field]: value } : tag));
    };

    const handleSubmitForm = async () => {
        // Lo que se escribe es la etiqueta, el texto que ve la gente. El nombre interno sale de ella al crear y ya no cambia.
        const etiqueta = categoryForEdit.etiqueta.trim();
        const nombre = isEdit ? categoryForEdit.nombre : categorySlug(etiqueta);
        if (etiqueta === "" || nombre === "") {
            showMessage("Es necesario que ingreses un nombre para la categoria", {'color': 'red', 'showTime': 3000, 'type': 'inline'});
            return;
        }
        if ([...etiqueta].length > 100) {
            showMessage("El nombre debe tener máximo 100 caracteres", {'color': 'red', 'showTime': 3000, 'type': 'inline'});
            return;
        }
        if (categoryForEdit.radio != null && (!Number.isFinite(categoryForEdit.radio) || categoryForEdit.radio < 0)) {
            showMessage("El radio debe ser un número mayor o igual a 0", {'color': 'red', 'showTime': 3000, 'type': 'inline'});
            return;
        }

        const result = prepareTags(drafts, baseline);
        if (result.error !== undefined) {
            showMessage(result.error, { color: "red", showTime: 4000, type: "inline" });
            return;
        }
        const { removed } = result;
        if (removed.length && !window.confirm(
            "Las siguientes etiquetas también se quitarán de los reportes que las usan: " +
            removed.map(tag => tag.nombre).join(", ") + ". ¿Guardar los cambios?"
        )) return;

        const incidentRequest: Omit<ApiCrearIncidenteRequest, "icono"> = {
            nombre,
            etiqueta,
            tiempo_limite: categoryForEdit.tiempo_limite ?? undefined,
            radio: categoryForEdit.radio ?? undefined,
            esta_activo: isEdit ? categoryForEdit.esta_activo : true,
            color: categoryForEdit.color,
            tags: result.tags
        };

        setSubmitting(true);
        let { icono } = categoryForEdit;
        if (newIcon) {
            try {
                icono = (await subirIcono(newIcon.nombre, newIcon.blob)).clave;
            } catch (error) {
                if (!mounted.current) return;
                showMessage(error instanceof Error ? error.message : "No se pudo subir el icono.", {
                    color: "red", showTime: 5000, type: "inline"
                });
                setSubmitting(false);
                return;
            }
            // Se cerró el formulario durante la subida: la categoría no se guarda.
            if (!mounted.current) return;
            // Ya está en el sistema: si guardar la categoría falla, el siguiente intento no lo vuelve a subir.
            setCategoryForEdit(prev => ({ ...prev, icono }));
            setNewIcon(null);
        }

        try {
            if (isEdit) {
                const updateRequest: ApiActualizarIncidenteRequest = {
                    nombre,
                    etiqueta,
                    tiempo_limite: categoryForEdit.tiempo_limite,
                    radio: categoryForEdit.radio,
                    color: categoryForEdit.color,
                    esta_activo: categoryForEdit.esta_activo,
                    // Solo si se cambió: sin él se conserva el actual, que otro administrador pudo cambiar mientras tanto.
                    ...(icono !== baseline?.icono && { icono }),
                    ...result.update,
                };
                await actualizarIncidente(categoryForEdit.id, updateRequest);
            } else {
                await crearIncidente({ ...incidentRequest, icono });
            }

            showMessage(
                isEdit ? "Categoría editada exitosamente." : "Categoría de incidente creada exitosamente.",
                {'color': 'green', 'showTime': 3000, 'type': 'float'}
            );
            onSaveCategory?.();
            onClose?.();
        } catch (error) {
            const conflict = error instanceof Error && "status" in error && error.status === 409;
            if (conflict && baseline && result.update.version_tags !== undefined) {
                try {
                    const current = await obtenerIncidente(baseline.id);
                    if (current.version_tags !== baseline.version_tags) {
                        setLatest(current);
                        onSaveCategory?.();
                        return;
                    }
                } catch {
                    showMessage("No se pudo consultar la categoría actual. Vuelve a intentarlo.", {
                        color: "red", showTime: 5000, type: "inline"
                    });
                    return;
                }
            }
            showMessage(
                conflict && !isEdit ? "Ya hay una categoría con ese nombre, o que lo tuvo antes. Elige otro." :
                conflict ? error.message : isEdit ? "Error al editar la categoría." : "Error al crear la categoría.",
                {'color': 'red', 'showTime': 3000, 'type': 'inline'}
            );
            return;
        } finally {
            setSubmitting(false);
        }
    }


    return (
        <SubSection
            format={format}
            debug={debug}
            className="
                flex-col items-start 
                justify-center bg-subtle rounded-xl px-2 py-4
                max-w-100 min-w-70
            "
        >  
            <div className="flex flex-row gap-2 items-center justify-center">
                {/* Así se verá en el mapa. */}
                <span
                    className="flex size-12 shrink-0 items-center justify-center rounded-full text-white"
                    style={{ background: categoryForEdit.color, color: iconColorOn(categoryForEdit.color) }}
                >
                    <CategoryIcon icono={categoryForEdit.icono} src={newIcon?.preview} className="size-6" />
                </span>
                <div className="flex flex-col">
                    <span
                        className="text-lg font-bold whitespace-nowrap text-ink"
                    >{category ? "Editar categoria" : "Nueva categoria"}</span>
                    <span 
                        className="
                            whitespace-nowrap font-medium 
                            text-ink-muted
                        "
                    >Aparecera en la app al crearla</span>
                </div>
            </div>
            <SysMessage/>
            {latest && (
                <div role="alert" className="rounded-lg bg-surface p-3 text-sm text-ink">
                    <p>Otra persona cambió las etiquetas. Tus cambios siguen visibles. Copia lo que quieras conservar antes de recargar.</p>
                    <button type="button" className="mt-2 font-semibold underline" onClick={reloadCategory}>
                        Descartar mis cambios y cargar la versión actual
                    </button>
                </div>
            )}
            {/* El selector guarda su propia selección: con otra key se reinicia al cargar la versión actual. */}
            <ColorSwatchSelector
                key={baseline?.version_tags}
                format='row'
                onChangeColor={(color) => setCategoryForEdit(prev => ({ ...prev, color }))}
                title="Color en el mapa"
            >
                <SwatchItem
                    color="#f17d00"
                />
                <SwatchItem
                    color="#066ed6"
                />
                <SwatchItem
                    color="#713909"
                />
                <SwatchItem
                    color="#066ed6"
                />
                <SwatchItem
                    color="#15863d"
                />
                <SwatchItem
                    color="#cde434"
                />
                <CustomColorPickerButton
                />
            </ColorSwatchSelector>
            <IconPicker
                icono={categoryForEdit.icono}
                nuevo={newIcon}
                disabled={submitting || !!latest}
                onSelect={(icono) => { setNewIcon(null); setCategoryForEdit(prev => ({ ...prev, icono })) }}
                onUpload={setNewIcon}
                onPreparing={setPreparingIcon}
            />
            <Input
                type='text'
                name="etiqueta"
                format='col'
                label="Nombre"
                disabled={isEdit}
                description={isEdit ? "El nombre no se puede cambiar después de crear la categoría." : undefined}
                value={categoryForEdit.etiqueta}
                onChange={handleChangeInputs}
            />
            <fieldset className="w-full min-w-0 text-ink" disabled={submitting}>
                <legend className="font-semibold">Etiquetas sugeridas</legend>
                {drafts.length > 0 && (
                    <div className="mt-2 grid max-h-56 grid-cols-[minmax(0,1fr)_5rem_2rem] gap-2 overflow-y-auto p-1">
                        <span className="text-sm text-ink-muted">Nombre</span>
                        <span className="col-span-2 text-sm text-ink-muted">Peso</span>
                        {drafts.map((tag, index) => (
                            <div key={tag.key} className="col-span-full grid grid-cols-subgrid gap-2">
                                <input
                                    aria-label={`Nombre de etiqueta ${index + 1}`}
                                    className="min-w-0 rounded-lg bg-surface px-2 py-1"
                                    value={tag.nombre}
                                    placeholder="Nueva etiqueta"
                                    autoFocus={tag.id === undefined}
                                    onChange={e => changeTag(tag.key, "nombre", e.target.value)}
                                />
                                <input
                                    aria-label={`Peso de etiqueta ${index + 1}`}
                                    className="min-w-0 rounded-lg bg-surface px-2 py-1"
                                    type="number"
                                    min={1}
                                    max={1000}
                                    step={1}
                                    value={tag.peso}
                                    onChange={e => changeTag(tag.key, "peso", e.target.value)}
                                />
                                <button
                                    type="button"
                                    className="grid place-items-center rounded-lg hover:text-red-600"
                                    aria-label={`Eliminar etiqueta ${tag.nombre || index + 1}`}
                                    onClick={() => setDrafts(prev => prev.filter(item => item.key !== tag.key))}
                                >
                                    <FiTrash2 />
                                </button>
                            </div>
                        ))}
                    </div>
                )}
                <button
                    type="button"
                    className="mt-2 flex items-center gap-1 rounded-full bg-brand px-3 py-1 font-semibold text-surface disabled:opacity-50"
                    disabled={drafts.length >= maxTags}
                    onClick={() => {
                        const key = nextKey.current--;
                        setDrafts(prev => [...prev, { key, nombre: "", peso: "1" }]);
                    }}
                >
                    <FiPlus /> Agregar etiqueta ({drafts.length}/{maxTags})
                </button>
            </fieldset>
            <Input
                format={format}
                label="Radio(metros)"
                suffix="metros"
                labelPosition='left'
                description="Radio visual de la categoria del incidente."
                value={categoryForEdit.radio ?? ""}
                onChange={handleChangeInputs}
                name='radio'
            />
            <SubSection
                format={format}
                className="flex-row gap-2 justify-end"
            >
                <Button
                    title="cancelar"
                    disabled={submitting}
                    onClick={onClose}
                />
                <Button
                    variant="primary"
                    icon={isEdit ? null : <FiPlus/>}
                    title={isEdit ? "Aceptar" : "Crear Categoria"}
                    disabled={submitting || preparingIcon || !!latest}
                    onClick={handleSubmitForm}
                />
            </SubSection>
        </SubSection>   
    )
}
