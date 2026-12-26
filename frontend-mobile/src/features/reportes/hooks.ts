import { useMemo } from 'react';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { useFiltrosStore } from '../mapa/filtros/filtrosStore';
import { periodoADesde } from '../mapa/filtros/periodoADesde';
import type { Periodo } from '../mapa/filtros/types';
import { reportesApi } from './api';
import { categoriasORespaldo, type CategoriaUI } from '../categorias/categorias';
import { detalleApiKey } from './claves';
import { crearConFoto } from './foto/crearConFoto';
import { guardarEtiquetas } from './crear/guardarEtiquetas';
import type { CrearReporteRequest } from '@/types/api';
import type { TagCatalogo } from './mappers';
import type { EstadoCatalogo } from './crear/categorias';
import { estadoDeQuery } from '@/lib/estados';

export const reportesKeys = {
  all: ['reportes'] as const,
  lista: (periodo: Periodo) => ['reportes', 'lista', periodo] as const,
};

/** Lista del mapa. El período aplicado entra a la queryKey (cambiarlo vuelve a pedir la lista) y
 * `desde` se calcula al ejecutar la petición, no al renderizar: así la key es estable (un
 * `new Date()` en el render la cambiaría sin parar) y cada refetch usa una ventana al día. */
export function useReportes() {
  const periodo = useFiltrosStore((s) => s.filtros.periodo);
  return useQuery({
    queryKey: reportesKeys.lista(periodo),
    queryFn: () => reportesApi.listar({ desde: periodoADesde(periodo, new Date()) }),
  });
}

/** Crea el reporte y, si hay foto, la sube. La foto es opcional y su fallo no tumba la creación: el
 * resultado trae `errorFoto` para ofrecer reintentar. */
export function useCrearReporteMutation() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: ({ req, fotoUri }: { req: CrearReporteRequest; fotoUri: string | null }) =>
      crearConFoto(reportesApi, req, fotoUri),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: reportesKeys.all }),
  });
}

/** Sube la foto a un reporte ya creado (reintento tras un fallo) y refresca su detalle. */
export function useSubirFoto() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: ({ id, uri }: { id: string; uri: string }) => reportesApi.subirFoto(id, uri),
    onSuccess: async (_url, { id }) => {
      await queryClient.invalidateQueries({ queryKey: detalleApiKey(id) });
      await queryClient.invalidateQueries({ queryKey: reportesKeys.all });
    },
  });
}

export function useApoyarReporte() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (id: string) => reportesApi.apoyar(id),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: reportesKeys.all }),
  });
}

export const comentariosKeys = {
  reporte: (id: string) => ['comentarios', id] as const,
};

/** Consulta el hilo de un reporte cuando su identificador está definido. */
export function useComentarios(reporteId: string | undefined) {
  return useQuery({
    queryKey: comentariosKeys.reporte(reporteId ?? ''),
    queryFn: () => reportesApi.comentarios(reporteId as string),
    enabled: reporteId !== undefined,
  });
}

/** Publica un comentario e invalida la consulta del hilo correspondiente al completarse. */
export function useComentar() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: ({ reporteId, texto}: {reporteId: string, texto: string}) =>
      reportesApi.comentar(reporteId, texto),
    // El hilo sale del detalle crudo en caché (staleTime 5 s): hay que invalidarlo o el refetch no vería el comentario nuevo.
    onSuccess: async (_data, { reporteId }) => {
      await queryClient.invalidateQueries({ queryKey: detalleApiKey(reporteId) });
      await queryClient.invalidateQueries({ queryKey: comentariosKeys.reporte(reporteId) });
    },
  });
}

//Envia las etiquetas que confirmo el usuario (sin las que ya no existan) e invalida el detalle para que se vean al abrir el reporte
export function useActualizarTags() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: ({ sesionVigente, sumar, ...datos }: {
      reporteId: string;
      incidenteId: number | null;
      categoria: string;
      tagIds: number[];
      //true al confirmar un duplicado: suma las etiquetas en vez de reemplazar las que el usuario ya habia confirmado
      sumar: boolean;
      sesionVigente: () => boolean;
    }) =>
      guardarEtiquetas(datos, {
        sesionVigente,
        actualizarTags: sumar ? reportesApi.sumarTags : reportesApi.actualizarTags,
        //Directo y no con fetchQuery: sin red React Query pausa la consulta y la pantalla quedaria bloqueada esperandola
        pedirCatalogo: async () => {
          //Con las inactivas: si desactivaron la categoria sus etiquetas siguen valiendo para el reporte ya creado
          const catalogo = await reportesApi.incidentes({ incluirInactivos: true });
          //La cache del formulario solo lleva las activas
          queryClient.setQueryData(['incidentes'], catalogo.filter((i) => i.esta_activo));
          return catalogo;
        },
      }),
    onSuccess: async ({ reporte }, { reporteId }) => {
      if (!reporte) return;
      await queryClient.invalidateQueries({ queryKey: detalleApiKey(reporteId) });
      //El detalle que ve la pantalla usa su propia clave: sin esto seguiria mostrando las etiquetas viejas
      await queryClient.invalidateQueries({ queryKey: detalleKeys.reporte(reporteId) });
    },
  });
}

/** Registra al usuario como participante de un reporte duplicado e invalida las consultas relacionadas. */
export function useConfirmarDuplicado() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: ({ id }: { id: string }) => reportesApi.confirmarDuplicado(id),
    onSuccess: async (_reporte, { id }) => {
      await queryClient.invalidateQueries({ queryKey: detalleApiKey(id) });
      await queryClient.invalidateQueries({ queryKey: detalleKeys.reporte(id) });
      await queryClient.invalidateQueries({ queryKey: reportesKeys.all });
    },
  });
}

/** Confirma un reporte existente e invalida la lista al completarse. */
export function useConfirmarAvistamiento() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: ({ id }: { id: string }) => reportesApi.confirmarAvistamiento(id),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: reportesKeys.all }),
  });
}

export const detalleKeys = {
  reporte: (id: string) => ['reportes', 'detalle', id] as const,
};

/** Detalle de un reporte (fecha real, etiquetas y foto); la lista no trae foto. */
export function useReporteDetalle(reporteId: string, habilitado = true) {
  return useQuery({
    queryKey: detalleKeys.reporte(reporteId),
    queryFn: () => reportesApi.detalle(reporteId),
    enabled: habilitado,
  });
}

// El catálogo casi no cambia (misma key y staleTime que el cruce de `http.ts`: una sola petición).
const CATALOGO_STALE_MS = 10 * 60_000;

//Consulta del catalogo (GET /incidentes), una sola peticion compartida por todos los hooks
function useCatalogo({ alAbrir = false } = {}) {
  return useQuery({
    queryKey: ['incidentes'],
    queryFn: () => reportesApi.incidentes(),
    staleTime: CATALOGO_STALE_MS,
    refetchOnMount: alAbrir ? 'always' : true,
  });
}

/** Categorías del catálogo del backend (etiqueta y color incluidos). Mientras no carga, o si falla,
 * devuelve el respaldo local para que la hoja de filtros no espere un spinner. */
export function useCategorias(): CategoriaUI[] {
  const { data } = useCatalogo();
  return useMemo(() => categoriasORespaldo(data), [data]);
}

//Etiquetas del catalogo para una categoria, con el estado de la carga para no confundir "cargando" con "sin etiquetas"
export function useEtiquetasDe(categoria: string | undefined): {
  etiquetas: TagCatalogo[];
  //Id de la categoria en el catalogo, null mientras no carga o si no viene
  incidenteId: number | null;
  estado: EstadoCatalogo;
  recargar: () => void;
} {
  //Al abrir el formulario se pide siempre: un admin pudo cambiar las etiquetas hace un momento. Mientras llega se ven las guardadas
  const catalogo = useCatalogo({ alAbrir: true });
  const { data, refetch } = catalogo;
  const incidente = useMemo(() => data?.find((i) => i.nombre === categoria), [data, categoria]);
  const etiquetas = useMemo(() => incidente?.tags ?? [], [incidente]);
  //estadoDeQuery cubre el caso sin red: React Query pausa la consulta y sin esto se veria cargando para siempre
  const estadoQuery = estadoDeQuery(catalogo, () => false);
  let estado: EstadoCatalogo = estadoQuery === 'vacio' ? 'listo' : estadoQuery;
  //Al tocar reintentar la consulta sigue en error mientras recarga: se muestra cargando para que se note
  if (estado === 'error' && catalogo.fetchStatus === 'fetching') estado = 'cargando';
  return { etiquetas, incidenteId: incidente?.id ?? null, estado, recargar: () => void refetch() };
}
