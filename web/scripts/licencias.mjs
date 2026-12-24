// Revisa las licencias de las dependencias que se DISTRIBUYEN en el sitio (dependencies, no devDependencies).
import { readFileSync } from "node:fs";

const permitidas = new Set(["MIT", "Apache-2.0", "BSD-2-Clause", "BSD-3-Clause", "ISC", "0BSD"]);
const pkg = JSON.parse(readFileSync("package.json", "utf8"));
let ok = true;
for (const dep of Object.keys(pkg.dependencies ?? {})) {
  const p = JSON.parse(readFileSync(`node_modules/${dep}/package.json`, "utf8"));
  const lic = typeof p.license === "string" ? p.license : JSON.stringify(p.license);
  const pasa = permitidas.has(lic);
  ok &&= pasa;
  console.log(`${pasa ? "✓" : "✗"} ${dep}@${p.version}: ${lic}`);
}
process.exit(ok ? 0 : 1);
