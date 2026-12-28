// Acceso al motor: emulado (WebAssembly en un Web Worker) o real (API de `forja ui`).

export interface Respuesta<T = any> {
  ok: boolean;
  datos?: T;
  error?: string;
}

export interface Motor {
  readonly modo: "emulado" | "real";
  llamar<T = any>(metodo: string, args?: Record<string, unknown>): Promise<T>;
}

export class ErrorMotor extends Error {}

const TIMEOUT_MS = 15_000;

/** Motor emulado: el WASM corre en un Worker que se puede terminar si se cuelga (T8). */
export class MotorEmulado implements Motor {
  readonly modo = "emulado" as const;
  private worker!: Worker;
  private seq = 0;
  private pendientes = new Map<number, { ok: (v: any) => void; ko: (e: Error) => void; t: number }>();
  private listo!: Promise<void>;
  onReinicio?: () => void;

  /** modulo: el WASM que se descarga (D22); lo indica `modulo` en misiones.json. */
  constructor(
    readonly modulo: string,
    private base = "./",
  ) {
    this.arrancar();
  }

  private arrancar() {
    this.worker = new Worker(this.base + "worker.js", { name: this.modulo });
    this.listo = new Promise((resolve, reject) => {
      const h = (ev: MessageEvent) => {
        if (ev.data?.tipo === "listo") {
          this.worker.removeEventListener("message", h);
          resolve();
        } else if (ev.data?.tipo === "error") {
          reject(new ErrorMotor(ev.data.error));
        }
      };
      this.worker.addEventListener("message", h);
    });
    this.worker.addEventListener("message", (ev: MessageEvent) => {
      const { id, res } = ev.data ?? {};
      const p = this.pendientes.get(id);
      if (!p) return;
      clearTimeout(p.t);
      this.pendientes.delete(id);
      let r: Respuesta;
      try {
        r = JSON.parse(res);
      } catch {
        p.ko(new ErrorMotor("respuesta ilegible del motor"));
        return;
      }
      if (r.ok) p.ok(r.datos);
      else p.ko(new ErrorMotor(r.error ?? "error"));
    });
  }

  esperar(): Promise<void> {
    return this.listo;
  }

  /** Termina el worker sin arrancar otro (cambio de módulo). */
  cerrar() {
    this.onReinicio = undefined;
    this.worker.terminate();
    for (const [, p] of this.pendientes) {
      clearTimeout(p.t);
      p.ko(new ErrorMotor("el motor se cerró"));
    }
    this.pendientes.clear();
  }

  /** Mata el worker (p. ej. si un comando se cuelga) y arranca uno nuevo. Se pierde el estado. */
  reiniciar() {
    this.worker.terminate();
    for (const [, p] of this.pendientes) {
      clearTimeout(p.t);
      p.ko(new ErrorMotor("el motor se reinició"));
    }
    this.pendientes.clear();
    this.arrancar();
    this.onReinicio?.();
  }

  async llamar<T = any>(metodo: string, args: Record<string, unknown> = {}): Promise<T> {
    await this.listo;
    const id = ++this.seq;
    return new Promise<T>((ok, ko) => {
      const t = window.setTimeout(() => {
        this.pendientes.delete(id);
        ko(new ErrorMotor("el motor no respondió a tiempo; se reinicia"));
        this.reiniciar();
      }, TIMEOUT_MS);
      this.pendientes.set(id, { ok, ko, t });
      this.worker.postMessage({ id, metodo, args: JSON.stringify(args) });
    });
  }
}

/** Motor real: habla con `forja ui` en 127.0.0.1 con el token de sesión (T1). */
export class MotorReal implements Motor {
  readonly modo = "real" as const;
  constructor(private token: string) {}

  private async pedir(metodo: string, ruta: string, cuerpo?: string) {
    const r = await fetch(ruta, {
      method: metodo,
      headers: { Authorization: "Bearer " + this.token, "Content-Type": "application/json" },
      body: cuerpo,
      credentials: "omit",
      cache: "no-store",
    });
    let j: Respuesta;
    try {
      j = await r.json();
    } catch {
      throw new ErrorMotor(`respuesta no válida del servidor local (${r.status})`);
    }
    if (!j.ok) throw new ErrorMotor(j.error ?? `error ${r.status}`);
    return j.datos;
  }

  async llamar<T = any>(metodo: string, args: Record<string, any> = {}): Promise<T> {
    const id = encodeURIComponent(String(args.id ?? ""));
    switch (metodo) {
      case "misiones":
        return this.pedir("GET", "/api/misiones");
      case "mision":
        return this.pedir("GET", `/api/misiones/${id}`);
      case "iniciar":
        return this.pedir("POST", `/api/misiones/${id}/start`, "{}");
      case "validar":
        return this.pedir("POST", `/api/misiones/${id}/check`, "{}");
      case "reiniciar":
        return this.pedir("POST", `/api/misiones/${id}/reset`, "{}");
      case "pista":
        return this.pedir("POST", `/api/misiones/${id}/pista`, "{}");
      case "exportar":
        return this.pedir("GET", "/api/progreso");
      case "importar":
        return this.pedir("PUT", "/api/progreso", String(args.json ?? ""));
    }
    throw new ErrorMotor(`en modo real no existe "${metodo}": usa tu propia terminal`);
  }
}
