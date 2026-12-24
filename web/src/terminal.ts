// Terminal emulada sobre xterm.js con edición de línea mínima e historial.
import { Terminal } from "@xterm/xterm";
import { FitAddon } from "@xterm/addon-fit";

const PROMPT = "\x1b[1;32mforja\x1b[0m:\x1b[1;34m~\x1b[0m$ ";
const MAX_LINEA = 8 * 1024;

export class Consola {
  readonly term: Terminal;
  private fit = new FitAddon();
  private linea = "";
  private cursor = 0;
  private hist: string[] = [];
  private pos = 0;
  private ocupada = false;
  private cola: string[] = [];
  /** Comandos completados (lo usan las pruebas e2e para sincronizarse). */
  comandos = 0;

  constructor(contenedor: HTMLElement, private onLinea: (l: string) => Promise<void>) {
    this.term = new Terminal({
      convertEol: true,
      cursorBlink: true,
      scrollback: 2000,
      screenReaderMode: true,
      fontFamily: "ui-monospace, SFMono-Regular, Menlo, Consolas, monospace",
      fontSize: 14,
      theme: { background: "#0f1419", foreground: "#e6e1cf" },
    });
    this.term.loadAddon(this.fit);
    this.term.open(contenedor);
    this.ajustar();
    new ResizeObserver(() => this.ajustar()).observe(contenedor);
    this.term.onData((d) => this.datos(d));
  }

  ajustar() {
    try {
      this.fit.fit();
    } catch {
      /* contenedor oculto */
    }
  }

  escribir(s: string) {
    this.term.write(s);
  }

  prompt() {
    this.term.write(PROMPT);
  }

  enfocar() {
    this.term.focus();
  }

  limpiar() {
    this.term.clear();
  }

  /** Ejecuta una línea como si se hubiera escrito (para pruebas y botones). */
  async ejecutar(l: string) {
    this.term.write(l + "\r\n");
    await this.enviar(l);
  }

  private redibujar() {
    this.term.write("\r\x1b[2K" + PROMPT + this.linea);
    const atras = this.linea.length - this.cursor;
    if (atras > 0) this.term.write(`\x1b[${atras}D`);
  }

  private async enviar(l: string) {
    if (l.trim()) {
      this.hist.push(l);
      if (this.hist.length > 500) this.hist.shift();
    }
    this.pos = this.hist.length;
    this.ocupada = true;
    try {
      await this.onLinea(l);
    } finally {
      this.comandos++;
      this.ocupada = false;
      this.prompt();
      const sig = this.cola.shift();
      if (sig !== undefined) {
        this.term.write(sig + "\r\n");
        await this.enviar(sig);
      }
    }
  }

  private datos(d: string) {
    // Pegado de varias líneas: se encolan.
    if (d.length > 1 && /[\r\n]/.test(d)) {
      const partes = d.replace(/\r\n/g, "\n").replace(/\r/g, "\n").split("\n");
      const ultima = partes.pop() ?? "";
      for (const p of partes) {
        const l = (this.linea + p).slice(0, MAX_LINEA);
        this.linea = "";
        this.cursor = 0;
        if (this.ocupada) this.cola.push(l);
        else {
          this.term.write(p + "\r\n");
          void this.enviar(l);
        }
      }
      this.linea = ultima;
      this.cursor = ultima.length;
      if (!this.ocupada) this.redibujar();
      return;
    }
    switch (d) {
      case "\r": {
        if (this.ocupada) return;
        const l = this.linea;
        this.linea = "";
        this.cursor = 0;
        this.term.write("\r\n");
        void this.enviar(l);
        return;
      }
      case "\x7f": // retroceso
        if (this.cursor > 0) {
          this.linea = this.linea.slice(0, this.cursor - 1) + this.linea.slice(this.cursor);
          this.cursor--;
          this.redibujar();
        }
        return;
      case "\x03": // Ctrl+C
        this.term.write("^C\r\n");
        this.linea = "";
        this.cursor = 0;
        this.prompt();
        return;
      case "\x0c": // Ctrl+L
        this.term.clear();
        this.redibujar();
        return;
      case "\x1b[A": // arriba
        if (this.pos > 0) {
          this.pos--;
          this.linea = this.hist[this.pos];
          this.cursor = this.linea.length;
          this.redibujar();
        }
        return;
      case "\x1b[B": // abajo
        if (this.pos < this.hist.length) {
          this.pos++;
          this.linea = this.hist[this.pos] ?? "";
          this.cursor = this.linea.length;
          this.redibujar();
        }
        return;
      case "\x1b[D":
        if (this.cursor > 0) {
          this.cursor--;
          this.term.write(d);
        }
        return;
      case "\x1b[C":
        if (this.cursor < this.linea.length) {
          this.cursor++;
          this.term.write(d);
        }
        return;
    }
    if (d.startsWith("\x1b")) return; // otras secuencias de escape: se ignoran
    const limpio = d.replace(/[\x00-\x1f]/g, "");
    if (!limpio || this.linea.length + limpio.length > MAX_LINEA) return;
    this.linea = this.linea.slice(0, this.cursor) + limpio + this.linea.slice(this.cursor);
    this.cursor += limpio.length;
    this.redibujar();
  }
}
