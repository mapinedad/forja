// Web Worker que aloja el motor WebAssembly de un módulo (D22): el módulo llega como nombre del
// worker (new Worker(url, {name})), no en la URL, que el Service Worker sirve sin query. El motor no
// tiene acceso a red ni a procesos: solo emula (modelo de amenazas: nunca ejecuta comandos reales).
declare function importScripts(...urls: string[]): void;
const ctx: any = globalThis;

importScripts("wasm_exec.js");

const MAX_ARGS = 2 * 1024 * 1024;
const modulo: string = typeof ctx.name === "string" ? ctx.name : "";
let cargado = false; // true cuando las misiones están cargadas y validadas en el motor

async function json(url: string) {
  const r = await fetch(url);
  if (!r.ok) throw new Error(`no se pudo descargar ${url} (${r.status})`);
  return r.json();
}

async function iniciar() {
  try {
    if (!/^[a-z]{1,32}$/.test(modulo)) throw new Error(`módulo del motor inválido: "${modulo}"`);
    const go = new ctx.Go();
    const listo = new Promise<void>((resolve) => (ctx.__forjaListo = resolve));
    // El WASM, el paquete de misiones del módulo y el índice se descargan a la vez.
    const wasm = fetch(`forja-${modulo}.wasm`);
    const paquete = json(`misiones-${modulo}.json`);
    const catalogo = json("misiones.json");
    const resp = await wasm;
    if (!resp.ok) throw new Error(`no se pudo descargar forja-${modulo}.wasm (${resp.status})`);
    const { instance } = await WebAssembly.instantiateStreaming(resp, go.importObject);
    go.run(instance); // el main de Go llama a __forjaListo al publicar globalThis.forja
    await listo;
    const args = JSON.stringify({ indice: (await catalogo).indice, archivos: (await paquete).archivos });
    const r = JSON.parse(ctx.forja.llamar("cargar", args));
    if (!r.ok) throw new Error(`misiones no válidas: ${r.error}`);
    cargado = true;
    ctx.postMessage({ tipo: "listo", modulo });
  } catch (e) {
    ctx.forja = undefined;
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
  if (!ctx.forja || !cargado || metodo === "cargar") {
    ctx.postMessage({ id, res: JSON.stringify({ ok: false, error: "el motor aún no está listo" }) });
    return;
  }
  ctx.postMessage({ id, res: ctx.forja.llamar(metodo, args) });
});

void iniciar();
