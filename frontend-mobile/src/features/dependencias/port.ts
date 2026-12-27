//Forma de la respuesta del backend (shared/openapi: Dependencia)
export interface Dependencia {
  id: string;
  nombre: string;
  esta_activa: boolean;
}

export interface DependenciasApi {
  //GET /dependencias/{id}: es publica y tambien devuelve las desactivadas
  obtener(id: string): Promise<Dependencia>;
}
