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

// D22: la primera visita descarga solo el módulo de la misión abierta.
test("la primera visita descarga un solo módulo del motor", async ({ page }) => {
  const wasm: string[] = [];
  page.on("request", (r) => {
    if (r.url().endsWith(".wasm")) wasm.push(new URL(r.url()).pathname.split("/").pop()!);
  });
  await page.goto("/?sin-sw#mision=prereq-001-terminal");
  await esperarListo(page);
  expect(wasm).toEqual(["forja-prereq.wasm"]);
});

// D22: al pasar a una misión de otro módulo cambia el motor, y el progreso se conserva.
test("cambiar de módulo conserva el progreso", async ({ page }) => {
  await page.goto("/?sin-sw#mision=docker-001-primer-contenedor");
  await esperarListo(page);
  await escribir(page, "docker run -d --name forja-web -p 8080:80 nginx:1.30-alpine");
  await page.getByRole("button", { name: "Validar" }).click();
  await expect(page.locator("#xp")).toHaveText("50 XP");

  const pedido = page.waitForRequest((r) => r.url().endsWith("/forja-prereq.wasm"));
  await page.locator("#lista button").filter({ hasText: catalogoTitulo("prereq-001-terminal") }).click();
  await pedido;
  await page.waitForFunction(() => (window as any).__forja && document.querySelector("#acciones:not([hidden])"));
  await expect(page.locator("#titulo-mision")).toHaveText(catalogoTitulo("prereq-001-terminal"));
  for (const l of lineas(catalogo().find((m) => m.id === "prereq-001-terminal")!, "correcta")) await escribir(page, l);
  await page.getByRole("button", { name: "Validar" }).click();
  await expect(page.locator("#resultado")).toContainText("Misión superada");
  const xpPrereq = catalogoXP("prereq-001-terminal");
  await expect(page.locator("#xp")).toHaveText(`${50 + xpPrereq} XP`);

  // De vuelta al módulo de contenedores: la misión de Docker sigue superada.
  await page.locator("#lista button").filter({ hasText: catalogoTitulo("docker-001-primer-contenedor") }).click();
  await page.waitForFunction(() => document.querySelector("#acciones:not([hidden])"));
  await expect(page.locator("#xp")).toHaveText(`${50 + xpPrereq} XP`);
  await expect(page.locator("#lista button").filter({ hasText: catalogoTitulo("docker-001-primer-contenedor") })).toHaveAttribute("aria-label", /completada/);
});

function catalogoTitulo(id: string): string {
  return (catalogo().find((m) => m.id === id) as any).titulo;
}
function catalogoXP(id: string): number {
  return (catalogo().find((m) => m.id === id) as any).xp;
}
