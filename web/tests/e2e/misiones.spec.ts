import { expect, test } from "@playwright/test";
import { catalogo, escribir, esperarListo, lineas } from "./util";

// Criterio de aceptación en modo emulado, a través de la interfaz real (teclado + botón Validar).
for (const m of catalogo().filter((x) => x.modos.includes("emulado"))) {
  for (const caso of ["correcta", "incorrecta"] as const) {
    test(`${m.id}: la solución ${caso} ${caso === "correcta" ? "pasa" : "falla"}`, async ({ page }) => {
      await page.goto(`/?sin-sw#mision=${m.id}`);
      await esperarListo(page);
      await expect(page.locator("#titulo-mision")).toBeVisible();
      for (const l of lineas(m, caso)) await escribir(page, l);
      await page.getByRole("button", { name: "Validar" }).click();
      const res = page.locator("#resultado");
      if (caso === "correcta") await expect(res).toContainText("Misión superada");
      else await expect(res).toContainText("Todavía no");
    });
  }
}

test("pistas graduadas y solución bloqueada hasta usarlas", async ({ page }) => {
  await page.goto("/?sin-sw#mision=docker-001-primer-contenedor");
  await esperarListo(page);
  const sol = page.locator("#solucion summary");
  await expect(sol).toContainText("disponible al superar");
  for (let i = 1; i <= 3; i++) {
    await page.locator("#btn-pista").click();
    await expect(page.locator("#pistas li")).toHaveCount(i);
  }
  await expect(page.locator("#btn-pista")).toBeDisabled();
  await expect(page.locator("#solucion summary")).toContainText("Ver la solución");
});

test("el progreso sobrevive a recargar la página (IndexedDB)", async ({ page }) => {
  await page.goto("/?sin-sw#mision=docker-001-primer-contenedor");
  await esperarListo(page);
  await escribir(page, "docker run -d --name forja-web -p 8080:80 nginx:1.30-alpine");
  await page.getByRole("button", { name: "Validar" }).click();
  await expect(page.locator("#xp")).toHaveText("50 XP");
  await page.reload();
  await esperarListo(page);
  await expect(page.locator("#xp")).toHaveText("50 XP");
});

test("nano abre el editor y kubectl apply usa el archivo", async ({ page }) => {
  await page.goto("/?sin-sw#mision=k8s-010-deployment");
  await esperarListo(page);
  await escribir(page, "nano ns.yaml");
  await expect(page.locator("#editor")).toBeVisible();
  await page.locator("#editor-texto").fill("apiVersion: v1\nkind: Namespace\nmetadata:\n  name: forja-prueba\n");
  await page.locator("#editor-guardar").click();
  await expect(page.locator("#editor")).toBeHidden();
  await escribir(page, "kubectl apply -f ns.yaml");
  await escribir(page, "kubectl get ns forja-prueba");
  await expect(page.locator(".xterm-rows")).toContainText("forja-prueba");
});
