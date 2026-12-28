// Construye web/dist: bundle de TypeScript, motor WASM, catálogo estático y Service Worker.
// Requiere haber generado antes (make web) web/gen/wasm_exec.js, web/gen/misiones.json y, por cada
// módulo del motor (D22), web/gen/forja-<módulo>.wasm y web/gen/misiones-<módulo>.json.
import { build } from "esbuild";
import { createHash } from "node:crypto";
import { cpSync, existsSync, mkdirSync, readdirSync, readFileSync, rmSync, writeFileSync } from "node:fs";
import { join } from "node:path";

const unit = process.argv.includes("--unit");

if (unit) {
  rmSync("dist-test", { recursive: true, force: true });
  const entradas = readdirSync("tests/unit").filter((f) => f.endsWith(".test.ts")).map((f) => join("tests/unit", f));
  await build({ entryPoints: entradas, outdir: "dist-test", bundle: true, platform: "node", format: "esm", outExtension: { ".js": ".mjs" }, logLevel: "warning" });
  process.exit(0);
}

const gen = "gen";
const modulos = existsSync(join(gen, "misiones.json")) ? [...new Set(JSON.parse(readFileSync(join(gen, "misiones.json"), "utf8")).misiones.map((m) => m.modulo))] : [];
const deGen = ["wasm_exec.js", "misiones.json", ...modulos.flatMap((m) => [`forja-${m}.wasm`, `misiones-${m}.json`])];
for (const f of deGen) {
  if (!existsSync(join(gen, f))) {
    console.error(`falta ${gen}/${f}: ejecuta "make web" desde la raíz del repositorio`);
    process.exit(1);
  }
}
rmSync("dist", { recursive: true, force: true });
mkdirSync("dist");
await build({ entryPoints: ["src/main.ts"], outfile: "dist/app.js", bundle: true, format: "esm", minify: true, sourcemap: false, target: "es2022", logLevel: "warning", legalComments: "eof" });
await build({ entryPoints: ["src/worker.ts"], outfile: "dist/worker.js", bundle: true, format: "iife", minify: true, target: "es2022", logLevel: "warning" });
cpSync("public", "dist", { recursive: true });
cpSync("node_modules/@xterm/xterm/css/xterm.css", "dist/xterm.css");
for (const f of deGen) cpSync(join(gen, f), join("dist", f));
// Aviso de licencias de terceros (lo genera scripts/licencias-terceros.sh desde `make web`).
if (existsSync(join(gen, "LICENCIAS-TERCEROS.txt"))) cpSync(join(gen, "LICENCIAS-TERCEROS.txt"), join("dist", "LICENCIAS-TERCEROS.txt"));

// Service Worker: precarga la aplicación (uso sin conexión) y versiona la caché por contenido.
// Los módulos del motor no se precargan (cada jugador descargaría todos, D22): se guardan en la
// caché la primera vez que se usan, y desde entonces funcionan sin conexión.
const archivos = readdirSync("dist").filter((f) => f !== "sw.js").sort();
const esModulo = (f) => /^(forja-[a-z]+\.wasm|misiones-[a-z]+\.json)$/.test(f);
const h = createHash("sha256");
for (const f of archivos) h.update(f).update(readFileSync(join("dist", f)));
const version = h.digest("hex").slice(0, 16);
const sw = `// Generado por scripts/build.mjs. Caché versionada por contenido; nunca intercepta /api/.
// Se registra como sw.js?m=<módulo>: precarga la aplicación y el módulo que ya se usó (D22).
// Los demás módulos se guardan en la caché la primera vez que se descargan.
const CACHE = "forja-${version}";
const ARCHIVOS = ${JSON.stringify(["./", ...archivos.filter((f) => !esModulo(f))])};
const MODULOS = ${JSON.stringify(modulos)};
const MODULO = /\\/(forja-[a-z]+\\.wasm|misiones-[a-z]+\\.json)$/;
const usados = (new URL(location.href).searchParams.get("m") || "").split(",").filter((m) => MODULOS.includes(m));
const PRECARGA = [...ARCHIVOS, ...usados.flatMap((m) => ["forja-" + m + ".wasm", "misiones-" + m + ".json"])];
self.addEventListener("install", (e) => e.waitUntil(caches.open(CACHE).then((c) => c.addAll(PRECARGA)).then(() => self.skipWaiting())));
self.addEventListener("activate", (e) => e.waitUntil(caches.keys().then((ks) => Promise.all(ks.filter((k) => k !== CACHE).map((k) => caches.delete(k)))).then(() => self.clients.claim())));
self.addEventListener("fetch", (e) => {
  const u = new URL(e.request.url);
  if (e.request.method !== "GET" || u.origin !== location.origin || u.pathname.includes("/api/")) return;
  let guardar = Promise.resolve();
  const resp = caches.match(e.request, { ignoreSearch: true }).then((r) => {
    if (r) return r;
    return fetch(e.request).then((red) => {
      if (red.ok && MODULO.test(u.pathname)) {
        const copia = red.clone();
        guardar = caches.open(CACHE).then((c) => c.put(e.request, copia));
      }
      return red;
    });
  });
  e.respondWith(resp);
  e.waitUntil(resp.then(() => guardar, () => undefined));
});
`;
writeFileSync("dist/sw.js", sw);
console.log(`dist/ listo (${archivos.length + 1} archivos, versión ${version})`);
