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
  // Se omite solo la cabecera (shebang, comentarios y `set`): el resto se teclea tal cual, porque
  // dentro de un heredoc una línea con # o con sangría es contenido, no un comentario.
  const todas = readFileSync(p, "utf8").replace(/\n$/, "").split("\n");
  let i = 0;
  while (i < todas.length && (todas[i].trim() === "" || todas[i].startsWith("#") || todas[i].startsWith("set "))) i++;
  return todas.slice(i);
}

export async function esperarListo(page: Page) {
  await page.waitForSelector("body[data-listo=true]", { timeout: 60_000 });
}

/** Escribe un comando con el teclado en la terminal y espera a que termine. */
export async function escribir(page: Page, cmd: string) {
  const antes = await page.evaluate(() => (window as any).__forja.consola.comandos as number);
  await page.locator(".xterm-helper-textarea").focus();
  // Playwright no teclea de forma fiable caracteres no ASCII en xterm.js (en un teclado real sí
  // funcionan): esas líneas se envían por la misma vía que el teclado, Consola.ejecutar.
  if (/[^\x00-\x7f]/.test(cmd)) {
    await page.evaluate((l) => (window as any).__forja.consola.ejecutar(l), cmd);
  } else {
    await page.keyboard.type(cmd, { delay: 2 });
    await page.keyboard.press("Enter");
  }
  await page.waitForFunction((n) => (window as any).__forja.consola.comandos > n, antes);
}
