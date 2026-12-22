// Android rechaza las zonas cuyo identificador pasa de 100 caracteres. Además de no registrarse, quedan
// guardadas y la app se cierra al restaurarlas en cada arranque, así que nunca se debe pasar uno más largo.
const MAX_IDENTIFICADOR = 100;

/** "id|título", para poder nombrar el incidente sin red. El título se recorta si no cabe; el id, nunca. */
export function identificadorZona(id: string, titulo: string): string {
  const completo = `${id}|${titulo}`;
  if (completo.length <= MAX_IDENTIFICADOR) return completo;
  // Si el corte cae a la mitad de un emoji, se quita la mitad que quedó.
  return `${completo.slice(0, MAX_IDENTIFICADOR - 1).replace(/[\uD800-\uDBFF]$/, '').trimEnd()}…`;
}

/** Lo contrario de `identificadorZona`; `null` si no trae id. */
export function leerIdentificadorZona(identificador: string | undefined): { id: string; titulo: string } | null {
  const [id, ...resto] = (identificador ?? '').split('|');
  if (!id) return null;
  return { id, titulo: resto.join('|') || 'Incidente reportado' };
}
