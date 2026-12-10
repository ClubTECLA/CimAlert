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

/**
 * Cliente SSE ligero sobre fetch + ReadableStream (sin dependencias extra).
 * Se encarga de reconectar sola si se cae la conexión y de cerrarse limpiamente.
 */
export class SSEClient {
  private controller: AbortController | null = null;
  private reader: ReadableStreamDefaultReader<Uint8Array> | null = null;
  private buffer = "";
  private cerrando = false;

  constructor(private url: string, private onMessage: SSEOnMessage) {}

  async conectar() {
    if (this.controller) return;
    this.cerrando = false;
    this.controller = new AbortController();
    try {
      const response = await fetch(this.url, { signal: this.controller.signal });
      if (!response.ok || !response.body) {
        this.cerrar();
        this.programarReconexion();
        return;
      }
      this.reader = response.body.getReader();
      await this.leer();
    } catch {
      if (!this.cerrando) this.programarReconexion();
    }
  }

  private async leer() {
    const decoder = new TextDecoder();
    while (!this.cerrando && this.reader) {
      const { value, done } = await this.reader.read();
      if (done) break;
      if (value) {
        this.buffer += decoder.decode(value, { stream: true });
        this.procesarBuffer();
      }
    }
    this.reader = null;
    if (!this.cerrando) this.programarReconexion();
  }

  private procesarBuffer() {
    const partes = this.buffer.split("\n\n");
    this.buffer = partes.pop() ?? "";
    for (const parte of partes) {
      const linea = parte.split("\n").find((l) => l.startsWith("data: "));
      if (linea) {
        const json = linea.slice("data: ".length);
        try {
          this.onMessage(JSON.parse(json) as ReporteEventoSSE);
        } catch {
          // Evento no parseable: se ignora.
        }
      }
    }
  }

  private programarReconexion() {
    if (this.cerrando) return;
    setTimeout(() => this.conectar(), 5000);
  }

  cerrar() {
    this.cerrando = true;
    this.controller?.abort();
    this.reader?.releaseLock?.();
    this.controller = null;
    this.reader = null;
    this.buffer = "";
  }
}
