import EventSource from "react-native-sse";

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

/** Devuelve un access token. Con `renovar = true` debe renovar la sesión antes. */
type ObtenerToken = (renovar?: boolean) => Promise<string | null>;

const DEBUG_SSE = true; // ponlo en false cuando termines de depurar
const ESPERA_MIN_MS = 2_000;
const ESPERA_MAX_MS = 30_000;

const log = (...args: unknown[]) => {
  if (DEBUG_SSE) console.log("[SSE]", ...args);
};

class TicketError extends Error {
  constructor(public status: number) {
    super(`No se pudo obtener el ticket SSE (HTTP ${status}).`);
  }
}

/** Resume un evento de error de react-native-sse: tipo, estado HTTP y mensaje. */
function describirError(event: unknown) {
  const e = event as { type?: string; xhrStatus?: number; message?: string };
  return { tipo: e.type, status: e.xhrStatus, mensaje: e.message };
}

export class SSEClient {
  private eventSource: EventSource | null = null;
  private controller: AbortController | null = null;
  private cerrando = true;
  private conectando = false;
  private timeout: ReturnType<typeof setTimeout> | null = null;
  private intentos = 0;
  private vigilanciaEOF: ReturnType<typeof setTimeout> | null = null;

  constructor(
    private ticketUrl: string,
    private streamUrl: string,
    private obtenerToken: ObtenerToken,
    private onMessage: SSEOnMessage,
    private onSesionInvalida?: () => void,
  ) {}

  private async pedirTicket(signal: AbortSignal, renovar: boolean): Promise<string> {
    const token = await this.obtenerToken(renovar);
    if (!token) throw new TicketError(401);

    const res = await fetch(this.ticketUrl, {
      method: "POST",
      headers: { Authorization: `Bearer ${token}` },
      signal,
    });
    log("Ticket:", res.status);
    if (!res.ok) throw new TicketError(res.status);

    const { ticket } = (await res.json()) as { ticket?: string };
    if (!ticket) throw new Error("El servidor no devolvió un ticket SSE.");
    return ticket;
  }

  /** Un 401 se reintenta una sola vez, renovando antes la sesión. */
  private async obtenerTicket(signal: AbortSignal): Promise<string> {
    try {
      return await this.pedirTicket(signal, false);
    } catch (error) {
      if (error instanceof TicketError && error.status === 401) {
        log("Token rechazado; se intenta renovar la sesión");
        return await this.pedirTicket(signal, true);
      }
      throw error;
    }
  }

  async conectar() {
    if (this.cerrando || this.conectando || this.eventSource) return;
    this.conectando = true;

    const controller = new AbortController();
    this.controller = controller;

    try {
      const ticket = await this.obtenerTicket(controller.signal);
      if (this.cerrando || controller.signal.aborted) return;

      const separador = this.streamUrl.includes("?") ? "&" : "?";
      const url = `${this.streamUrl}${separador}ticket=${encodeURIComponent(ticket)}`;

      const source = new EventSource(url, {
        headers: { Accept: "text/event-stream" },
        timeout: 0,
        pollingInterval: 0,
        debug: false,
      });
      this.eventSource = source;

      source.addEventListener("open", () => {
        if (this.eventSource !== source || this.cerrando) return;
        this.intentos = 0;
        log("Conexión establecida");
      });

      source.addEventListener("message", (event) => {
        if (this.eventSource !== source || this.cerrando) return;
        if (!event.data) return;
        try {
          const evt = JSON.parse(event.data) as ReporteEventoSSE;
          log("Evento:", evt.tipo, evt.reporte_id);
          this.onMessage(evt);
        } catch (error) {
          console.warn("[SSE] Error procesando evento:", error);
        }
      });

      source.addEventListener("error", (event) => {
        if (this.eventSource !== source || this.cerrando) return;
        console.warn("[SSE] Error en la conexión:", describirError(event));
        this.reconectar(source);
      });

      source.addEventListener("close", () => {
        if (this.eventSource !== source || this.cerrando) return;
        console.warn("[SSE] El servidor cerró la conexión");
        this.reconectar(source);
      });
      this.vigilarFinStream(source);
    } catch (error) {
      if (this.cerrando || controller.signal.aborted) return;

      if (error instanceof TicketError && error.status === 401) {
        console.warn("[SSE] La sesión ya no es válida; no se reintenta.");
        this.cerrar();
        this.onSesionInvalida?.();
        return;
      }

      console.warn("[SSE] Error obteniendo el ticket:", error);
      this.programarReconexion();
    } finally {
      if (this.controller === controller) this.controller = null;
      this.conectando = false;

      // Si se reinició el cliente mientras conectaba, este intento se abortó:
      // se vuelve a intentar enseguida, sin penalización.
      if (
        controller.signal.aborted &&
        !this.cerrando &&
        !this.eventSource &&
        this.timeout === null
      ) {
        void this.conectar();
      }
    }
  }

  private reconectar(source: EventSource) {
    if (this.eventSource !== source || this.cerrando) return;
    if (this.vigilanciaEOF !== null) {
      clearTimeout(this.vigilanciaEOF);
      this.vigilanciaEOF = null;
    }
    this.eventSource = null;
    source.close();
    this.programarReconexion();
  }

  private programarReconexion() {
    if (this.cerrando || this.timeout !== null) return;

    // Espera creciente (2, 4, 8… hasta 30 s) con algo de azar, para que los
    // celulares no reconecten todos a la vez tras un reinicio del servidor.
    const base = Math.min(ESPERA_MAX_MS, ESPERA_MIN_MS * 2 ** this.intentos);
    const espera = base / 2 + Math.random() * (base / 2);
    this.intentos += 1;
    log(`Reintento ${this.intentos} en ${Math.round(espera)} ms`);

    this.timeout = setTimeout(() => {
      this.timeout = null;
      void this.conectar();
    }, espera);
  }

  cerrar() {
    this.cerrando = true;

    if (this.timeout !== null) {
      clearTimeout(this.timeout);
      this.timeout = null;
    }

    this.controller?.abort();
    this.controller = null;

    this.eventSource?.close();
    if (this.vigilanciaEOF !== null) {
      clearTimeout(this.vigilanciaEOF);
      this.vigilanciaEOF = null;
    }
    this.eventSource = null;
  }

  iniciar() {
    if (!this.cerrando) return;
    this.cerrando = false;
    this.intentos = 0;
    void this.conectar();
  }

  /**
   * react-native-sse 1.2.1 no emite un evento cuando un HTTP 2xx
   * termina normalmente. Detectamos el EOF mediante el XHR interno.
   */
  private vigilarFinStream(source: EventSource) {
    const revisar = () => {
      this.vigilanciaEOF = null;

      if (this.eventSource !== source || this.cerrando) return;

      // _xhr existe en la implementación 1.2.1, aunque no está
      // declarado en sus tipos públicos.
      const xhr = (
        source as unknown as {
          _xhr?: { readyState: number; status: number } | null;
        }
      )._xhr;

      if (xhr?.readyState === 4) {
        if (xhr.status >= 200 && xhr.status < 400) {
          log("El stream terminó normalmente (EOF)");
          this.reconectar(source);
        }
        return;
      }

      this.vigilanciaEOF = setTimeout(revisar, 500);
    };

    this.vigilanciaEOF = setTimeout(revisar, 500);
  }
}