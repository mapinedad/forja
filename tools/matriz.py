#!/usr/bin/env python3
"""Valida curriculum/matriz.yaml contra curriculum/examenes.yaml y genera docs/MATRIZ-COBERTURA.md.

Uso:  python3 tools/matriz.py [--check]
  --check  no escribe; falla (exit 1) si el .md generado difiere del existente o si hay errores.

Se portará a Go (cmd/forja-matriz) en la fase 1 para tener una sola toolchain.
"""
import collections
import pathlib
import sys

import yaml  # PyYAML

RAIZ = pathlib.Path(__file__).resolve().parent.parent
MATRIZ = RAIZ / "curriculum" / "matriz.yaml"
EXAMENES = RAIZ / "curriculum" / "examenes.yaml"
SALIDA = RAIZ / "docs" / "MATRIZ-COBERTURA.md"

CAMPOS = {"id", "ruta", "nivel", "concepto", "pre", "lab", "modos", "fuente", "examenes", "fase", "nota"}
OBLIGATORIOS = CAMPOS - {"nota"}
MODOS = {"E", "C", "L"}


def cargar():
    with MATRIZ.open(encoding="utf-8") as f:
        m = yaml.safe_load(f)
    with EXAMENES.open(encoding="utf-8") as f:
        e = yaml.safe_load(f)
    return m, e


def validar(m, e):
    errores, avisos = [], []
    comps = {cid: (ex, txt) for ex, d in e["examenes"].items() for cid, txt in d["competencias"].items()}
    ids = {}
    for c in m["conceptos"]:
        faltan = OBLIGATORIOS - c.keys()
        sobran = c.keys() - CAMPOS
        if faltan:
            errores.append(f"{c.get('id')}: faltan campos {sorted(faltan)}")
        if sobran:
            errores.append(f"{c.get('id')}: campos desconocidos {sorted(sobran)}")
        if c["id"] in ids:
            errores.append(f"{c['id']}: id duplicado")
        ids[c["id"]] = c
        if c["ruta"] not in m["rutas"]:
            errores.append(f"{c['id']}: ruta desconocida {c['ruta']}")
        if not (0 <= c["nivel"] <= 4):
            errores.append(f"{c['id']}: nivel fuera de 0..4")
        if not set(c["modos"]) <= MODOS:
            errores.append(f"{c['id']}: modos inválidos {c['modos']}")
        if c["lab"] is None and c["modos"]:
            errores.append(f"{c['id']}: sin laboratorio pero declara modos")
        if c["lab"] is not None and not c["modos"]:
            errores.append(f"{c['id']}: laboratorio sin modos")
        if c["lab"] is None and not c.get("nota"):
            errores.append(f"{c['id']}: sin laboratorio y sin nota que explique por qué")
        if not str(c["fuente"]).startswith("https://"):
            errores.append(f"{c['id']}: la fuente debe ser https")
        for x in c["examenes"]:
            if x not in comps:
                errores.append(f"{c['id']}: competencia desconocida {x}")
        if "E" in c["modos"] and c["nivel"] >= 3:
            avisos.append(f"{c['id']}: emulado en nivel {c['nivel']} (permitido como selección, decisión D3)")
    for c in m["conceptos"]:
        for p in c["pre"]:
            if p not in ids:
                errores.append(f"{c['id']}: prerrequisito inexistente {p}")
            elif ids[p]["nivel"] > c["nivel"]:
                avisos.append(f"{c['id']} (N{c['nivel']}) depende de {p} (N{ids[p]['nivel']}) de nivel superior")
    # ciclos (Kahn)
    grado = {i: 0 for i in ids}
    hijos = collections.defaultdict(list)
    for c in m["conceptos"]:
        for p in c["pre"]:
            if p in ids:
                grado[c["id"]] += 1
                hijos[p].append(c["id"])
    cola = [i for i, g in grado.items() if g == 0]
    vistos = 0
    while cola:
        n = cola.pop()
        vistos += 1
        for h in hijos[n]:
            grado[h] -= 1
            if grado[h] == 0:
                cola.append(h)
    if vistos != len(ids):
        errores.append("el grafo de prerrequisitos tiene ciclos")
    return errores, avisos, comps


def cobertura(m, comps):
    por_comp = {cid: [] for cid in comps}
    for c in m["conceptos"]:
        for x in c["examenes"]:
            por_comp.setdefault(x, []).append(c)
    filas = []
    for cid, (ex, txt) in comps.items():
        cs = por_comp.get(cid, [])
        con_lab = [c for c in cs if c["lab"]]
        if not cs:
            estado = "SIN MAPEAR"
        elif con_lab:
            estado = "Pendiente: laboratorio planificado (F" + ",".join(sorted({str(c["fase"]) for c in con_lab}, key=int)) + ")"
        else:
            estado = "Pendiente: sin laboratorio viable"
        filas.append((ex, cid, txt, ", ".join(c["id"] for c in cs) or "—", estado))
    return filas


def modos_txt(c):
    return " ".join(c["modos"]) if c["modos"] else "—"


def estado_txt(c):
    if c["lab"] is None:
        return "**Pendiente**: sin laboratorio viable"
    return f"Pendiente: planificado F{c['fase']}"


def render(m, e, filas, avisos):
    cs = m["conceptos"]
    total = len(cs)
    sin_lab = [c for c in cs if c["lab"] is None]
    labs = sorted({c["lab"] for c in cs if c["lab"]})
    por_modo = {k: sum(1 for c in cs if k in c["modos"]) for k in "ECL"}
    out = []
    w = out.append
    w("# Matriz de cobertura\n")
    w("> **Archivo generado** por `tools/matriz.py` a partir de `curriculum/matriz.yaml` y `curriculum/examenes.yaml`. No lo edites a mano.\n")
    w(f"> Fecha de los temarios: {m['meta']['fecha']}. Exámenes CKA, CKAD y CKS sobre Kubernetes v{m['meta']['version_k8s']}; Terraform Associate 004 (Terraform 1.12).\n")
    w("> **Regla:** un concepto solo cuenta como cubierto cuando su misión existe y pasa en la CI (la solución correcta pasa y la incorrecta falla) en cada modo declarado. **Hoy, en la fase 0, todo está pendiente.**\n")
    w("> Las fuentes son la documentación oficial. Los enlaces aún no se han comprobado automáticamente: el comprobador de enlaces se añade a la CI en la fase 1.\n")
    w("\n## Resumen\n")
    w("| Métrica | Valor |\n|---|---|")
    w(f"| Conceptos | {total} |")
    w(f"| Misiones planificadas (IDs únicos) | {len(labs)} |")
    w(f"| Conceptos con laboratorio planificado | {total - len(sin_lab)} |")
    w(f"| Conceptos **sin laboratorio viable** hoy | {len(sin_lab)} |")
    w(f"| Conceptos con modo Emulado / Codespaces / Local | {por_modo['E']} / {por_modo['C']} / {por_modo['L']} |")
    w(f"| Conceptos construidos y probados en CI | **0** |")
    w("")
    # cobertura por examen
    w("\n## Cobertura de los temarios oficiales\n")
    resumen = collections.Counter()
    for ex, _, _, _, est in filas:
        k = "planificado" if est.startswith("Pendiente: laboratorio") else ("sin_lab" if "sin laboratorio" in est else "sin_mapear")
        resumen[(ex, k)] += 1
    w("| Examen | Competencias | Con laboratorio planificado | Sin laboratorio viable | Sin mapear |\n|---|---|---|---|---|")
    for ex in e["examenes"]:
        n = len(e["examenes"][ex]["competencias"])
        w(f"| {ex} ({e['examenes'][ex]['version']}) | {n} | {resumen[(ex,'planificado')]} | {resumen[(ex,'sin_lab')]} | {resumen[(ex,'sin_mapear')]} |")
    w("")
    for ex in e["examenes"]:
        w(f"\n### {ex}\n")
        w("| Competencia | Descripción (parafraseada) | Conceptos | Estado |\n|---|---|---|---|")
        for fx, cid, txt, cc, est in filas:
            if fx == ex:
                w(f"| {cid} | {txt} | {cc} | {est} |")
    # conceptos por ruta
    w("\n## Conceptos por ruta\n")
    w("Columnas: **N** = nivel (0 Fundamentos … 4 Master). **Modos**: E = emulado web, C = Codespaces, L = local.\n")
    for ruta, nombre in m["rutas"].items():
        w(f"\n### {nombre}\n")
        w("| ID | Concepto | N | Prerrequisitos | Laboratorio | Modos | Fuente oficial | Exámenes | Estado |\n|---|---|---|---|---|---|---|---|---|")
        for c in sorted((c for c in cs if c["ruta"] == ruta), key=lambda c: (c["nivel"], c["id"])):
            lab = f"`{c['lab']}`" if c["lab"] else "—"
            nota = f" — {c['nota']}" if c.get("nota") else ""
            w(f"| {c['id']} | {c['concepto']}{nota} | {c['nivel']} | {', '.join(c['pre']) or '—'} | {lab} | {modos_txt(c)} | [doc]({c['fuente']}) | {', '.join(c['examenes']) or '—'} | {estado_txt(c)} |")
    w("\n## Conceptos sin laboratorio viable (decisiones abiertas)\n")
    for c in sin_lab:
        w(f"- **{c['id']}** {c['concepto']}: {c['nota']}")
    if avisos:
        w("\n## Avisos del validador\n")
        for a in avisos:
            w(f"- {a}")
    return "\n".join(out) + "\n"


def main():
    check = "--check" in sys.argv
    m, e = cargar()
    errores, avisos, comps = validar(m, e)
    if errores:
        for x in errores:
            print("ERROR:", x, file=sys.stderr)
        sys.exit(1)
    filas = cobertura(m, comps)
    sin_mapear = [f for f in filas if f[4] == "SIN MAPEAR"]
    md = render(m, e, filas, avisos)
    if check:
        if not SALIDA.exists() or SALIDA.read_text(encoding="utf-8") != md:
            print("ERROR: docs/MATRIZ-COBERTURA.md está desactualizado; ejecuta tools/matriz.py", file=sys.stderr)
            sys.exit(1)
    else:
        SALIDA.write_text(md, encoding="utf-8")
    n_lab = sum(1 for c in m["conceptos"] if c["lab"])
    print(f"conceptos={len(m['conceptos'])} con_lab_planificado={n_lab} sin_lab={len(m['conceptos'])-n_lab} "
          f"competencias={len(filas)} sin_mapear={len(sin_mapear)} avisos={len(avisos)}")
    for f in sin_mapear:
        print("SIN MAPEAR:", f[1], f[2])
    sys.exit(1 if sin_mapear else 0)


if __name__ == "__main__":
    main()
