import type { EstadoVisible } from '@/features/reportes/estadoVisible';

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

/** Etiqueta y colores de cada estado. Mismos nombres y tonos que la web (`StatusBadge`): si cambias uno, cambia el otro. */
export const estadoStyles: Record<
  EstadoVisible,
  { label: string; bg: string; fg: string; dot: string }
> = {
  recibido: { label: 'Recibido', bg: '#E5E7EB', fg: '#374151', dot: '#6B7280' },
  asignado: { label: 'Asignado', bg: '#FEF3C7', fg: '#92400E', dot: '#D97706' },
  resuelto: { label: 'Resuelto', bg: '#E8F1FD', fg: '#1D4ED8', dot: '#2478E5' },
};
