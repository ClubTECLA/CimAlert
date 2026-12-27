import { onlineManager } from '@tanstack/react-query';
import { ErrorRed } from '@/lib/http';
import type { Dependencia, DependenciasApi } from './port';

export const ID_PROTECCION_CIVIL = 'd0000000-0000-4000-8000-000000000001';
export const ID_GOBIERNO_MUNICIPAL = 'd0000000-0000-4000-8000-000000000002';

//Dos de las dependencias iniciales del backend (migracion 008)
const SEED: Dependencia[] = [
  { id: ID_PROTECCION_CIVIL, nombre: 'Protección Civil', esta_activa: true },
  { id: ID_GOBIERNO_MUNICIPAL, nombre: 'Gobierno Municipal', esta_activa: true },
];

export const dependenciasMock: DependenciasApi = {
  async obtener(id) {
    await new Promise<void>((resolve) => setTimeout(resolve, 300));
    if (!onlineManager.isOnline()) throw new ErrorRed();
    const dependencia = SEED.find((d) => d.id === id);
    if (!dependencia) throw new Error(`Dependencia ${id} no encontrada`);
    return dependencia;
  },
};
