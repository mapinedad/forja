// Presupuestos de tamaño (docs/ARQUITECTURA.md §8). Falla (exit 1) si se exceden. Mide gzip -9.
// Con un WASM por módulo (D22), la primera visita descarga la aplicación y un solo módulo: se mide
// el peor caso (el módulo más pesado con su paquete de misiones).
import { gzipSync } from "node:zlib";
import { readFileSync, readdirSync } from "node:fs";
import { join } from "node:path";

const KB = 1024, MB = 1024 * 1024;
const gz = (f) => gzipSync(readFileSync(join("dist", f)), { level: 9 }).length;
const inicial = ["index.html", "app.js", "styles.css", "xterm.css"];
const todos = readdirSync("dist");
const esModulo = (f) => /^(forja-[a-z]+\.wasm|misiones-[a-z]+\.json)$/.test(f);
const modulos = todos.filter((f) => /^forja-[a-z]+\.wasm$/.test(f)).map((f) => f.slice(6, -5));
if (modulos.length === 0) {
  console.error("no hay módulos forja-<módulo>.wasm en dist/");
  process.exit(1);
}
const app = todos.filter((f) => !esModulo(f) && f !== "LICENCIAS-TERCEROS.txt").reduce((a, f) => a + gz(f), 0);
const medidas = {};
for (const m of modulos) medidas[`motor ${m} (forja-${m}.wasm, gzip)`] = [gz(`forja-${m}.wasm`), 2.5 * MB];
medidas["JS+CSS inicial (gzip)"] = [inicial.reduce((a, f) => a + gz(f), 0), 300 * KB];
const peor = Math.max(...modulos.map((m) => gz(`forja-${m}.wasm`) + gz(`misiones-${m}.json`)));
medidas["carga total primera visita: aplicación + módulo más pesado (gzip)"] = [app + peor, 3.2 * MB];
let ok = true;
for (const [n, [v, max]] of Object.entries(medidas)) {
  const pasa = v <= max;
  ok &&= pasa;
  console.log(`${pasa ? "✓" : "✗"} ${n}: ${(v / KB).toFixed(1)} KB (máximo ${(max / KB).toFixed(0)} KB)`);
}
process.exit(ok ? 0 : 1);
