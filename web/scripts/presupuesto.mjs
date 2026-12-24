// Presupuestos de tamaño (docs/ARQUITECTURA.md §8). Falla (exit 1) si se exceden. Mide gzip -9.
import { gzipSync } from "node:zlib";
import { readFileSync, readdirSync } from "node:fs";
import { join } from "node:path";

const KB = 1024, MB = 1024 * 1024;
const gz = (f) => gzipSync(readFileSync(join("dist", f)), { level: 9 }).length;
const inicial = ["index.html", "app.js", "styles.css", "xterm.css"];
const todos = readdirSync("dist");
const medidas = {
  "motor.wasm (gzip)": [gz("forja.wasm"), 2.5 * MB],
  "JS+CSS inicial (gzip)": [inicial.reduce((a, f) => a + gz(f), 0), 300 * KB],
  "carga total primera visita (gzip)": [todos.reduce((a, f) => a + gz(f), 0), 3.2 * MB],
};
let ok = true;
for (const [n, [v, max]] of Object.entries(medidas)) {
  const pasa = v <= max;
  ok &&= pasa;
  console.log(`${pasa ? "✓" : "✗"} ${n}: ${(v / KB).toFixed(1)} KB (máximo ${(max / KB).toFixed(0)} KB)`);
}
process.exit(ok ? 0 : 1);
