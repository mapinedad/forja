// forja-matriz valida curriculum/matriz.yaml contra curriculum/examenes.yaml y genera
// docs/MATRIZ-COBERTURA.md. Con --check no escribe y falla si el .md está desactualizado.
// Además cruza la matriz con las misiones reales: un concepto solo figura como "construido"
// si su misión existe en missions/ (y la CI prueba correcta/incorrecta en cada modo).
package main

import (
	"bytes"
	"flag"
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"

	"go.yaml.in/yaml/v3"

	"github.com/mapinedad/forja/internal/mission"
	"github.com/mapinedad/forja/missions"
)

type concepto struct {
	ID       string   `yaml:"id"`
	Ruta     string   `yaml:"ruta"`
	Nivel    int      `yaml:"nivel"`
	Concepto string   `yaml:"concepto"`
	Pre      []string `yaml:"pre"`
	Lab      *string  `yaml:"lab"`
	Modos    []string `yaml:"modos"`
	Fuente   string   `yaml:"fuente"`
	Examenes []string `yaml:"examenes"`
	Fase     int      `yaml:"fase"`
	Nota     string   `yaml:"nota"`
}

type matriz struct {
	Meta struct {
		Fecha      string `yaml:"fecha"`
		VersionK8s string `yaml:"version_k8s"`
	} `yaml:"meta"`
	Rutas     yaml.Node  `yaml:"rutas"`
	Conceptos []concepto `yaml:"conceptos"`
}

type examen struct {
	Version      string    `yaml:"version"`
	Dominios     yaml.Node `yaml:"dominios"`
	Competencias yaml.Node `yaml:"competencias"`
}

type examenes struct {
	Examenes yaml.Node `yaml:"examenes"`
}

type par struct{ k, v string }

// pares conserva el orden del YAML (mapas ordenados).
func pares(n *yaml.Node) []par {
	var out []par
	for i := 0; i+1 < len(n.Content); i += 2 {
		out = append(out, par{n.Content[i].Value, n.Content[i+1].Value})
	}
	return out
}

func leer(path string, v any) {
	b, err := os.ReadFile(path)
	if err != nil {
		fail(err.Error())
	}
	dec := yaml.NewDecoder(bytes.NewReader(b))
	dec.KnownFields(true)
	if err := dec.Decode(v); err != nil {
		fail(path + ": " + err.Error())
	}
}

func fail(s string) {
	fmt.Fprintln(os.Stderr, "ERROR:", s)
	os.Exit(1)
}

type comp struct{ examen, id, texto string }

func main() {
	check := flag.Bool("check", false, "no escribe; falla si el .md está desactualizado")
	flag.Parse()
	var m matriz
	leer("curriculum/matriz.yaml", &m)
	var ex examenes
	leer("curriculum/examenes.yaml", &ex)

	rutas := pares(&m.Rutas)
	rutaOK := map[string]bool{}
	for _, r := range rutas {
		rutaOK[r.k] = true
	}
	var comps []comp
	compOK := map[string]bool{}
	var exs []exResumen
	for i := 0; i+1 < len(ex.Examenes.Content); i += 2 {
		nombre := ex.Examenes.Content[i].Value
		var e examen
		if err := ex.Examenes.Content[i+1].Decode(&e); err != nil {
			fail(err.Error())
		}
		ps := pares(&e.Competencias)
		exs = append(exs, exResumen{nombre, e.Version, len(ps)})
		for _, p := range ps {
			comps = append(comps, comp{nombre, p.k, p.v})
			compOK[p.k] = true
		}
	}
	cat, err := mission.LoadFS(missions.FS)
	if err != nil {
		fail(err.Error())
	}

	var errs, avisos []string
	ids := map[string]*concepto{}
	for i := range m.Conceptos {
		c := &m.Conceptos[i]
		if _, dup := ids[c.ID]; dup {
			errs = append(errs, c.ID+": id duplicado")
		}
		ids[c.ID] = c
		if !rutaOK[c.Ruta] {
			errs = append(errs, c.ID+": ruta desconocida")
		}
		if c.Nivel < 0 || c.Nivel > 4 {
			errs = append(errs, c.ID+": nivel fuera de 0..4")
		}
		for _, x := range c.Modos {
			if x != "E" && x != "C" && x != "L" {
				errs = append(errs, c.ID+": modo inválido "+x)
			}
		}
		if c.Lab == nil && len(c.Modos) > 0 {
			errs = append(errs, c.ID+": sin laboratorio pero declara modos")
		}
		if c.Lab != nil && len(c.Modos) == 0 {
			errs = append(errs, c.ID+": laboratorio sin modos")
		}
		if c.Lab == nil && c.Nota == "" {
			errs = append(errs, c.ID+": sin laboratorio y sin nota que explique por qué")
		}
		if !strings.HasPrefix(c.Fuente, "https://") {
			errs = append(errs, c.ID+": la fuente debe ser https")
		}
		for _, x := range c.Examenes {
			if !compOK[x] {
				errs = append(errs, c.ID+": competencia desconocida "+x)
			}
		}
		if contiene(c.Modos, "E") && c.Nivel >= 3 {
			avisos = append(avisos, fmt.Sprintf("%s: emulado en nivel %d (permitido como selección, decisión D3)", c.ID, c.Nivel))
		}
	}
	for _, c := range m.Conceptos {
		for _, p := range c.Pre {
			if ids[p] == nil {
				errs = append(errs, c.ID+": prerrequisito inexistente "+p)
			} else if ids[p].Nivel > c.Nivel {
				avisos = append(avisos, fmt.Sprintf("%s (N%d) depende de %s (N%d) de nivel superior", c.ID, c.Nivel, p, ids[p].Nivel))
			}
		}
	}
	if ciclos(m.Conceptos) {
		errs = append(errs, "el grafo de prerrequisitos tiene ciclos")
	}
	// Cruce con las misiones reales.
	for _, mi := range cat.Todas() {
		for _, cid := range mi.Conceptos {
			c := ids[cid]
			if c == nil {
				errs = append(errs, fmt.Sprintf("misión %s: concepto %s no está en la matriz", mi.ID, cid))
				continue
			}
			if c.Lab == nil || *c.Lab != mi.ID {
				errs = append(errs, fmt.Sprintf("misión %s: el concepto %s apunta a otro laboratorio", mi.ID, cid))
			}
		}
	}
	if len(errs) > 0 {
		for _, e := range errs {
			fmt.Fprintln(os.Stderr, "ERROR:", e)
		}
		os.Exit(1)
	}

	construido := func(c *concepto) bool {
		if c.Lab == nil {
			return false
		}
		_, ok := cat.Get(*c.Lab)
		return ok
	}
	md, sinMapear := render(m, rutas, exs, comps, avisos, construido)
	const salida = "docs/MATRIZ-COBERTURA.md"
	if *check {
		actual, _ := os.ReadFile(salida)
		if string(actual) != md {
			fail(salida + " está desactualizado; ejecuta `make matriz`")
		}
	} else if err := os.WriteFile(salida, []byte(md), 0o644); err != nil {
		fail(err.Error())
	}
	nLab, nCons := 0, 0
	for i := range m.Conceptos {
		if m.Conceptos[i].Lab != nil {
			nLab++
		}
		if construido(&m.Conceptos[i]) {
			nCons++
		}
	}
	fmt.Printf("conceptos=%d con_lab=%d construidos=%d sin_lab=%d competencias=%d sin_mapear=%d avisos=%d\n",
		len(m.Conceptos), nLab, nCons, len(m.Conceptos)-nLab, len(comps), sinMapear, len(avisos))
	if sinMapear > 0 {
		os.Exit(1)
	}
}

type exResumen struct {
	nombre, version string
	n               int
}

func contiene(xs []string, s string) bool {
	for _, x := range xs {
		if x == s {
			return true
		}
	}
	return false
}

func ciclos(cs []concepto) bool {
	grado := map[string]int{}
	hijos := map[string][]string{}
	for _, c := range cs {
		grado[c.ID] += 0
		for _, p := range c.Pre {
			grado[c.ID]++
			hijos[p] = append(hijos[p], c.ID)
		}
	}
	var cola []string
	for id, g := range grado {
		if g == 0 {
			cola = append(cola, id)
		}
	}
	vistos := 0
	for len(cola) > 0 {
		n := cola[len(cola)-1]
		cola = cola[:len(cola)-1]
		vistos++
		for _, h := range hijos[n] {
			grado[h]--
			if grado[h] == 0 {
				cola = append(cola, h)
			}
		}
	}
	return vistos != len(grado)
}

func render(m matriz, rutas []par, exs []exResumen, comps []comp, avisos []string, construido func(*concepto) bool) (string, int) {
	var b strings.Builder
	w := func(f string, a ...any) { fmt.Fprintf(&b, f, a...); b.WriteByte('\n') }
	cs := m.Conceptos
	labs := map[string]bool{}
	var sinLab []*concepto
	porModo := map[string]int{}
	nCons := 0
	for i := range cs {
		c := &cs[i]
		if c.Lab != nil {
			labs[*c.Lab] = true
		} else {
			sinLab = append(sinLab, c)
		}
		for _, x := range c.Modos {
			porModo[x]++
		}
		if construido(c) {
			nCons++
		}
	}
	w("# Matriz de cobertura\n")
	w("> **Archivo generado** por `make matriz` (cmd/forja-matriz) a partir de `curriculum/matriz.yaml`, `curriculum/examenes.yaml` y `missions/`. No lo edites a mano.\n")
	w("> Fecha de los temarios: %s. Exámenes CKA, CKAD y CKS sobre Kubernetes v%s; Terraform Associate 004 (Terraform 1.12).\n", m.Meta.Fecha, m.Meta.VersionK8s)
	w("> **Regla:** un concepto está **construido** solo si su misión existe en `missions/` y la CI prueba que la solución correcta pasa y la incorrecta falla en cada modo declarado. Todo lo demás está **pendiente**.\n")
	w("> Las fuentes son la documentación oficial. Los enlaces se comprueban con el job semanal de enlaces de la CI (`enlaces.yml`).\n")
	w("\n## Resumen\n")
	w("| Métrica | Valor |\n|---|---|")
	w("| Conceptos | %d |", len(cs))
	w("| Misiones planificadas (IDs únicos) | %d |", len(labs))
	w("| Conceptos con laboratorio planificado | %d |", len(cs)-len(sinLab))
	w("| Conceptos **sin laboratorio viable** hoy | %d |", len(sinLab))
	w("| Conceptos con modo Emulado / Codespaces / Local | %d / %d / %d |", porModo["E"], porModo["C"], porModo["L"])
	w("| Conceptos **construidos** (misión en `missions/` probada en CI) | **%d** |", nCons)
	w("")
	porComp := map[string][]*concepto{}
	for i := range cs {
		for _, x := range cs[i].Examenes {
			porComp[x] = append(porComp[x], &cs[i])
		}
	}
	type fila struct{ examen, id, texto, conceptos, estado, clase string }
	var filas []fila
	sinMapear := 0
	for _, c := range comps {
		lista := porComp[c.id]
		var nombres []string
		fases := map[int]bool{}
		hayLab, hayCons := false, false
		for _, x := range lista {
			nombres = append(nombres, x.ID)
			if x.Lab != nil {
				hayLab = true
				fases[x.Fase] = true
			}
			if construido(x) {
				hayCons = true
			}
		}
		var estado, clase string
		switch {
		case len(lista) == 0:
			estado, clase = "SIN MAPEAR", "sin_mapear"
			sinMapear++
		case hayCons:
			estado, clase = "Construido (al menos un concepto)", "construido"
		case hayLab:
			var fs []int
			for f := range fases {
				fs = append(fs, f)
			}
			sort.Ints(fs)
			var ss []string
			for _, f := range fs {
				ss = append(ss, strconv.Itoa(f))
			}
			estado, clase = "Pendiente: laboratorio planificado (F"+strings.Join(ss, ",")+")", "planificado"
		default:
			estado, clase = "Pendiente: sin laboratorio viable", "sin_lab"
		}
		cc := strings.Join(nombres, ", ")
		if cc == "" {
			cc = "—"
		}
		filas = append(filas, fila{c.examen, c.id, c.texto, cc, estado, clase})
	}
	w("\n## Cobertura de los temarios oficiales\n")
	w("| Examen | Competencias | Construidas | Con laboratorio planificado | Sin laboratorio viable | Sin mapear |\n|---|---|---|---|---|---|")
	for _, e := range exs {
		cnt := map[string]int{}
		for _, f := range filas {
			if f.examen == e.nombre {
				cnt[f.clase]++
			}
		}
		w("| %s (%s) | %d | %d | %d | %d | %d |", e.nombre, e.version, e.n, cnt["construido"], cnt["planificado"], cnt["sin_lab"], cnt["sin_mapear"])
	}
	w("")
	for _, e := range exs {
		w("\n### %s\n", e.nombre)
		w("| Competencia | Descripción (parafraseada) | Conceptos | Estado |\n|---|---|---|---|")
		for _, f := range filas {
			if f.examen == e.nombre {
				w("| %s | %s | %s | %s |", f.id, f.texto, f.conceptos, f.estado)
			}
		}
	}
	w("\n## Conceptos por ruta\n")
	w("Columnas: **N** = nivel (0 Fundamentos … 4 Master). **Modos**: E = emulado web, C = Codespaces, L = local.\n")
	for _, r := range rutas {
		w("\n### %s\n", r.v)
		w("| ID | Concepto | N | Prerrequisitos | Laboratorio | Modos | Fuente oficial | Exámenes | Estado |\n|---|---|---|---|---|---|---|---|---|")
		var sel []*concepto
		for i := range cs {
			if cs[i].Ruta == r.k {
				sel = append(sel, &cs[i])
			}
		}
		sort.SliceStable(sel, func(i, j int) bool {
			if sel[i].Nivel != sel[j].Nivel {
				return sel[i].Nivel < sel[j].Nivel
			}
			return sel[i].ID < sel[j].ID
		})
		for _, c := range sel {
			lab, estado := "—", "**Pendiente**: sin laboratorio viable"
			if c.Lab != nil {
				lab = "`" + *c.Lab + "`"
				estado = fmt.Sprintf("Pendiente: planificado F%d", c.Fase)
				if construido(c) {
					estado = "**Construido** (F1)"
				}
			}
			nota := ""
			if c.Nota != "" {
				nota = " — " + c.Nota
			}
			w("| %s | %s%s | %d | %s | %s | %s | [doc](%s) | %s | %s |", c.ID, c.Concepto, nota, c.Nivel, guion(c.Pre), lab, guionSep(c.Modos, " "), c.Fuente, guion(c.Examenes), estado)
		}
	}
	w("\n## Conceptos sin laboratorio viable (decisiones abiertas)\n")
	for _, c := range sinLab {
		w("- **%s** %s: %s", c.ID, c.Concepto, c.Nota)
	}
	if len(avisos) > 0 {
		w("\n## Avisos del validador\n")
		for _, a := range avisos {
			w("- %s", a)
		}
	}
	return b.String(), sinMapear
}

func guion(xs []string) string { return guionSep(xs, ", ") }

func guionSep(xs []string, sep string) string {
	if len(xs) == 0 {
		return "—"
	}
	return strings.Join(xs, sep)
}
