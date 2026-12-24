import { expect, test } from "@playwright/test";
import { spawn, type ChildProcess } from "node:child_process";
import { esperarListo } from "./util";

// Servidor con el ancho de banda limitado a 2 Mbps (256 KB/s) para TODO el tráfico,
// incluido el del Web Worker que descarga el motor.
let lento: ChildProcess;
test.beforeAll(async () => {
  lento = spawn("node", ["scripts/servir.mjs", "4174", "256"], { stdio: "ignore" });
  await new Promise((r) => setTimeout(r, 800));
});
test.afterAll(() => lento?.kill());

// Presupuestos de carga y de memoria (docs/ARQUITECTURA.md §8). Requieren Chromium (CDP).
test("carga a 2 Mbps: texto ≤ 2 s; terminal ≤ 12 s; visita en caché ≤ 1.5 s", async ({ page }) => {
  const t0 = Date.now();
  await page.goto("http://127.0.0.1:4174/#mision=docker-001-primer-contenedor");
  await page.locator("#titulo-mision").waitFor();
  const tTexto = Date.now() - t0;
  await esperarListo(page);
  const tListo = Date.now() - t0;
  // Segunda visita: el Service Worker (127.0.0.1 es un contexto seguro) sirve todo desde caché.
  await page.evaluate(() => navigator.serviceWorker.ready.then(() => true));
  await page.waitForFunction(() => navigator.serviceWorker.controller !== null, null, { timeout: 60_000 });
  await page.reload();
  const t1 = Date.now();
  await esperarListo(page);
  const tCache = Date.now() - t1;
  console.log(`texto=${tTexto}ms terminal=${tListo}ms cache=${tCache}ms`);
  expect(tTexto).toBeLessThanOrEqual(2000);
  expect(tListo).toBeLessThanOrEqual(12000);
  expect(tCache).toBeLessThanOrEqual(1500);
});

test("estrés: 10 000 comandos sin fugas (Go heap ≤ 150 MB, crecimiento ≤ 10 %)", async ({ page }) => {
  await page.goto("/?sin-sw#mision=k8s-010-deployment");
  await esperarListo(page);
  const r = await page.evaluate(async () => {
    const m = (window as any).__forja.motor;
    const cmds = [
      "docker run -d --name forja-web -p 8080:80 nginx:1.30-alpine",
      "docker ps -a",
      "docker rm -f forja-web",
      "kubectl create deployment web --image=nginx:1.30-alpine --replicas=3 -n forja-k8s-010",
      "kubectl get pods -n forja-k8s-010 -o json",
      "kubectl delete deployment web -n forja-k8s-010",
    ];
    let mitad = 0;
    for (let i = 0; i < 10000; i++) {
      await m.llamar("exec", { linea: cmds[i % cmds.length] });
      if (i === 4999) mitad = (await m.llamar("memoria")).heap_alloc;
    }
    const fin = await m.llamar("memoria");
    return { mitad, fin: fin.heap_alloc, sys: fin.sys };
  });
  console.log(`heap mitad=${(r.mitad / 1048576).toFixed(1)}MB fin=${(r.fin / 1048576).toFixed(1)}MB sys=${(r.sys / 1048576).toFixed(1)}MB`);
  expect(r.sys).toBeLessThanOrEqual(150 * 1024 * 1024);
  expect(r.fin).toBeLessThanOrEqual(r.mitad * 1.1 + 1024 * 1024);
});
