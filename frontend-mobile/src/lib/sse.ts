
export type ReporteEventoSSE = {
  tipo:
    | "reporte_creado"
    | "reporte_eliminado"
    | "reporte_actualizado"
    | "reporte_estado_cambiado";
  reporte_id: string;
  user_id?: string;
  fecha: number;
  dato?: unknown;
};

export type SSEOnMessage = (evt: ReporteEventoSSE) => void;

type ObtenerToken = () => string | null;

export class SSEClient {
  private controller: AbortController | null = null;
  private reader: ReadableStreamDefaultReader<Uint8Array> | null = null;
  private buffer = "";
  private cerrando = true;
  private timeout: ReturnType<typeof setTimeout> | null = null;

  constructor(
    private ticketUrl: string,
    private streamUrl: string,
    private obtenerToken: ObtenerToken,
    private onMessage: SSEOnMessage,
  ) {}

  async conectar() {
    if (this.controller || this.cerrando) return;

    if (this.timeout !== null) {
      clearTimeout(this.timeout);
      this.timeout = null;
    }

    const controller = new AbortController();
    this.controller = controller;

    try {
      const token = this.obtenerToken();

      if (!token) {
        throw new Error("No hay una sesión activa.");
      }

      // Solicitar un ticket temporal con el JWT en Authorization.
      const ticketResponse = await fetch(this.ticketUrl, {
        method: "POST",
        headers: {
          Authorization: `Bearer ${token}`,
        },
        signal: controller.signal,
      });

      if (!ticketResponse.ok) {
        throw new Error("No se pudo obtener el ticket SSE.");
      }

      const respuesta = await ticketResponse.json() as { ticket?: string };

      if (!respuesta.ticket) {
        throw new Error("El servidor no devolvió un ticket SSE.");
      }

      if (this.cerrando || controller.signal.aborted) return;

      // El JWT no se envía en la URL: únicamente el ticket de un solo uso.
      const separador = this.streamUrl.includes("?") ? "&" : "?";
      const url = `${this.streamUrl}${separador}ticket=${encodeURIComponent(respuesta.ticket)}`;

      const response = await fetch(url, {
        headers: {
          Accept: "text/event-stream",
        },
        signal: controller.signal,
      });

      if (!response.ok || !response.body) {
        throw new Error("No se pudo establecer la conexión SSE.");
      }

      this.reader = response.body.getReader();
      await this.leer(controller);
    } catch (error) {
      if (!this.cerrando && !controller.signal.aborted) {
        console.warn("Conexión SSE interrumpida:", error);
      }
    } finally {
      if (this.reader) {
        try {
          this.reader.releaseLock();
        } catch {
          // El lector pudo haber sido cancelado.
        }
      }

      this.reader = null;

      if (this.controller === controller) {
        this.controller = null;
      }

      if (!this.cerrando && !controller.signal.aborted) {
        this.programarReconexion();
      }
    }
  }

  private async leer(controller: AbortController) {
    const decoder = new TextDecoder();

    while (!this.cerrando && !controller.signal.aborted && this.reader) {
      const { value, done } = await this.reader.read();

      if (done) break;

      if (value) {
        this.buffer += decoder.decode(value, { stream: true });
        this.procesarBuffer();
      }
    }

    if (!this.cerrando && !controller.signal.aborted) {
      this.buffer += decoder.decode();
      this.procesarBuffer();
    }
  }

  private procesarBuffer() {
    const partes = this.buffer.split(/\r?\n\r?\n/);
    this.buffer = partes.pop() ?? "";

    for (const parte of partes) {
      const linea = parte.split(/\r?\n/).find((l) => l.startsWith("data:"));

      if (!linea) continue;

      const json = linea.slice(5).trim();

      try {
        this.onMessage(JSON.parse(json) as ReporteEventoSSE);
      } catch {
        // Evento no parseable: se ignora.
      }
    }
  }

  private programarReconexion() {
    if (this.cerrando || this.timeout !== null) return;

    this.timeout = setTimeout(() => {
      this.timeout = null;
      void this.conectar();
    }, 5000);
  }

  cerrar() {
    this.cerrando = true;

    if (this.timeout !== null) {
      clearTimeout(this.timeout);
      this.timeout = null;
    }

    this.controller?.abort();
    this.controller = null;

    if (this.reader) {
      void this.reader.cancel().catch(() => {});
      this.reader = null;
    }

    this.buffer = "";
  }

  iniciar() {
    if (!this.cerrando) return;

    this.cerrando = false;
    void this.conectar();
  }
}
