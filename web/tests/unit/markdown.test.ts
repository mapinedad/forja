import { test } from "node:test";
import assert from "node:assert/strict";
import { parse, parseInline, hrefSeguro } from "../../src/markdown";

test("HTML crudo se trata como texto", () => {
  const b = parse('<img src=x onerror="alert(1)"> <script>alert(1)</script>');
  assert.equal(b.length, 1);
  assert.equal(b[0].t, "p");
  const p = b[0] as any;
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
  assert.equal((parseInline("[doc](https://kubernetes.io/)")[0] as any).t, "enlace");
});

test("bloques soportados", () => {
  const b = parse("### Título\n\nUn **párrafo** con `código`.\n\n- a\n- b\n\n1. uno\n2. dos\n\n```\ndocker ps\n```\n");
  assert.deepEqual(b.map((x) => x.t), ["h", "p", "ul", "ol", "pre"]);
  assert.equal((b[4] as any).v, "docker ps");
});

test("entrada enorme y anidación profunda no cuelgan", () => {
  parse("*".repeat(100000));
  parse("[".repeat(5000) + "](https://x.y)");
  parseInline("**".repeat(10000));
});
