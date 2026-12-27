// Construye web/dist: bundle de TypeScript, motor WASM, catálogo estático y Service Worker.
// Requiere haber generado antes web/gen/forja.wasm, web/gen/wasm_exec.js y web/gen/misiones.json (make web).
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
for (const f of ["forja.wasm", "wasm_exec.js", "misiones.json"]) {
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
for (const f of ["forja.wasm", "wasm_exec.js", "misiones.json"]) cpSync(join(gen, f), join("dist", f));
// Aviso de licencias de terceros (lo genera scripts/licencias-terceros.sh desde `make web`).
if (existsSync(join(gen, "LICENCIAS-TERCEROS.txt"))) cpSync(join(gen, "LICENCIAS-TERCEROS.txt"), join("dist", "LICENCIAS-TERCEROS.txt"));

// Service Worker: precarga todo (uso sin conexión) y versiona la caché por contenido.
const archivos = readdirSync("dist").filter((f) => f !== "sw.js").sort();
const h = createHash("sha256");
for (const f of archivos) h.update(f).update(readFileSync(join("dist", f)));
const version = h.digest("hex").slice(0, 16);
const sw = `// Generado por scripts/build.mjs. Caché versionada por contenido; nunca intercepta /api/.
const CACHE = "forja-${version}";
const ARCHIVOS = ${JSON.stringify(["./", ...archivos])};
self.addEventListener("install", (e) => e.waitUntil(caches.open(CACHE).then((c) => c.addAll(ARCHIVOS)).then(() => self.skipWaiting())));
self.addEventListener("activate", (e) => e.waitUntil(caches.keys().then((ks) => Promise.all(ks.filter((k) => k !== CACHE).map((k) => caches.delete(k)))).then(() => self.clients.claim())));
self.addEventListener("fetch", (e) => {
  const u = new URL(e.request.url);
  if (e.request.method !== "GET" || u.origin !== location.origin || u.pathname.includes("/api/")) return;
  e.respondWith(caches.match(e.request, { ignoreSearch: true }).then((r) => r || fetch(e.request)));
});
`;
writeFileSync("dist/sw.js", sw);
console.log(`dist/ listo (${archivos.length + 1} archivos, versión ${version})`);
