import { sessionToken } from "@/lib/http";

/**
 * Pide un archivo y lo devuelve solo si la sesión sigue siendo la misma que lo pidió; si no, null. Sin esto, una
 * descarga lenta podría guardarse después de cerrar sesión o de entrar con otra cuenta.
 */
export async function pedirEnLaMismaSesion<T>(pedir: () => Promise<T>): Promise<T | null> {
    const sesion = sessionToken.generation();
    const archivo = await pedir();
    return sessionToken.generation() === sesion ? archivo : null;
}
