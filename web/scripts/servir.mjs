// Servidor estático mínimo para las pruebas e2e (solo 127.0.0.1).
// Uso: node scripts/servir.mjs PUERTO [KBPS]
// - Comprime con gzip como GitHub Pages (Accept-Encoding).
// - Con KBPS limita el ancho de banda TOTAL del servidor (incluye las descargas del Web Worker,
//   que la emulación de red de CDP no limita) y añade 100 ms de latencia por respuesta.
import { createServer } from "node:http";
import { readFile } from "node:fs/promises";
import { extname, join, normalize } from "node:path";
import { gzipSync } from "node:zlib";

const tipos = { ".html": "text/html; charset=utf-8", ".js": "text/javascript", ".css": "text/css", ".json": "application/json", ".wasm": "application/wasm", ".webmanifest": "application/manifest+json" };
const raiz = join(process.cwd(), "dist");
const puerto = Number(process.argv[2] ?? 4173);
const kbps = Number(process.argv[3] ?? 0);
const dormir = (ms) => new Promise((r) => setTimeout(r, ms));
let libreDesde = 0; // cubo de tokens compartido: simula un único enlace de red

async function enviar(res, data) {
  if (!kbps) return res.end(data);
  await dormir(100);
  const bps = kbps * 1024;
  for (let i = 0; i < data.length; i += 16 * 1024) {
    const trozo = data.subarray(i, i + 16 * 1024);
    const ahora = Date.now();
    const inicio = Math.max(ahora, libreDesde);
    libreDesde = inicio + (trozo.length / bps) * 1000;
    await dormir(libreDesde - ahora);
    res.write(trozo);
  }
  res.end();
}

createServer(async (req, res) => {
  const ruta = normalize(decodeURIComponent(new URL(req.url, "http://x").pathname)).replace(/^(\.\.[/\\])+/, "");
  const archivo = join(raiz, ruta.endsWith("/") ? ruta + "index.html" : ruta);
  if (!archivo.startsWith(raiz)) return res.writeHead(403).end();
  let data;
  try {
    data = await readFile(archivo);
  } catch {
    return res.writeHead(404).end("no existe");
  }
  const headers = { "Content-Type": tipos[extname(archivo)] ?? "application/octet-stream", "Cache-Control": "no-cache" };
  if (/\bgzip\b/.test(req.headers["accept-encoding"] ?? "")) {
    data = gzipSync(data, { level: 6 });
    headers["Content-Encoding"] = "gzip";
  }
  res.writeHead(200, headers);
  await enviar(res, data);
}).listen(puerto, "127.0.0.1", () => console.log(`sirviendo dist/ en http://127.0.0.1:${puerto}${kbps ? ` a ${kbps} KB/s` : ""}`));
