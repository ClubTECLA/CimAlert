import { useCallback, useEffect, useRef, useState } from 'react';
import { mensajeDeError } from '@/lib/estados';
import { ApiError } from '@/lib/http';
import type { CategoriaReporte, Reporte } from '@/types/api';
import { alternarEtiqueta, cambiarCategoria, etiquetasVigentes, tituloReporte } from './crear/categorias';
import { avisoDeDescartadas, errorDeEtiquetas, type ErrorEtiquetas } from './crear/errorEtiquetas';
import { SesionCambio } from './crear/guardarEtiquetas';
import { buscarDuplicado, desdeDuplicados, RADIO_BUSQUEDA_DUPLICADO_M } from './crear/duplicados';
import type { ErrorFoto } from './foto/crearConFoto';
import { esFotoReintentable, mensajeSubidaFoto } from './foto/errores';
import { elegirFoto as seleccionarFoto, liberarFoto, type OrigenFoto } from './foto/seleccionar';
import { useActualizarTags, useEtiquetasDe, useConfirmarDuplicado, useConfirmarAvistamiento, useCrearReporteMutation, useSubirFoto, useComentar } from './hooks';
import { reportesApi } from './api';
import { idSesionActual } from '@/lib/session';
// ---------------------------------------------------------------------------
// Types
// ---------------------------------------------------------------------------

interface FormState {
  categorias: CategoriaReporte[];
  //IDs de las etiquetas del catalogo marcadas
  tags: number[];
  lat: number | null;
  lng: number | null;
  direccion: string | null;
  comentario: string | null;
  /** Foto ya reducida (JPEG < 2 MB) lista para subir tras crear el reporte; `null` si no se eligió. */
  fotoUri: string | null;
}

interface FormErrors {
  categoria?: string;
  ubicacion?: string;
}

interface BorradorComentario {
  texto: string;
  idSesion: number;
}

//Etiquetas marcadas al enviar, pendientes de guardarse en el reporte ya creado
interface BorradorEtiquetas {
  //Categoria a la que pertenecen, para buscarlas en el catalogo; el id no cambia si la renombran
  incidenteId: number | null;
  categoria: CategoriaReporte;
  tagIds: number[];
  //true si se confirmo un duplicado: se suman al reporte existente en vez de reemplazar las del usuario
  sumar: boolean;
  idSesion: number;
}

export interface UseCrearReporteReturn {
  form: FormState;
  errors: FormErrors;
  isSubmitting: boolean;
  submitError: string | null;
  /** Reporte devuelto por la API tras enviar; sirve para la pantalla de éxito. */
  creado: Reporte | null;
  /** true si `creado` viene de confirmar un duplicado, no de crear uno nuevo (cambia el copy de éxito). */
  creadoViaDuplicado: boolean;
  /** Distinto de null mientras se espera la decisión de "¿Es el mismo incidente?". */
  duplicado: { reporte: Reporte; distanciaM: number } | null;
  /** Se está abriendo el selector o reduciendo la foto elegida. */
  preparandoFoto: boolean;
  /** Por qué no se pudo elegir o reducir la foto; `null` si no hay problema. */
  errorSeleccionFoto: string | null;
  /** El usuario negó el permiso de la cámara: hay que mandarlo a Ajustes. */
  sinPermisoCamara: boolean;
  /** El reporte se creó pero su foto no se pudo subir; `null` si no hubo problema. */
  errorFoto: ErrorFoto | null;
  /** Se está reintentando subir la foto de un reporte ya creado. */
  subiendoFoto: boolean;
  /** Abre la cámara o la galería y deja la foto reducida en el formulario. */
  elegirFoto: (origen: OrigenFoto) => Promise<void>;
  quitarFoto: () => void;
  /** Reintenta subir la foto al reporte ya creado, sin crear otro. */
  reintentarFoto: () => Promise<void>;
  /** Elige la categoría (reemplaza a la anterior) o, si ya era la elegida, la deselecciona. */
  elegirCategoria: (categoria: CategoriaReporte) => void;
  toggleTag: (tagId: number) => void;
  setLocation: (lat: number, lng: number, address: string) => void;
  /** Valida y, si hay un reporte parecido cerca, deja `duplicado` listo en vez de enviar. */
  submit: () => Promise<void>;
  /** "Sí, es el mismo": suma una confirmación al reporte existente en vez de crear uno nuevo. */
  confirmarEsElMismo: () => Promise<void>;
  /** "No, es otro": descarta el parecido y crea el reporte nuevo con los datos ya llenados. */
  seguirReportando: () => Promise<void>;
  /** Cierra "¿Es el mismo incidente?" y vuelve al formulario con lo ya llenado, sin enviar nada. */
  cancelarAvistamiento: () => void;
  setComentario: (texto: string) => void;
  errorComentario: string | null;
  publicandoComentario: boolean;
  reintentarComentario: () => Promise<void>;
  //El reporte se creo pero sus etiquetas no se guardaron
  errorEtiquetas: ErrorEtiquetas | null;
  enviandoEtiquetas: boolean;
  //Reintenta guardar las etiquetas en el reporte ya creado, sin crear otro
  reintentarEtiquetas: () => Promise<void>;
}

// ---------------------------------------------------------------------------
// Initial state
// ---------------------------------------------------------------------------

const INITIAL_FORM: FormState = {
  categorias: [],
  tags: [],
  lat: null,
  lng: null,
  direccion: null,
  comentario: null,
  fotoUri: null,
};

// ---------------------------------------------------------------------------
// Hook
// ---------------------------------------------------------------------------

/** Gestiona el formulario, su validación y la creación o confirmación de reportes duplicados. */
export function useCrearReporte(): UseCrearReporteReturn {
  const [form, setForm] = useState<FormState>(INITIAL_FORM);

  //Catalogo de la categoria elegida, null mientras no carga, para no quitar etiquetas por un catalogo incompleto
  const { etiquetas: etiquetasDelCatalogo, incidenteId, estado: estadoCatalogo } = useEtiquetasDe(form.categorias[0]);
  const catalogoCargado = estadoCatalogo === 'listo' ? etiquetasDelCatalogo : null;

  //Si el catalogo se recarga y una etiqueta marcada ya no existe, se quita: su chip ya no se ve y no se podria desmarcar
  useEffect(() => {
    if (!catalogoCargado) return;
    setForm((prev) => {
      const tags = etiquetasVigentes(prev.tags, catalogoCargado);
      return tags.length === prev.tags.length ? prev : { ...prev, tags };
    });
  }, [catalogoCargado]);
  const [errors, setErrors] = useState<FormErrors>({});
  const [creado, setCreado] = useState<Reporte | null>(null);
  const [creadoViaDuplicado, setCreadoViaDuplicado] = useState(false);
  const [duplicado, setDuplicado] = useState<{ reporte: Reporte; distanciaM: number } | null>(null);
  // Mientras se descargan los reportes vigentes para buscar un duplicado todavía no hay mutación
  // en curso, pero el botón de enviar ya debe verse ocupado.
  const [buscandoDuplicado, setBuscandoDuplicado] = useState(false);
  const [preparandoFoto, setPreparandoFoto] = useState(false);
  const [errorSeleccionFoto, setErrorSeleccionFoto] = useState<string | null>(null);
  const [sinPermisoCamara, setSinPermisoCamara] = useState(false);
  const [errorFoto, setErrorFoto] = useState<ErrorFoto | null>(null);
  const crear = useCrearReporteMutation();
  const comentar = useComentar();
  const confirmarDuplicado = useConfirmarDuplicado();
  const confirmarAvistamiento = useConfirmarAvistamiento();
  const subirFoto = useSubirFoto();
  const enviando = useRef(false);
  // Candado síncrono, como `enviando`: dos toques seguidos no deben abrir el selector dos veces.
  const eligiendoFoto = useRef(false);
  const reintentando = useRef(false);
  const fotoUriActual = useRef<string | null>(null);

  const borradorComentario = useRef<BorradorComentario | null>(null);
  const [errorComentario, setErrorComentario] = useState<string | null>(null);
  const reintentandoComentario = useRef(false);
  const actualizarTags = useActualizarTags();
  const borradorEtiquetas = useRef<BorradorEtiquetas | null>(null);
  const [errorEtiquetas, setErrorEtiquetas] = useState<ErrorEtiquetas | null>(null);
  const reintentandoEtiquetas = useRef(false);

  const setComentario = (texto: string): void => {
    setForm((prev) => ({ ...prev, comentario: texto }));
  };

  const publicarComentario = async (reporteId: string): Promise<void> => {
    const borrador = borradorComentario.current;
    if (!borrador) return;

    if (idSesionActual() !== borrador.idSesion) {
      borradorComentario.current = null;
      setErrorComentario(null);
      return;
    }

    try {
      await comentar.mutateAsync({ reporteId, texto: borrador.texto });
      borradorComentario.current = null;
      setErrorComentario(null);
      setForm((prev) => ({ ...prev, comentario: null }));
    } catch (err) {
      console.error('[useCrearReporte] comentario error:', err);
      setErrorComentario('Tu reporte se envio, pero no se pudo publicar tu comentario.');
    }
  };

  const reintentarComentario = async (): Promise<void> => {
    if (!creado || reintentandoComentario.current) return;
    reintentandoComentario.current = true;
    try {
      await publicarComentario(creado.id);
    } finally {
      reintentandoComentario.current = false;
    }
  };

  //Guarda las etiquetas del borrador en el reporte; si cambio la sesion se descartan, igual que el comentario
  const publicarEtiquetas = async (reporteId: string): Promise<void> => {
    const borrador = borradorEtiquetas.current;
    if (!borrador) return;

    if (idSesionActual() !== borrador.idSesion) {
      borradorEtiquetas.current = null;
      setErrorEtiquetas(null);
      return;
    }

    try {
      const { incidenteId: idCategoria, categoria, tagIds, sumar, idSesion } = borrador;
      const { reporte: actualizado, descartadas } = await actualizarTags.mutateAsync({
        reporteId,
        incidenteId: idCategoria,
        categoria,
        tagIds,
        sumar,
        sesionVigente: () => idSesionActual() === idSesion,
      });
      borradorEtiquetas.current = null;
      setErrorEtiquetas(descartadas > 0 ? avisoDeDescartadas(actualizado !== null) : null);
      if (!actualizado) return;
      //La respuesta trae los nombres de las etiquetas: asi la pantalla de exito las muestra
      setCreado((prev) => (prev && prev.id === reporteId ? { ...prev, tags: actualizado.tags } : prev));
    } catch (err) {
      if (err instanceof SesionCambio) {
        borradorEtiquetas.current = null;
        setErrorEtiquetas(null);
        return;
      }
      console.error('[useCrearReporte] etiquetas error:', err);
      setErrorEtiquetas(errorDeEtiquetas(err));
    }
  };

  const reintentarEtiquetas = async (): Promise<void> => {
    if (!creado || reintentandoEtiquetas.current) return;
    reintentandoEtiquetas.current = true;
    try {
      await publicarEtiquetas(creado.id);
    } finally {
      reintentandoEtiquetas.current = false;
    }
  };

  const liberarFotoActual = (uri: string | null) => {
    if (!uri) return;

    liberarFoto(uri);

    if (fotoUriActual.current === uri) {
      fotoUriActual.current = null;
    }
  };

  // Si se cierra el formulario, libera la foto que todavía conserve.
  useEffect(() => {
    return () => {
      liberarFoto(fotoUriActual.current);
      fotoUriActual.current = null;
    };
  }, []);

  /** Abre el selector, reduce la foto y la deja en el formulario. Cancelar no es un error. */
  const elegirFoto = async (origen: OrigenFoto): Promise<void> => {
    if (eligiendoFoto.current) return;
    eligiendoFoto.current = true;
    setPreparandoFoto(true);
    setErrorSeleccionFoto(null);
    setSinPermisoCamara(false);
    try {
      const resultado = await seleccionarFoto(origen);
      if (resultado.tipo === 'ok') {
        const anterior = fotoUriActual.current;

        fotoUriActual.current = resultado.uri;
        setForm((prev) => ({ ...prev, fotoUri: resultado.uri }));

        if (anterior !== resultado.uri) {
          liberarFotoActual(anterior);
        }
      }
      else if (resultado.tipo === 'sin_permiso') setSinPermisoCamara(true);
      else if (resultado.tipo === 'error') setErrorSeleccionFoto(resultado.mensaje);
    } finally {
      setPreparandoFoto(false);
      eligiendoFoto.current = false;
    }
  };

  const quitarFoto = (): void => {
    const anterior = fotoUriActual.current;
    fotoUriActual.current = null;

    setForm((prev) => ({ ...prev, fotoUri: null }));
    liberarFotoActual(anterior);

    setErrorSeleccionFoto(null);
    setSinPermisoCamara(false);
  };

  /** La foto de un reporte que ya existe: reintenta solo la subida, nunca vuelve a crear el reporte. */
  const reintentarFoto = async (): Promise<void> => {
    // Candado síncrono: `isPending` tarda un render en cambiar y dos toques seguidos subirían dos veces.
    if (!creado || form.fotoUri === null || subirFoto.isPending || reintentando.current) return;
    reintentando.current = true;
    try {
      const imageUrl = await subirFoto.mutateAsync({ id: creado.id, uri: form.fotoUri });
      //Se actualiza sobre el estado actual para no perder lo que cambio mientras, como las etiquetas
      setCreado((prev) => (prev ? { ...prev, image_url: imageUrl } : prev));
      setErrorFoto(null);
      liberarFotoActual(form.fotoUri);
    } catch (err) {
      // 409: el servidor ya tiene una foto, a menudo la de un intento que sí llegó aunque el móvil lo diera
      // por perdido. Se pide el reporte: si trae la foto, el éxito es real y no hay error que mostrar.
      if (err instanceof ApiError && err.status === 409) {
        const actual = await reportesApi.detalle(creado.id).catch(() => null);
        if (actual?.image_url) {
          const url = actual.image_url;
          setCreado((prev) => (prev ? { ...prev, image_url: url } : prev));
          setErrorFoto(null);
          liberarFotoActual(form.fotoUri);
          return;
        }
      }
      setErrorFoto({ mensaje: mensajeSubidaFoto(err), reintentable: esFotoReintentable(err) });
    } finally {
      reintentando.current = false;
    }
  };

  //Seleccion unica: otra categoria reemplaza a la anterior y las etiquetas marcadas se vacian
  const elegirCategoria = (categoria: CategoriaReporte): void => {
    setForm((prev) => ({ ...prev, ...cambiarCategoria(prev, categoria) }));
    setErrors((prev) => ({ ...prev, categoria: undefined }));
  };

  const toggleTag = (tagId: number): void => {
    setForm((prev) => ({
      ...prev,
      tags: alternarEtiqueta(prev.tags, tagId),
    }));
  };

  // Estable: UbicacionActual lo usa como dependencia al detectar la posición.
  const setLocation = useCallback((lat: number, lng: number, address: string): void => {
    setForm((prev) => ({ ...prev, lat, lng, direccion: address }));
    setErrors((prev) => ({ ...prev, ubicacion: undefined }));
  }, []);

  /** Devuelve los errores por falta de categoría o coordenadas en el formulario. */
  const validate = (): FormErrors => {
    const newErrors: FormErrors = {};

    if (form.categorias.length === 0) {
      newErrors.categoria = 'Selecciona una categoría.';
    }

    if (form.lat === null || form.lng === null) {
      newErrors.ubicacion = 'Aún no tenemos tu ubicación.';
    }

    return newErrors;
  };

  //Etiquetas marcadas listas para enviarse, null si no hay ninguna. Se filtran otra vez al enviar por si el catalogo
  //cambio justo antes; si no queda ninguna no se llama al backend
  const prepararEtiquetas = (sumar: boolean): BorradorEtiquetas | null => {
    const tagIds = etiquetasVigentes(form.tags, catalogoCargado);
    return tagIds.length > 0 ? { incidenteId, categoria: form.categorias[0], tagIds, sumar, idSesion: idSesionActual() } : null;
  };

  /** Envía los datos del formulario ya validado y guarda el reporte creado para la pantalla de éxito. */
  const crearNuevo = async (): Promise<Reporte | null> => {
    const categorias = form.categorias;
    borradorEtiquetas.current = prepararEtiquetas(false);
    setErrorEtiquetas(null);
    const { reporte, errorFoto: falloFoto } = await crear.mutateAsync({
      req: {
        titulo: tituloReporte(categorias[0], form.direccion),
        categorias,
        tags: form.tags,
        lat: form.lat as number,
        lng: form.lng as number,
        ...(form.direccion !== null && { direccion: form.direccion }),
      },
      fotoUri: form.fotoUri,
    });
    setCreado(reporte);
    setCreadoViaDuplicado(false);
    setErrorFoto(falloFoto);
    if (!falloFoto) {
      liberarFotoActual(form.fotoUri);
    }
    await publicarEtiquetas(reporte.id);
    await publicarComentario(reporte.id);
    return reporte;
  };

  // Candado síncrono: `isPending` solo cambia tras el siguiente render, así
  // que dos toques rápidos podrían disparar dos envíos.
  /** Valida el formulario y propone un duplicado cercano o crea un reporte, bloqueando envíos simultáneos. */
  const submit = async (): Promise<void> => {
    if (enviando.current) return;
    enviando.current = true;

    try {
      const validationErrors = validate();
      if (Object.keys(validationErrors).length > 0) {
        setErrors(validationErrors);
        return;
      }
      setErrors({});
      // Un error viejo de la otra mutación no debe tapar el de este intento.
      crear.reset();
      confirmarDuplicado.reset();
      confirmarAvistamiento.reset();

      const texto = form.comentario?.trim();
      borradorComentario.current = texto ? { texto, idSesion: idSesionActual() } : null;
      setErrorComentario(null);

      // Antes de crear, se cruza contra los reportes vigentes por si ya existe
      // uno parecido cerca (misma categoría, mismo rumbo, todavía reciente).
      setBuscandoDuplicado(true);
      const reportes = await reportesApi
        .listar({
          desde: desdeDuplicados(new Date()),
          centro: { lat: form.lat as number, lng: form.lng as number },
          radioM: RADIO_BUSQUEDA_DUPLICADO_M,
        })
        .catch(() => [])
        .finally(() => setBuscandoDuplicado(false));
      const match = buscarDuplicado(form.categorias, form.lat as number, form.lng as number, reportes);
      if (match) {
        setDuplicado(match);
        return;
      }

      await crearNuevo();
    } catch (err) {
      console.error('[useCrearReporte] submit error:', err);
    } finally {
      setBuscandoDuplicado(false);
      enviando.current = false;
    }
  };

  /** Confirma el duplicado propuesto y guarda el resultado para mostrar el éxito. */
  const confirmarEsElMismo = async (): Promise<void> => {
    if (!duplicado || enviando.current) return;
    enviando.current = true;

    try {
      crear.reset();
      confirmarDuplicado.reset();
      confirmarAvistamiento.reset();
      setErrorComentario(null);
      borradorEtiquetas.current = prepararEtiquetas(true);
      setErrorEtiquetas(null);

      // Se registra la relación usuario-reporte.
      try {
        await confirmarDuplicado.mutateAsync({ id: duplicado.reporte.id });
      } catch (error) {
        // La participación ya existe: podemos continuar con el avistamiento.
        if (error instanceof ApiError && error.status === 409) {
          confirmarDuplicado.reset();
        } else {
          throw error;
        }
      }

      // Se registra el avistamiento y obtiene el reporte actualizado.
      const actualizado = await confirmarAvistamiento.mutateAsync({ id: duplicado.reporte.id, });

      setCreado(actualizado);
      setCreadoViaDuplicado(true);
      setDuplicado(null);
      setErrorFoto(null);

      // Sube la foto despues de registrar la relación
      if (form.fotoUri) {
        try {
          const imageUrl = await subirFoto.mutateAsync({
            id: actualizado.id,
            uri: form.fotoUri,
          });

          setCreado((prev) => prev ? { ...prev, image_url: imageUrl } : prev,);
          setErrorFoto(null);
          liberarFotoActual(form.fotoUri);
        } catch (err) {
            setErrorFoto({
              mensaje: mensajeSubidaFoto(err),
              reintentable: esFotoReintentable(err),
            });
        }
      }
      await publicarEtiquetas(actualizado.id);
      await publicarComentario(actualizado.id);
    } catch (err) {
      console.error('[useCrearReporte] confirmarEsElMismo error:', err);
    } finally {
      enviando.current = false;
    }
  };

  /** Descarta el duplicado propuesto y crea un reporte con los datos del formulario. */
  const seguirReportando = async (): Promise<void> => {
    if (!duplicado || enviando.current) return;
    enviando.current = true;
    try {
      confirmarDuplicado.reset();
      confirmarAvistamiento.reset();
      setDuplicado(null);
      await crearNuevo();
    } catch (err) {
      console.error('[useCrearReporte] seguirReportando error:', err);
    } finally {
      enviando.current = false;
    }
  };

  const cancelarAvistamiento = (): void => {
    if (enviando.current) return;
    confirmarDuplicado.reset();
    confirmarAvistamiento.reset();
    setDuplicado(null);
  };

  return {
    form,
    errors,
    isSubmitting: buscandoDuplicado || crear.isPending || confirmarDuplicado.isPending || confirmarAvistamiento.isPending || preparandoFoto,
    submitError: crear.isError
      ? mensajeDeError(crear.error, 'No se pudo enviar el reporte. Intenta de nuevo.')
      : confirmarDuplicado.isError
        ? mensajeDeError(confirmarDuplicado.error, 'No se pudo registrar la confirmación. Intenta de nuevo.')
        : confirmarAvistamiento.isError
          ? mensajeDeError(confirmarAvistamiento.error, 'No se pudo registrar el avistamiento. Intenta de nuevo.')
          : null,
    creado,
    creadoViaDuplicado,
    duplicado,
    preparandoFoto,
    errorSeleccionFoto,
    sinPermisoCamara,
    errorFoto,
    subiendoFoto: subirFoto.isPending,
    elegirFoto,
    quitarFoto,
    reintentarFoto,
    elegirCategoria,
    toggleTag,
    setLocation,
    submit,
    confirmarEsElMismo,
    seguirReportando,
    cancelarAvistamiento,
    setComentario,
    errorComentario,
    publicandoComentario: comentar.isPending,
    reintentarComentario,
    errorEtiquetas,
    enviandoEtiquetas: actualizarTags.isPending,
    reintentarEtiquetas,
  };
}
