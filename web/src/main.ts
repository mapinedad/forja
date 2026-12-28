import { render } from "./markdown";
import { Motor, MotorEmulado, MotorReal } from "./motor";
import { Consola } from "./terminal";
import * as almacen from "./storage";
import { t } from "./es";

interface Resumen {
  id: string;
  ruta: string;
  nivel: number;
  titulo: string;
  resumen: string;
  xp: number;
  duracion_min: number;
  modos: string[];
  completada?: boolean;
  pistas_usadas?: number;
}

interface Detalle extends Resumen {
  secciones: Record<string, string>;
  requisitos: { cpu: number; ram_mb: number; disco_mb: number; herramientas: string[] };
  pistas_total: number;
  pistas_vistas?: string[];
  modulo?: string;
}

interface Catalogo {
  misiones: Detalle[];
}

const $ = <T extends HTMLElement>(sel: string) => document.querySelector(sel) as T;

const estado = {
  catalogo: [] as Detalle[],
  progreso: new Map<string, { completada: boolean; pistas: number }>(),
  activa: "" as string,
  motor: null as Motor | null,
  consola: null as Consola | null,
  xp: 0,
};

function anunciar(msg: string) {
  const r = $("#anuncio");
  r.textContent = "";
  window.setTimeout(() => (r.textContent = msg), 30);
}

function el<K extends keyof HTMLElementTagNameMap>(tag: K, props: Partial<HTMLElementTagNameMap[K]> = {}, ...hijos: (Node | string)[]) {
  const e = document.createElement(tag);
  Object.assign(e, props);
  for (const h of hijos) e.append(h);
  return e;
}

function modoDesdeHash(): { modo: "emulado" | "real"; token?: string } {
  const p = new URLSearchParams(location.hash.slice(1));
  const token = p.get("t") ?? sessionStorage.getItem("forja-token") ?? undefined;
  if ((p.get("modo") === "real" || sessionStorage.getItem("forja-token")) && token && /^[a-f0-9]{64}$/.test(token)) {
    sessionStorage.setItem("forja-token", token);
    history.replaceState(null, "", location.pathname + location.search); // el token no queda en la URL
    return { modo: "real", token };
  }
  return { modo: "emulado" };
}

async function cargarCatalogoEstatico(): Promise<Detalle[]> {
  const r = await fetch("misiones.json");
  const c = (await r.json()) as Catalogo;
  return c.misiones;
}

function pintarLista() {
  const ul = $("#lista");
  ul.replaceChildren();
  for (const m of estado.catalogo) {
    const p = estado.progreso.get(m.id);
    const b = el("button", { className: "mision" + (m.id === estado.activa ? " activa" : ""), type: "button" });
    b.setAttribute("aria-current", m.id === estado.activa ? "true" : "false");
    b.append(
      el("span", { className: "estado", textContent: p?.completada ? "✓" : "○" }),
      el("span", { className: "titulo", textContent: m.titulo }),
      el("span", { className: "meta", textContent: `${t("nivel")} ${m.nivel} · ${m.xp} XP · ${m.ruta}` }),
    );
    if (p?.completada) b.setAttribute("aria-label", `${m.titulo} (${t("completada")})`);
    b.addEventListener("click", () => void seleccionar(m.id));
    ul.append(el("li", {}, b));
  }
  $("#xp").textContent = `${estado.xp} XP`;
}

function seccion(titulo: string, md: string, abierta = true) {
  const d = el("section", { className: "seccion" });
  d.append(el("h2", { textContent: titulo }));
  const cuerpo = el("div", { className: "md" });
  cuerpo.append(render(document, md));
  d.append(cuerpo);
  if (!abierta) d.hidden = true;
  return d;
}

function pintarMision(m: Detalle) {
  const p = estado.progreso.get(m.id);
  const cont = $("#mision");
  cont.replaceChildren();
  cont.append(
    el("h1", { id: "titulo-mision", textContent: m.titulo }),
    el("p", { className: "resumen", textContent: m.resumen }),
    el("p", {
      className: "meta",
      textContent: `${t("nivel")} ${m.nivel} · ${m.xp} XP · ~${m.duracion_min} min · ${t("modos")}: ${m.modos.join(", ")}`,
    }),
  );
  if (estado.motor?.modo === "real") {
    cont.append(
      el("p", {
        className: "meta",
        textContent: `${t("requisitos")}: ${m.requisitos.cpu} CPU, ${m.requisitos.ram_mb} MB RAM, ${m.requisitos.disco_mb} MB ${t("disco")} · ${m.requisitos.herramientas.join(", ")}`,
      }),
    );
  }
  for (const s of ["Caso real", "Concepto", "Reto"]) cont.append(seccion(s, m.secciones[s] ?? ""));

  // Pistas graduadas
  const pistas = el("section", { className: "seccion", id: "pistas" });
  pistas.append(el("h2", { textContent: t("pistas") }));
  const vistas = m.pistas_vistas ?? [];
  const ol = el("ol", { className: "md" });
  for (const v of vistas) {
    const li = el("li");
    li.append(render(document, v));
    ol.append(li);
  }
  pistas.append(ol);
  const usadas = p?.pistas ?? vistas.length;
  const bp = el("button", { type: "button", className: "secundario", id: "btn-pista", textContent: `${t("pedirPista")} (${usadas}/${m.pistas_total})` });
  bp.disabled = usadas >= m.pistas_total;
  bp.addEventListener("click", () => void pedirPista(m.id));
  pistas.append(bp);
  cont.append(pistas);

  // Solución y errores comunes: tras completar o agotar las pistas
  const desbloqueada = !!p?.completada || usadas >= m.pistas_total;
  const sol = el("details", { className: "seccion", id: "solucion" });
  sol.append(el("summary", { textContent: desbloqueada ? t("verSolucion") : t("solucionBloqueada") }));
  if (desbloqueada) {
    sol.append(seccion("Solución explicada", m.secciones["Solución explicada"] ?? ""), seccion("Errores comunes", m.secciones["Errores comunes"] ?? ""));
  } else {
    sol.addEventListener("toggle", () => (sol.open = false));
  }
  cont.append(sol);
}

/** Lee el progreso exportado (formato forja-progreso). Sirve sin motor: la lista se pinta desde
 * IndexedDB antes de descargar ningún WASM. El motor vuelve a validarlo al importarlo. */
function aplicarProgreso(json: string) {
  try {
    const p = JSON.parse(json) as { xp?: number; misiones?: Record<string, { completada?: boolean; pistas_usadas?: number }> };
    estado.progreso.clear();
    for (const [id, e] of Object.entries(p.misiones ?? {})) {
      estado.progreso.set(id, { completada: !!e.completada, pistas: e.pistas_usadas ?? 0 });
    }
    estado.xp = typeof p.xp === "number" ? p.xp : 0;
  } catch {
    /* progreso ilegible: se ignora */
  }
}

async function refrescarProgreso() {
  if (!estado.motor) return;
  const exp = await estado.motor.llamar<string>("exportar");
  aplicarProgreso(exp);
  if (estado.motor.modo === "emulado") {
    const ok = await almacen.guardar(exp);
    $("#aviso-almacen").hidden = ok;
  }
  pintarLista();
}

let cambioDeModulo: Promise<unknown> = Promise.resolve();

/** Deja cargado el motor del módulo de la misión (D22). Si cambia de módulo, guarda el progreso,
 * termina el worker anterior y arranca el nuevo con el progreso guardado. Las peticiones se
 * encadenan para que dos clics seguidos no arranquen dos motores. */
function motorPara(id: string): Promise<MotorEmulado> {
  const sig = cambioDeModulo.then(() => motorParaAhora(id));
  cambioDeModulo = sig.catch(() => undefined);
  return sig;
}

async function motorParaAhora(id: string): Promise<MotorEmulado> {
  const modulo = estado.catalogo.find((m) => m.id === id)?.modulo ?? estado.catalogo[0]?.modulo ?? "prereq";
  const actual = estado.motor instanceof MotorEmulado ? estado.motor : null;
  if (actual && actual.modulo === modulo) return actual;
  const consola = estado.consola!;
  if (actual) {
    try {
      await almacen.guardar(await actual.llamar<string>("exportar"));
    } catch {
      /* el motor anterior no respondió: se conserva lo último guardado */
    }
    actual.cerrar();
  }
  estado.motor = null;
  $("#acciones").hidden = true;
  consola.escribir(`\x1b[2m${t("cargandoMotor")} (${modulo})\x1b[0m\r\n`);
  const m = new MotorEmulado(modulo);
  m.onReinicio = () => {
    consola.escribir(`\r\n\x1b[33m${t("motorReiniciado")}\x1b[0m\r\n`);
    void m.esperar().then(async () => {
      const guardado = await almacen.leer();
      if (guardado) await m.llamar("importar", { json: guardado }).catch(() => undefined);
      if (estado.activa) await m.llamar("iniciar", { id: estado.activa });
    });
  };
  await m.esperar();
  const guardado = await almacen.leer();
  if (guardado) {
    try {
      await m.llamar("importar", { json: guardado });
    } catch {
      /* progreso de otra versión: se ignora */
    }
  }
  estado.motor = m;
  $("#acciones").hidden = false;
  return m;
}

async function seleccionar(id: string) {
  estado.activa = id;
  location.hash = estado.motor?.modo === "real" ? "" : "mision=" + id;
  const base = estado.catalogo.find((m) => m.id === id);
  if (!base) return;
  pintarLista();
  pintarMision(base);
  if (estado.consola) {
    try {
      await motorPara(id);
    } catch (e) {
      estado.consola.escribir(`\x1b[31m${String(e)}\x1b[0m\r\n`);
      return;
    }
    if (estado.activa !== id) return; // el jugador ya eligió otra misión
  }
  if (estado.motor) {
    const det = await estado.motor.llamar<Detalle>("mision", { id });
    pintarMision(det);
    if (estado.motor.modo === "emulado") {
      await estado.motor.llamar("iniciar", { id });
      estado.consola?.escribir(`\r\n\x1b[2m${t("misionLista")}: ${id}\x1b[0m\r\n`);
      estado.consola?.prompt();
    }
  }
  $("#acciones").hidden = !estado.motor;
  $("#resultado").replaceChildren();
  $<HTMLHeadingElement>("#titulo-mision").focus();
}

async function validar() {
  if (!estado.motor || !estado.activa) return;
  const btn = $<HTMLButtonElement>("#btn-validar");
  btn.disabled = true;
  try {
    const r = await estado.motor.llamar<{ informe: { ok: boolean }; texto: string; xp_nueva: number }>("validar", { id: estado.activa });
    const res = $("#resultado");
    res.replaceChildren();
    res.className = r.informe.ok ? "ok" : "ko";
    for (const l of r.texto.trim().split("\n")) res.append(el("p", { textContent: l }));
    if (r.xp_nueva > 0) res.append(el("p", { className: "xp", textContent: `+${r.xp_nueva} XP` }));
    anunciar(r.informe.ok ? t("superada") : t("todaviaNo"));
    await refrescarProgreso();
    const det = await estado.motor.llamar<Detalle>("mision", { id: estado.activa });
    pintarMision(det);
  } catch (e) {
    mostrarError(e);
  } finally {
    btn.disabled = false;
  }
}

async function pedirPista(id: string) {
  if (!estado.motor) return;
  try {
    const r = await estado.motor.llamar<{ numero: number; texto: string }>("pista", { id });
    await refrescarProgreso();
    const det = await estado.motor.llamar<Detalle>("mision", { id });
    pintarMision(det);
    anunciar(`${t("pista")} ${r.numero}: ${r.texto}`);
    $<HTMLButtonElement>("#btn-pista")?.focus();
  } catch (e) {
    mostrarError(e);
  }
}

async function reiniciarEscenario() {
  if (!estado.motor || !estado.activa) return;
  try {
    await estado.motor.llamar("reiniciar", { id: estado.activa });
    $("#resultado").replaceChildren();
    anunciar(t("reiniciado"));
    estado.consola?.escribir(`\r\n\x1b[2m${t("reiniciado")}\x1b[0m\r\n`);
    estado.consola?.prompt();
  } catch (e) {
    mostrarError(e);
  }
}

async function iniciarReal() {
  if (!estado.motor || !estado.activa) return;
  const res = $("#resultado");
  res.className = "";
  res.replaceChildren(el("p", { textContent: t("preparando") }));
  try {
    const r = await estado.motor.llamar<{ mensajes: string[]; env: string }>("iniciar", { id: estado.activa });
    res.replaceChildren(...(r.mensajes ?? []).map((m) => el("p", { textContent: m })), el("p", { textContent: `${t("enTuTerminal")}: ${r.env}` }));
  } catch (e) {
    mostrarError(e);
  }
}

function mostrarError(e: unknown) {
  const res = $("#resultado");
  res.className = "ko";
  res.replaceChildren(el("p", { textContent: String(e instanceof Error ? e.message : e) }));
  anunciar(String(e instanceof Error ? e.message : e));
}

async function exportar() {
  if (!estado.motor) return;
  const json = await estado.motor.llamar<string>("exportar");
  const a = el("a", { href: URL.createObjectURL(new Blob([json], { type: "application/json" })), download: "forja-progreso.json" });
  a.click();
  URL.revokeObjectURL(a.href);
}

async function importar(f: File) {
  if (!estado.motor) return;
  if (f.size > 1024 * 1024) return mostrarError(new Error(t("archivoGrande")));
  try {
    await estado.motor.llamar("importar", { json: await f.text() });
    await refrescarProgreso();
    anunciar(t("importado"));
  } catch (e) {
    mostrarError(e);
  }
}

function abrirEditor(ruta: string) {
  const dlg = $<HTMLDialogElement>("#editor");
  const ta = $<HTMLTextAreaElement>("#editor-texto");
  $("#editor-ruta").textContent = ruta;
  void estado.motor?.llamar<string>("leer", { ruta }).then((c) => {
    ta.value = c ?? "";
    dlg.showModal();
    ta.focus();
  });
  $<HTMLButtonElement>("#editor-guardar").onclick = async () => {
    try {
      await estado.motor?.llamar("escribir", { ruta, contenido: ta.value });
      dlg.close();
      estado.consola?.escribir(`\x1b[2m${t("guardado")} ${ruta}\x1b[0m\r\n`);
      estado.consola?.prompt();
      estado.consola?.enfocar();
    } catch (e) {
      $("#editor-error").textContent = String(e instanceof Error ? e.message : e);
    }
  };
}

async function arrancar() {
  const { modo, token } = modoDesdeHash();
  $("#modo").textContent = modo === "real" ? t("modoReal") : t("modoEmulado");
  try {
    estado.catalogo = await cargarCatalogoEstatico();
  } catch {
    estado.catalogo = [];
  }
  pintarLista();
  const inicial = new URLSearchParams(location.hash.slice(1)).get("mision") ?? estado.catalogo[0]?.id;
  if (inicial) {
    estado.activa = inicial;
    const base = estado.catalogo.find((m) => m.id === inicial);
    if (base) pintarMision(base);
    pintarLista();
  }
  $("#btn-validar").addEventListener("click", () => void validar());
  $("#btn-reiniciar").addEventListener("click", () => void reiniciarEscenario());
  $("#btn-exportar").addEventListener("click", () => void exportar());
  $<HTMLInputElement>("#btn-importar").addEventListener("change", (ev) => {
    const f = (ev.target as HTMLInputElement).files?.[0];
    if (f) void importar(f);
  });

  if (modo === "real" && token) {
    estado.motor = new MotorReal(token);
    $("#terminal-panel").hidden = true;
    $("#panel-real").hidden = false;
    $("#btn-iniciar").hidden = false;
    $("#btn-iniciar").addEventListener("click", () => void iniciarReal());
  } else {
    const consola = new Consola($("#terminal"), async (l) => {
      if (!estado.motor) {
        consola.escribir(`\x1b[2m${t("cargandoMotor")}\x1b[0m\r\n`);
        return;
      }
      const r = await estado.motor.llamar<{
        out: string;
        code: number;
        limpiar?: boolean;
        editar?: string;
        cwd?: string;
        usuario?: string;
        continuar?: boolean;
      }>("exec", { linea: l });
      consola.ponerPrompt(r.usuario, r.cwd, !!r.continuar);
      if (r.limpiar) consola.limpiar();
      if (r.out) consola.escribir(r.out);
      if (r.editar) abrirEditor(r.editar);
      if (l.trim().startsWith("forja check") || l.trim().startsWith("forja hint")) void refrescarProgreso();
    });
    consola.onCancelar = () => void estado.motor?.llamar("exec", { linea: "", cancelar: true });
    estado.consola = consola;
    const guardado = await almacen.leer();
    if (guardado) {
      aplicarProgreso(guardado);
      pintarLista();
    }
    try {
      await motorPara(estado.activa || estado.catalogo[0]?.id || "");
    } catch (e) {
      consola.escribir(`\x1b[31m${String(e)}\x1b[0m\r\n`);
      return;
    }
    consola.escribir(`${t("bienvenida")}\r\n`);
  }
  await refrescarProgreso();
  if (estado.activa) await seleccionar(estado.activa);
  $("#acciones").hidden = false;
  (window as any).__forja = { listo: true, motor: estado.motor, consola: estado.consola };
  document.body.dataset.listo = "true";
}

// El Service Worker se registra DESPUÉS de cargar el motor: si no, su precarga compite por el
// ancho de banda con la primera descarga del WASM (presupuesto de carga a 2 Mbps).
void arrancar().then(() => {
  if ("serviceWorker" in navigator && window.isSecureContext && !new URLSearchParams(location.search).has("sin-sw")) {
    // Se registra con el módulo ya descargado para que lo precargue (D22). Si ya hay uno
    // registrado, el navegador comprueba sus actualizaciones al navegar.
    const mod = estado.motor instanceof MotorEmulado ? estado.motor.modulo : "";
    if (!navigator.serviceWorker.controller) navigator.serviceWorker.register(`sw.js?m=${encodeURIComponent(mod)}`).catch(() => undefined);
  }
});
