import type { ApiActualizarCentroRequest, ApiCentro } from "@/types/api-types";

// Máximo del backend (int4), en capacidad y en cantidad.
const MAX_PERSONAS = 2_147_483_647;

// Solo dígitos: Number() también acepta "1e3", "0x10" o "4.0".
const leerEntero = (texto: string) => {
    const numero = /^\d+$/.test(texto.trim()) ? Number(texto) : NaN;
    return numero <= MAX_PERSONAS ? numero : null;
};

export type OcupacionLeida = { cambios: ApiActualizarCentroRequest } | { error: string };

/**
 * Lee el formulario de capacidad de un refugio y devuelve solo lo que cambió respecto a "centro", que es como estaba al
 * abrirlo: mandar también lo que no se tocó pisaría lo que otro administrador haya guardado mientras tanto. "Personas" solo puede ir vacío si nunca se registraron: el backend no
 * permite borrar el dato, y dejarlo vacío conservaría el anterior sin avisar.
 */
export function leerOcupacion(capacidadTexto: string, personasTexto: string, centro: Pick<ApiCentro, "capacidad" | "cantidad">): OcupacionLeida {
    const capacidad = leerEntero(capacidadTexto);
    if (capacidad === null) return { error: "La capacidad debe ser un número entero de 0 o más." };

    const cambios: ApiActualizarCentroRequest = {};
    if (capacidad !== centro.capacidad) cambios.capacidad = capacidad;
    if (personasTexto.trim() === "" && centro.cantidad === null) return { cambios };

    const personas = leerEntero(personasTexto);
    if (personas === null) return { error: "Las personas en el refugio deben ser un número entero de 0 o más." };
    if (personas > capacidad) return { error: "Las personas en el refugio no pueden ser más que su capacidad." };
    if (personas !== centro.cantidad) cambios.cantidad = personas;
    return { cambios };
}
