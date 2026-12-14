import type { ApiRol, ApiCrearRolRequest } from '@/types/api-types';
import { apiRequest } from '@/lib/http';

// POST /roles
export async function agregarRol(
  request: ApiCrearRolRequest,
): Promise<ApiRol> {
  return apiRequest('/roles', {
    method: 'POST',
    json: request,
  });
}

// PATCH /roles/{rolId}
export async function cambiarRol(
  rolId: string,
  request: ApiCrearRolRequest,
): Promise<ApiRol> {
  return apiRequest(`/roles/${encodeURIComponent(rolId)}`, {
    method: 'PATCH',
    json: request,
  });
}

// DELETE /roles/{rolId}
export async function borrarRol(rolId: number): Promise<void> {
  return apiRequest(`/roles/${encodeURIComponent(rolId)}`, {
    method: 'DELETE',
  });
}