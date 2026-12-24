// Renderizador de Markdown mínimo y seguro (modelo de amenazas T5).
// Nunca usa innerHTML: produce un árbol (AST) puro y lo convierte en nodos DOM con textContent.
// Subconjunto: encabezados ###, párrafos, listas, bloques de código, `código`, **negrita**, *cursiva*
// y enlaces [texto](https://...). Cualquier HTML del texto se muestra como texto literal.

export type Inline =
  | { t: "texto"; v: string }
  | { t: "codigo"; v: string }
  | { t: "negrita"; hijos: Inline[] }
  | { t: "cursiva"; hijos: Inline[] }
  | { t: "enlace"; href: string; hijos: Inline[] };

export type Bloque =
  | { t: "h"; nivel: 3 | 4; hijos: Inline[] }
  | { t: "p"; hijos: Inline[] }
  | { t: "ul" | "ol"; items: Inline[][] }
  | { t: "pre"; v: string };

const MAX = 64 * 1024;

/** Solo enlaces https con host; todo lo demás (javascript:, data:, relativos) se descarta. */
export function hrefSeguro(href: string): string | null {
  try {
    const u = new URL(href);
    if (u.protocol !== "https:" || !u.hostname) return null;
    return u.toString();
  } catch {
    return null;
  }
}

export function parseInline(s: string, prof = 0): Inline[] {
  const out: Inline[] = [];
  let buf = "";
  const flush = () => {
    if (buf) out.push({ t: "texto", v: buf });
    buf = "";
  };
  let i = 0;
  while (i < s.length) {
    const c = s[i];
    if (c === "`") {
      const j = s.indexOf("`", i + 1);
      if (j > i) {
        flush();
        out.push({ t: "codigo", v: s.slice(i + 1, j) });
        i = j + 1;
        continue;
      }
    }
    if (prof < 4 && c === "*" && s[i + 1] === "*") {
      const j = s.indexOf("**", i + 2);
      if (j > i + 2) {
        flush();
        out.push({ t: "negrita", hijos: parseInline(s.slice(i + 2, j), prof + 1) });
        i = j + 2;
        continue;
      }
    }
    if (prof < 4 && c === "*" && s[i + 1] !== " ") {
      const j = s.indexOf("*", i + 1);
      if (j > i + 1) {
        flush();
        out.push({ t: "cursiva", hijos: parseInline(s.slice(i + 1, j), prof + 1) });
        i = j + 1;
        continue;
      }
    }
    if (prof < 4 && c === "[") {
      const cierre = s.indexOf("](", i);
      const fin = cierre > 0 ? s.indexOf(")", cierre + 2) : -1;
      if (cierre > i && fin > cierre) {
        const texto = s.slice(i + 1, cierre);
        const href = hrefSeguro(s.slice(cierre + 2, fin));
        flush();
        if (href) out.push({ t: "enlace", href, hijos: parseInline(texto, prof + 1) });
        else out.push({ t: "texto", v: texto });
        i = fin + 1;
        continue;
      }
    }
    buf += c;
    i++;
  }
  flush();
  return out;
}

export function parse(md: string): Bloque[] {
  const lineas = md.slice(0, MAX).replace(/\r\n/g, "\n").split("\n");
  const out: Bloque[] = [];
  let parrafo: string[] = [];
  const cerrarP = () => {
    if (parrafo.length) out.push({ t: "p", hijos: parseInline(parrafo.join(" ")) });
    parrafo = [];
  };
  for (let i = 0; i < lineas.length; i++) {
    const l = lineas[i];
    if (l.startsWith("```")) {
      cerrarP();
      const cod: string[] = [];
      i++;
      while (i < lineas.length && !lineas[i].startsWith("```")) cod.push(lineas[i++]);
      out.push({ t: "pre", v: cod.join("\n") });
      continue;
    }
    const h = /^(#{3,4})\s+(.*)$/.exec(l);
    if (h) {
      cerrarP();
      out.push({ t: "h", nivel: h[1].length as 3 | 4, hijos: parseInline(h[2]) });
      continue;
    }
    const ul = /^\s*[-*]\s+(.*)$/.exec(l);
    const ol = /^\s*\d+\.\s+(.*)$/.exec(l);
    if (ul || ol) {
      cerrarP();
      const tipo = ul ? "ul" : "ol";
      const items: Inline[][] = [];
      while (i < lineas.length) {
        const m = (tipo === "ul" ? /^\s*[-*]\s+(.*)$/ : /^\s*\d+\.\s+(.*)$/).exec(lineas[i]);
        if (!m) break;
        items.push(parseInline(m[1]));
        i++;
      }
      i--;
      out.push({ t: tipo, items });
      continue;
    }
    if (l.trim() === "") {
      cerrarP();
      continue;
    }
    parrafo.push(l.trim());
  }
  cerrarP();
  return out;
}

function inlineDOM(doc: Document, xs: Inline[], padre: Node) {
  for (const x of xs) {
    switch (x.t) {
      case "texto":
        padre.appendChild(doc.createTextNode(x.v));
        break;
      case "codigo": {
        const e = doc.createElement("code");
        e.textContent = x.v;
        padre.appendChild(e);
        break;
      }
      case "negrita":
      case "cursiva": {
        const e = doc.createElement(x.t === "negrita" ? "strong" : "em");
        inlineDOM(doc, x.hijos, e);
        padre.appendChild(e);
        break;
      }
      case "enlace": {
        const e = doc.createElement("a");
        e.href = x.href;
        e.rel = "noopener noreferrer";
        e.target = "_blank";
        inlineDOM(doc, x.hijos, e);
        padre.appendChild(e);
        break;
      }
    }
  }
}

/** Renderiza Markdown en un fragmento DOM, sin HTML crudo. */
export function render(doc: Document, md: string): DocumentFragment {
  const frag = doc.createDocumentFragment();
  for (const b of parse(md)) {
    switch (b.t) {
      case "h": {
        const e = doc.createElement(b.nivel === 3 ? "h3" : "h4");
        inlineDOM(doc, b.hijos, e);
        frag.appendChild(e);
        break;
      }
      case "p": {
        const e = doc.createElement("p");
        inlineDOM(doc, b.hijos, e);
        frag.appendChild(e);
        break;
      }
      case "ul":
      case "ol": {
        const e = doc.createElement(b.t);
        for (const it of b.items) {
          const li = doc.createElement("li");
          inlineDOM(doc, it, li);
          e.appendChild(li);
        }
        frag.appendChild(e);
        break;
      }
      case "pre": {
        const pre = doc.createElement("pre");
        const code = doc.createElement("code");
        code.textContent = b.v;
        pre.appendChild(code);
        frag.appendChild(pre);
        break;
      }
    }
  }
  return frag;
}
