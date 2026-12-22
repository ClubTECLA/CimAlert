import type { StatusReporte } from '@/types/api';

// Tokens tomados (aproximados) del Figma de Perfil (C19-C22).
// Ajustar con los valores exactos de Dev Mode. Se unificarán con src/theme cuando entre a main.
export const perfilColors = {
  screenBg: '#F0F4F9',
  card: '#FFFFFF',
  textPrimary: '#111827',
  textSecondary: '#6B7280',
  sectionLabel: '#64748B',
  primary: '#2478E5',
  primaryTint: '#E8F1FD',
  danger: '#DC2626',
  dangerTint: '#FDE8E8',
  chevron: '#4B5563',
  divider: '#E5E7EB',
};

export const perfilRadius = { card: 20, pill: 999, icon: 12 };

export type EstadoReporte =
  | 'recibido'
  | 'probable'
  | 'verificado'
  | 'resuelto'
  | 'descartado'
  | 'agrupado';

/**
 * Etiqueta y colores de cada estado. Mismos nombres y tonos que el web (`estadoLabel` y `StatusBadge`): si cambias uno,
 * cambia el otro. "Asignado" no es un estado: un reporte está asignado cuando tiene dependencia.
 */
export const estadoStyles: Record<
  EstadoReporte,
  { label: string; bg: string; fg: string; dot: string }
> = {
  recibido: { label: 'Recibido', bg: '#E5E7EB', fg: '#374151', dot: '#6B7280' },
  probable: { label: 'Probable', bg: '#FEF3C7', fg: '#92400E', dot: '#D97706' },
  verificado: { label: 'Verificado', bg: '#DCFCE7', fg: '#166534', dot: '#16A34A' },
  resuelto: { label: 'Resuelto', bg: '#E8F1FD', fg: '#1D4ED8', dot: '#2478E5' },
  descartado: { label: 'Descartado', bg: '#FDE2E2', fg: '#B91C1C', dot: '#DC2626' },
  agrupado: { label: 'Agrupado', bg: '#E8F1FD', fg: '#1D6FE0', dot: '#2478E5' },
};

/** El estado de un reporte del mapa, para pintarlo con StatusBadge igual que en "Mis reportes". */
export const estadoDeStatus: Record<StatusReporte, EstadoReporte> = {
  pendiente: 'recibido',
  probable: 'probable',
  en_proceso: 'verificado',
  resuelto: 'resuelto',
  descartado: 'descartado',
};
