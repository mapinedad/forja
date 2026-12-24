// Web Worker que aloja el motor WebAssembly. El motor no tiene acceso a red ni a procesos:
// solo emula (modelo de amenazas: el emulador nunca ejecuta comandos reales).
declare function importScripts(...urls: string[]): void;
const ctx: any = globalThis;

importScripts("wasm_exec.js");

const MAX_ARGS = 2 * 1024 * 1024;

async function iniciar() {
  try {
    const go = new ctx.Go();
    const resp = await fetch("forja.wasm");
    if (!resp.ok) throw new Error(`no se pudo descargar forja.wasm (${resp.status})`);
    const { instance } = await WebAssembly.instantiateStreaming(resp, go.importObject);
    go.run(instance); // el main de Go publica {tipo: "listo"} al terminar de cargar
  } catch (e) {
    ctx.postMessage({ tipo: "error", error: String(e) });
  }
}

ctx.addEventListener("message", (ev: MessageEvent) => {
  const { id, metodo, args } = ev.data ?? {};
  if (typeof id !== "number" || typeof metodo !== "string" || typeof args !== "string") return;
  if (args.length > MAX_ARGS) {
    ctx.postMessage({ id, res: JSON.stringify({ ok: false, error: "argumentos demasiado grandes" }) });
    return;
  }
  if (!ctx.forja) {
    ctx.postMessage({ id, res: JSON.stringify({ ok: false, error: "el motor aún no está listo" }) });
    return;
  }
  ctx.postMessage({ id, res: ctx.forja.llamar(metodo, args) });
});

iniciar();
