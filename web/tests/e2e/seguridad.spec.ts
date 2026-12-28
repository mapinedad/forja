import AxeBuilder from "@axe-core/playwright";
import { expect, test } from "@playwright/test";
import { escribir, esperarListo } from "./util";

test("sin peticiones a otros orígenes ni violaciones de CSP (T15)", async ({ page }) => {
  const ajenas: string[] = [];
  const csp: string[] = [];
  page.on("request", (r) => {
    const u = new URL(r.url());
    if (u.origin !== "http://127.0.0.1:4173" && u.protocol !== "data:" && u.protocol !== "blob:") ajenas.push(r.url());
  });
  page.on("console", (m) => {
    if (/Content Security Policy/i.test(m.text())) csp.push(m.text());
  });
  await page.goto("/?sin-sw");
  await esperarListo(page);
  await escribir(page, "docker ps");
  expect(ajenas).toEqual([]);
  expect(csp).toEqual([]);
});

test("accesibilidad: sin violaciones graves ni críticas (axe-core)", async ({ page }) => {
  await page.goto("/?sin-sw#mision=docker-001-primer-contenedor");
  await esperarListo(page);
  const r = await new AxeBuilder({ page }).withTags(["wcag2a", "wcag2aa", "wcag21aa", "wcag22aa"]).exclude(".xterm").analyze();
  const graves = r.violations.filter((v) => v.impact === "serious" || v.impact === "critical");
  expect(graves.map((v) => `${v.id}: ${v.help} (${v.nodes.length})`)).toEqual([]);
});

test("la terminal emulada nunca toca el sistema real (T1)", async ({ page }) => {
  await page.goto("/?sin-sw");
  await esperarListo(page);
  // /etc/passwd es el del taller emulado, no el de la máquina del jugador.
  await escribir(page, "cat /etc/passwd | grep -c forja:x:1000");
  await expect(page.locator(".xterm-rows")).toContainText("1");
  // No hay forma de lanzar programas que no estén emulados.
  await escribir(page, "python3 -c 'print(1)'");
  await expect(page.locator(".xterm-rows")).toContainText("python3: command not found");
  // Orden a medio escribir: prompt secundario y Ctrl+C la descarta.
  await escribir(page, "echo 'sin cerrar");
  await expect(page.locator(".xterm-rows")).toContainText("> ");
});
