import { describe, expect, it } from "vitest";
import type { ApiEstadoReporte } from "@/types/api-types";
import { ESTADOS_ABIERTOS_API, estaCerrado, estadoVisible } from "./estadoVisible";

const de = (estado_actual: ApiEstadoReporte, dependencia_id: string | null = null) => estadoVisible({ estado_actual, dependencia_id });

// Las mismas reglas que la app móvil (estadoVisible.test.ts).
describe("estadoVisible", () => {
    it("un reporte abierto es Recibido sin dependencia y Asignado con ella, sea cual sea su estado en el backend", () => {
        expect(ESTADOS_ABIERTOS_API.map((estado) => de(estado))).toEqual(["Recibido", "Recibido", "Recibido"]);
        expect(ESTADOS_ABIERTOS_API.map((estado) => de(estado, "cfe"))).toEqual(["Asignado", "Asignado", "Asignado"]);
    });

    it("Resuelto se conserva aunque tenga dependencia, y un descartado no se muestra", () => {
        expect([de("Resuelto"), de("Resuelto", "cfe")]).toEqual(["Resuelto", "Resuelto"]);
        expect([de("Descartado"), de("Descartado", "cfe")]).toEqual([null, null]);
    });

    it("solo los resueltos y descartados están cerrados", () => {
        const estados: ApiEstadoReporte[] = ["Pendiente", "Probable", "Verificado", "Resuelto", "Descartado"];
        expect(estados.filter((estado_actual) => estaCerrado({ estado_actual }))).toEqual(["Resuelto", "Descartado"]);
    });
});
