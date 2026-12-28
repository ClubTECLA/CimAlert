import { onlineManager } from '@tanstack/react-query';
import { ID_GOBIERNO_MUNICIPAL, ID_PROTECCION_CIVIL } from '@/features/dependencias/mock';
import { distanciaMetros } from '@/lib/geo';
import { ErrorRed } from '@/lib/http';
import type { ComentarioConAutor, Reporte } from '@/types/api';
import type { IncidenteApi } from './mappers';
import type { ReportesApi } from './port';

// Simula la latencia y, sin conexión, falla como lo haría `http` (ErrorRed): así los estados
// de "sin conexión" se pueden probar con mocks apagando el wifi/datos del dispositivo.
const delay = async (ms: number) => {
  await new Promise<void>((resolve) => setTimeout(resolve, ms));
  if (!onlineManager.isOnline()) throw new ErrorRed();
};

const USUARIO_MOCK = 'mock-user-123';

const seed: Reporte[] = [
  {
    id: 'b75f858a-36fb-4c12-8789-58bfa98d248b',
    titulo: 'Socavón en Blvd. Agua Caliente',
    categorias: ['socavon'],
    tags: ['profundo', 'peligro'],
    lat: 32.5149,
    lng: -117.0094,
    direccion: 'Blvd. Agua Caliente, 22000 Tijuana, B.C.',
    dependencia_id: ID_GOBIERNO_MUNICIPAL,
    image_url: 'https://images.unsplash.com/photo-1515162816999-a0c47dc192f7?auto=format&fit=crop&q=80',
    status: 'asignado',
    upvotes: 45,
    user_id: '123e4567-e89b-12d3-a456-426614174000',
    created_at: new Date(Date.now() - 1000 * 60 * 60 * 2).toISOString(), // hace 2 horas
  },
  {
    id: 'f9b8c7d6-e5f4-3a2b-1c0d-9e8f7a6b5c4d',
    titulo: 'Árbol caído sobre cableado',
    categorias: ['arbol'],
    tags: ['cables', 'bloqueo'],
    lat: 32.5255,
    lng: -117.0210,
    direccion: 'Paseo de los Héroes, Zona Río, 22010',
    image_url: 'https://images.unsplash.com/photo-1596489370605-7f938d821360?auto=format&fit=crop&q=80',
    status: 'recibido',
    upvotes: 12,
    user_id: '123e4567-e89b-12d3-a456-426614174001',
    created_at: new Date(Date.now() - 1000 * 60 * 30).toISOString(), // hace 30 mins
  },
  {
    id: 'a1b2c3d4-e5f6-4a5b-6c7d-8e9f0a1b2c3d',
    titulo: 'Inundación severa en Vía Rápida',
    categorias: ['inundacion'],
    tags: ['tráfico', 'imposible_pasar'],
    lat: 32.5312,
    lng: -116.9934,
    direccion: 'Vía Rápida Poniente, 3ra Etapa del Río',
    dependencia_id: ID_PROTECCION_CIVIL,
    image_url: 'https://images.unsplash.com/photo-1547683905-f686c993aae5?auto=format&fit=crop&q=80',
    status: 'asignado',
    upvotes: 108,
    user_id: '123e4567-e89b-12d3-a456-426614174002',
    created_at: new Date(Date.now() - 1000 * 60 * 60 * 24).toISOString(), // hace 1 día
  },
  {
    id: 'c3d4e5f6-a1b2-4c5d-6e7f-8a9b0c1d2e3f',
    titulo: 'Falla eléctrica en toda la colonia',
    categorias: ['luz'],
    tags: ['sin_luz', 'apagón'],
    lat: 32.4831,
    lng: -116.9664,
    direccion: 'La Presa, 22226 Tijuana, B.C.',
    status: 'resuelto',
    upvotes: 22,
    user_id: '123e4567-e89b-12d3-a456-426614174003',
    created_at: new Date(Date.now() - 1000 * 60 * 60 * 48).toISOString(), // hace 2 días
  },
  // Casos para probar "Capas y filtros": cubren drenaje y deslave (sin ellos esos chips no cambian
  // nada), reportes con varias categorías, categorías fuera del picker y cada ventana de período.
  {
    id: '5d1f2c3e-1a2b-4c3d-8e4f-0a1b2c3d4e51',
    titulo: 'Drenaje colapsado en Col. Libertad',
    categorias: ['drenaje'],
    tags: ['aguas_negras', 'mal_olor'],
    lat: 32.5345,
    lng: -117.005,
    direccion: 'Col. Libertad, 22300 Tijuana, B.C.',
    status: 'recibido',
    upvotes: 9,
    user_id: '123e4567-e89b-12d3-a456-426614174004',
    created_at: new Date(Date.now() - 1000 * 60 * 45).toISOString(), // hace 45 min (Ahora)
  },
  {
    id: '6e2a3d4f-2b3c-4d4e-9f50-1b2c3d4e5f62',
    titulo: 'Deslave sobre camino en Camino Verde',
    categorias: ['deslave'],
    tags: ['tierra', 'camino_bloqueado'],
    lat: 32.4905,
    lng: -116.982,
    direccion: 'Camino Verde, 22205 Tijuana, B.C.',
    dependencia_id: ID_PROTECCION_CIVIL,
    status: 'asignado',
    upvotes: 31,
    user_id: '123e4567-e89b-12d3-a456-426614174005',
    created_at: new Date(Date.now() - 1000 * 60 * 60 * 5).toISOString(), // hace 5 horas (24 h)
  },
  {
    id: '7f3b4e50-3c4d-4e5f-a061-2c3d4e5f6073',
    titulo: 'Drenaje tapado e inundación en Zona Río',
    categorias: ['drenaje', 'inundacion'], // varias categorías: coincide si cualquiera está activa
    tags: ['coladera', 'charco'],
    lat: 32.5231,
    lng: -117.009,
    direccion: 'Zona Río, 22010 Tijuana, B.C.',
    status: 'recibido',
    upvotes: 17,
    user_id: '123e4567-e89b-12d3-a456-426614174006',
    created_at: new Date(Date.now() - 1000 * 60 * 60 * 24 * 3).toISOString(), // hace 3 días (7 días)
  },
  {
    id: '8a4c5f61-4d5e-4f60-b172-3d4e5f607184',
    titulo: 'Deslave en acantilado de Playas de Tijuana',
    categorias: ['deslave'],
    tags: ['acantilado', 'riesgo'],
    lat: 32.529,
    lng: -117.1235,
    direccion: 'Playas de Tijuana, 22500 Tijuana, B.C.',
    status: 'resuelto',
    upvotes: 6,
    user_id: '123e4567-e89b-12d3-a456-426614174007',
    created_at: new Date(Date.now() - 1000 * 60 * 60 * 24 * 6).toISOString(), // hace 6 días (7 días)
  },
  {
    id: '9b5d6072-5e6f-4071-8283-4e5f60718295',
    titulo: 'Cables sueltos en Av. Revolución',
    categorias: ['peligro'], // fuera del picker: solo se ve con las 6 categorías activas
    tags: ['cables', 'peligro'],
    lat: 32.5322,
    lng: -117.0378,
    direccion: 'Av. Revolución, Zona Centro, 22000',
    status: 'recibido',
    upvotes: 24,
    user_id: '123e4567-e89b-12d3-a456-426614174008',
    created_at: new Date(Date.now() - 1000 * 60 * 60).toISOString(), // hace 1 hora (Ahora)
  },
  {
    id: 'ac6e7183-6f70-4182-9394-5f60718293a6',
    titulo: 'Falta de agua en Otay Centenario',
    categorias: ['servicios'], // fuera del picker y más viejo que 7 días: ningún período lo muestra
    tags: ['sin_agua'],
    lat: 32.5442,
    lng: -116.9618,
    direccion: 'Otay Centenario, 22430 Tijuana, B.C.',
    dependencia_id: ID_GOBIERNO_MUNICIPAL,
    status: 'asignado',
    upvotes: 52,
    user_id: '123e4567-e89b-12d3-a456-426614174009',
    created_at: new Date(Date.now() - 1000 * 60 * 60 * 24 * 10).toISOString(), // hace 10 días (fuera de todo)
  },
  {
    id: 'bd7f8294-7081-4293-a4a5-60718293a4b7',
    titulo: 'Socavón y luminaria apagada en Blvd. Díaz Ordaz',
    categorias: ['socavon', 'luz'], // varias categorías
    tags: ['bache_profundo', 'sin_luz'],
    lat: 32.5071,
    lng: -117.0148,
    direccion: 'Blvd. Díaz Ordaz, 22044 Tijuana, B.C.',
    status: 'recibido',
    upvotes: 14,
    user_id: '123e4567-e89b-12d3-a456-426614174010',
    created_at: new Date(Date.now() - 1000 * 60 * 60 * 20).toISOString(), // hace 20 horas (24 h)
  },
  {
    id: 'ce8093a5-8192-43a4-b5b6-718293a4b5c8',
    titulo: 'Basura acumulada en Mesa de Otay',
    categorias: ['otro'], // fuera del picker
    tags: ['basura'],
    lat: 32.546,
    lng: -116.942,
    direccion: 'Mesa de Otay, 22457 Tijuana, B.C.',
    status: 'recibido',
    upvotes: 3,
    user_id: '123e4567-e89b-12d3-a456-426614174011',
    created_at: new Date(Date.now() - 1000 * 60 * 60 * 12).toISOString(), // hace 12 horas (24 h)
  },
];

/** Genera una fecha ISO anterior al momento actual por la cantidad de minutos indicada. */
const haceMin = (min: number) => new Date(Date.now() - min * 60_000).toISOString();

// Hilos de ejemplo (Figma 22: "Inundación en Zona Centro"), por id de reporte.
const seedComentarios: Record<string, ComentarioConAutor[]> = {
  'a1b2c3d4-e5f6-4a5b-6c7d-8e9f0a1b2c3d': [
    {
      id: 1,
      reporte_id: 'a1b2c3d4-e5f6-4a5b-6c7d-8e9f0a1b2c3d',
      user_id: 'mock-rescatista-1',
      autor: 'Protección Civil',
      es_oficial: true,
      comentario: 'Ya se está haciendo revisión de este incidente',
      created_at: haceMin(240),
    },
    {
      id: 2,
      reporte_id: 'a1b2c3d4-e5f6-4a5b-6c7d-8e9f0a1b2c3d',
      user_id: 'mock-user-luis',
      autor: 'Anónimo',
      comentario: 'Se metió el agua a dos locales. Con El Niño esto se pone peor cada lluvia.',
      created_at: haceMin(120),
    },
    {
      id: 3,
      reporte_id: 'a1b2c3d4-e5f6-4a5b-6c7d-8e9f0a1b2c3d',
      user_id: 'mock-user-anonimo',
      autor: 'Anónimo',
      comentario: 'El nivel sigue subiendo, no baja porque las coladeras están tapadas.',
      created_at: haceMin(180),
    },
    {
      id: 4,
      reporte_id: 'a1b2c3d4-e5f6-4a5b-6c7d-8e9f0a1b2c3d',
      user_id: 'mock-user-paola',
      autor: 'Anónimo',
      comentario: 'Tercer día seguido que se inunda este cruce.',
      created_at: haceMin(240),
    },
  ],
  'b75f858a-36fb-4c12-8789-58bfa98d248b': [
    {
      id: 5,
      reporte_id: 'b75f858a-36fb-4c12-8789-58bfa98d248b',
      user_id: 'mock-user-luis',
      autor: 'Anónimo',
      comentario: 'Ya le cayeron dos coches, cuidado si vienen de noche.',
      created_at: haceMin(90),
    },
  ],
};

// Estado en memoria: lo que se crea o se apoya durante la sesión se refleja
// en la siguiente lectura, para poder probar el flujo completo sin backend.
let reportes = [...seed];
const comentariosPorReporte = new Map<string, ComentarioConAutor[]>(Object.entries(seedComentarios));
let siguienteComentarioId = 100;

//Etiquetas por categoria, iguales a las de backend/seeds/dev.sql para que mock y real coincidan
const TAGS_SEED: Record<string, Array<[string, number]>> = {
  luz: [['Poste caído', 3], ['Cables expuestos', 3], ['Zona oscura', 1], ['Falla intermitente', 1]],
  socavon: [['Vehículo atascado', 3], ['Bloquea el paso', 2], ['Sin señalización', 2], ['Crece rápido', 3]],
  arbol: [['Obstruye la calle', 2], ['Riesgo de caída', 3], ['Sobre cables', 3], ['Ramas rotas', 1]],
  drenaje: [['Mal olor', 1], ['Desborda', 3], ['Tapa faltante', 3], ['Aguas negras', 2]],
  deslave: [['Bloquea la vía', 3], ['Casas en riesgo', 3], ['Material suelto', 2], ['Grietas visibles', 2]],
  inundacion: [['Auto varado', 3], ['Calle intransitable', 2], ['Agua entra a casas', 3], ['Nivel subiendo', 2]],
  incendio: [['Vegetación', 2], ['Humo denso', 2], ['Cerca de casas', 3], ['Lote baldío', 1]],
};

// Mismo catálogo que el backend (slugs, etiquetas y colores) para que mock y real se vean igual.
const incidentes: IncidenteApi[] = [
  ['luz', 'Luz', '#F5C518'],
  ['socavon', 'Socavón', '#8D6E63'],
  ['arbol', 'Árbol', '#2E7D32'],
  ['drenaje', 'Drenaje', '#00897B'],
  ['deslave', 'Deslave', '#E65100'],
  ['inundacion', 'Inundación', '#1E88E5'],
  ['incendio', 'Incendio', '#D32F2F'],
].map(([nombre, etiqueta, color], i) => ({
  id: i + 1,
  nombre,
  etiqueta,
  tiempo_limite: 60,
  radio: 100,
  color,
  //IDs unicos en todo el catalogo: 101, 102... para luz; 201, 202... para socavon
  tags: (TAGS_SEED[nombre] ?? []).map(([nombreTag, peso], j) => ({ id: (i + 1) * 100 + j + 1, nombre: nombreTag, peso })),
  esta_activo: true,
}));

//Nombres de las etiquetas con esos IDs, que es como los guarda Reporte.tags
const nombresDeTags = (ids: number[]): string[] =>
  incidentes.flatMap((i) => i.tags).filter((t) => ids.includes(t.id)).map((t) => t.nombre);

/** Reportes que ya confirmó el usuario de la sesión. */
const confirmados = new Set<string>();

/** Como el backend, suma una sola vez por persona, sin importar la ruta, y nunca al reporte propio. */
function confirmar(id: string): Reporte {
  const reporte = reportes.find((r) => r.id === id);
  if (!reporte) throw new Error(`Reporte ${id} no encontrado`);
  if (reporte.user_id === USUARIO_MOCK || confirmados.has(id)) return reporte;

  confirmados.add(id);
  const actualizado = { ...reporte, upvotes: reporte.upvotes + 1 };
  reportes = reportes.map((r) => (r.id === id ? actualizado : r));
  return actualizado;
}

export const reportesMock: ReportesApi = {
  async incidentes() {
    await delay(150);
    return [...incidentes];
  },

  async listar() {
    await delay(300);
    return [...reportes];
  },

  async cercanos(lat, lng, radioM) {
    await delay(300);
    return reportes
      .filter((r) => r.status !== 'resuelto')
      .map((r) => ({ r, d: distanciaMetros({ lat, lng }, r) }))
      .filter(({ d }) => d <= radioM)
      .sort((a, b) => a.d - b.d)
      .map(({ r }) => ({ id: r.id, titulo: r.titulo, lat: r.lat, lng: r.lng }));
  },

  /** Crea un reporte pendiente en memoria y lo agrega al inicio de la lista de la sesión. */
  async crear(req) {
    await delay(800);
    const nuevo: Reporte = {
      id: Math.random().toString(36).substring(2),
      titulo: req.titulo,
      categorias: req.categorias,
      //Como el backend, crear no guarda etiquetas, llegan despues con actualizarTags
      tags: [],
      lat: req.lat,
      lng: req.lng,
      status: 'recibido',
      upvotes: 0,
      user_id: USUARIO_MOCK,
      created_at: new Date().toISOString(),
      ...(req.direccion !== undefined && { direccion: req.direccion }),
    };
    reportes = [nuevo, ...reportes];
    return nuevo;
  },

  /** Guarda la uri local como foto del reporte y la devuelve; falla si el reporte no existe. */
  async subirFoto(reporteId, uri) {
    await delay(500);
    if (!reportes.some((r) => r.id === reporteId)) throw new Error(`Reporte ${reporteId} no encontrado`);
    reportes = reportes.map((r) => (r.id === reporteId ? { ...r, image_url: uri } : r));
    return uri;
  },

  //Reemplaza las etiquetas del reporte por las de esos IDs; falla si el reporte no existe
  async actualizarTags(id, tagIds) {
    await delay(300);
    reportes = reportes.map((r) => (r.id === id ? { ...r, tags: nombresDeTags(tagIds) } : r));
    const actualizado = reportes.find((r) => r.id === id);
    if (!actualizado) throw new Error(`Reporte ${id} no encontrado`);
    return actualizado;
  },

  //Agrega las etiquetas de esos IDs a las que ya tiene el reporte, sin repetir; falla si el reporte no existe
  async sumarTags(id, tagIds) {
    await delay(300);
    reportes = reportes.map((r) => (r.id === id ? { ...r, tags: [...new Set([...r.tags, ...nombresDeTags(tagIds)])] } : r));
    const actualizado = reportes.find((r) => r.id === id);
    if (!actualizado) throw new Error(`Reporte ${id} no encontrado`);
    return actualizado;
  },

  async apoyar(id) {
    await delay(300);
    reportes = reportes.map((r) => (r.id === id ? { ...r, upvotes: r.upvotes + 1 } : r));
  },

  /** Confirma el reporte y lo devuelve; falla si no existe. */
  async confirmarDuplicado(id) {
    await delay(300);
    return confirmar(id);
  },

  /** Confirma el reporte y lo devuelve; falla si no existe. */
  async confirmarAvistamiento(id) {
    await delay(600);
    return confirmar(id);
  },

  async detalle(id) {
    await delay(300);
    const reporte = reportes.find((r) => r.id === id);
    if (!reporte) throw new Error(`Reporte ${id} no encontrado`);
    return reporte;
  },

  /** Devuelve una copia del hilo guardado en memoria, o una lista vacía si no existe. */
  async comentarios(id) {
    await delay(300);
    return [...(comentariosPorReporte.get(id) ?? [])];
  },

  /** Añade al hilo un comentario del usuario simulado y devuelve el comentario creado. */
  async comentar(id, texto) {
    await delay(300);
    const nuevo: ComentarioConAutor = {
      id: siguienteComentarioId++,
      reporte_id: id,
      user_id: USUARIO_MOCK,
      autor: 'Tú',
      comentario: texto,
      created_at: new Date().toISOString(),
    };
    comentariosPorReporte.set(id, [...(comentariosPorReporte.get(id) ?? []), nuevo]);
    return nuevo;
  },
};
