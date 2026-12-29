import { http } from '@/lib/http';
import type { Dependencia, DependenciasApi } from './port';

export const dependenciasHttp: DependenciasApi = {
  obtener: (id) => http<Dependencia>(`/dependencias/${id}`),
};
