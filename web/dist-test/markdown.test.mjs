// tests/unit/markdown.test.ts
import { test } from "node:test";
import assert from "node:assert/strict";

// src/markdown.ts
var MAX = 64 * 1024;
function hrefSeguro(href) {
  try {
    const u = new URL(href);
    if (u.protocol !== "https:" || !u.hostname) return null;
    return u.toString();
  } catch {
    return null;
  }
}
function parseInline(s, prof = 0) {
  const out = [];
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
function parse(md) {
  const lineas = md.slice(0, MAX).replace(/\r\n/g, "\n").split("\n");
  const out = [];
  let parrafo = [];
  const cerrarP = () => {
    if (parrafo.length) out.push({ t: "p", hijos: parseInline(parrafo.join(" ")) });
    parrafo = [];
  };
  for (let i = 0; i < lineas.length; i++) {
    const l = lineas[i];
    if (l.startsWith("```")) {
      cerrarP();
      const cod = [];
      i++;
      while (i < lineas.length && !lineas[i].startsWith("```")) cod.push(lineas[i++]);
      out.push({ t: "pre", v: cod.join("\n") });
      continue;
    }
    const h = /^(#{3,4})\s+(.*)$/.exec(l);
    if (h) {
      cerrarP();
      out.push({ t: "h", nivel: h[1].length, hijos: parseInline(h[2]) });
      continue;
    }
    const ul = /^\s*[-*]\s+(.*)$/.exec(l);
    const ol = /^\s*\d+\.\s+(.*)$/.exec(l);
    if (ul || ol) {
      cerrarP();
      const tipo = ul ? "ul" : "ol";
      const items = [];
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

// tests/unit/markdown.test.ts
test("HTML crudo se trata como texto", () => {
  const b = parse('<img src=x onerror="alert(1)"> <script>alert(1)</script>');
  assert.equal(b.length, 1);
  assert.equal(b[0].t, "p");
  const p = b[0];
  assert.equal(p.hijos[0].t, "texto");
  assert.match(p.hijos[0].v, /<script>/);
});
test("solo enlaces https", () => {
  assert.equal(hrefSeguro("javascript:alert(1)"), null);
  assert.equal(hrefSeguro("data:text/html,hola"), null);
  assert.equal(hrefSeguro("http://ejemplo.com"), null);
  assert.equal(hrefSeguro("/relativo"), null);
  assert.equal(hrefSeguro("https://kubernetes.io/docs/"), "https://kubernetes.io/docs/");
  for (const s of ["[clic](javascript:alert(1))", "[a](data:text/html,x)", "[b](//evil.example)"]) {
    const x = parseInline(s);
    assert.ok(x.every((n) => n.t !== "enlace"), s);
  }
  assert.equal(parseInline("[doc](https://kubernetes.io/)")[0].t, "enlace");
});
test("bloques soportados", () => {
  const b = parse("### T\xEDtulo\n\nUn **p\xE1rrafo** con `c\xF3digo`.\n\n- a\n- b\n\n1. uno\n2. dos\n\n```\ndocker ps\n```\n");
  assert.deepEqual(b.map((x) => x.t), ["h", "p", "ul", "ol", "pre"]);
  assert.equal(b[4].v, "docker ps");
});
test("entrada enorme y anidaci\xF3n profunda no cuelgan", () => {
  parse("*".repeat(1e5));
  parse("[".repeat(5e3) + "](https://x.y)");
  parseInline("**".repeat(1e4));
});
