import { readFileSync } from "node:fs";
import { join } from "node:path";
import type { Page } from "@playwright/test";

export interface MisionCat {
  id: string;
  ruta: string;
  modos: string[];
}

export function catalogo(): MisionCat[] {
  return JSON.parse(readFileSync("dist/misiones.json", "utf8")).misiones;
}

/** Comandos de un script de solución (mismas reglas que la prueba Go del emulador). */
export function lineas(m: MisionCat, caso: "correcta" | "incorrecta"): string[] {
  const p = join("..", "missions", m.ruta, m.id, "solucion", `${caso}.sh`);
  return readFileSync(p, "utf8")
    .split("\n")
    .map((l) => l.trim())
    .filter((l) => l && !l.startsWith("#") && !l.startsWith("set "));
}

export async function esperarListo(page: Page) {
  await page.waitForSelector("body[data-listo=true]", { timeout: 60_000 });
}

/** Escribe un comando con el teclado en la terminal y espera a que termine. */
export async function escribir(page: Page, cmd: string) {
  const antes = await page.evaluate(() => (window as any).__forja.consola.comandos as number);
  await page.locator(".xterm-helper-textarea").focus();
  await page.keyboard.type(cmd, { delay: 2 });
  await page.keyboard.press("Enter");
  await page.waitForFunction((n) => (window as any).__forja.consola.comandos > n, antes);
}
