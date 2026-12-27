package shell

import (
	"strings"
	"testing"
	"time"

	"github.com/mapinedad/forja/internal/emu/vfs"
)

func nuevo(t *testing.T) *Shell {
	t.Helper()
	ahora := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	sis := NuevoSistema(vfs.New(), func() time.Time { return ahora }, func(d time.Duration) { ahora = ahora.Add(d) })
	Archivos(sis.Comandos)
	Texto(sis.Comandos)
	SistemaCmds(sis.Comandos)
	Paquetes(sis.Comandos)
	return Nuevo(sis, "forja")
}

func TestShell(t *testing.T) {
	casos := []struct {
		src, out string
		code     int
	}{
		{"echo hola mundo", "hola mundo\n", 0},
		{"pwd", "/home/forja\n", 0},
		{"X=3; echo \"x=$X\" ${Y:-def}", "x=3 def\n", 0},
		{"mkdir -p a/b && cd a/b && pwd", "/home/forja/a/b\n", 0},
		{"echo uno > f.txt; echo dos >> f.txt; cat f.txt | wc -l", "2\n", 0},
		{"printf 'b\\na\\nb\\n' | sort | uniq -c", "      1 a\n      2 b\n", 0},
		{"printf 'x\\nerror 1\\nERROR 2\\n' > log; grep -i error log | wc -l", "2\n", 0},
		{"for i in 1 2 3; do echo $i; done | tail -n 1", "3\n", 0},
		{"n=0; while [ $n -lt 3 ]; do n=$((n+1)); done; echo $n", "3\n", 0},
		{"if [ -d /tmp ]; then echo si; else echo no; fi", "si\n", 0},
		{"[[ abc == a* ]] && echo coincide", "coincide\n", 0},
		{"false || echo fallback", "fallback\n", 0},
		{"cat noexiste", "cat: noexiste: No such file or directory\n", 1},
		{"orden_rara", "bash: orden_rara: command not found\n", 127},
		{"echo $(echo anidado)", "anidado\n", 0},
		{"f() { echo \"arg=$1\"; return 3; }; f z; echo $?", "arg=z\n3\n", 0},
		{"case hola in h*) echo H;; *) echo otro;; esac", "H\n", 0},
		{"touch s; chmod 640 s; stat -c '%a %U %G' s", "640 forja forja\n", 0},
		{"touch s2; chmod u+x,o-r s2; stat -c '%A' s2", "-rwxr-----\n", 0},
		{"cat /etc/shadow 2>/dev/null; echo $?", "1\n", 0},
		{"touch /etc/x", "touch: cannot touch '/etc/x': Permission denied\n", 1},
		{"sudo touch /etc/x && stat -c '%U' /etc/x", "root\n", 0},
		{"sudo useradd -m -s /bin/bash ana && id ana", "uid=1001(ana) gid=1001(ana) groups=1001(ana)\n", 0},
		{"id", "uid=1000(forja) gid=1000(forja) groups=1000(forja),27(sudo)\n", 0},
		{"cut -d: -f1,7 /etc/passwd | grep forja", "forja:/bin/bash\n", 0},
		{"echo 'a b c' | tr a-z A-Z", "A B C\n", 0},
		{"set -e; false; echo no-llega", "", 1},
		{"cat <<EOF\nhola $USER\nEOF", "hola forja\n", 0},
		{"mkdir d; touch d/x; rm d", "rm: cannot remove 'd': Is a directory\n", 1},
		{"printf 'puerto=8000\nmodo=dev\n' > c; sed -i 's/^puerto=8000$/puerto=9090/; s/dev/prod/' c; cat c", "puerto=9090\nmodo=prod\n", 0},
		{"echo 'a-b-c' | sed 's/-/+/g'", "a+b+c\n", 0},
		{"printf '1\n2\n3\n' | sed -n '2p'", "2\n", 0},
		{"printf 'x\ny\n' | sed '/x/d'", "y\n", 0},
		{"echo 'hola mundo' | sed -E 's/(\\w+) (\\w+)/\\2 \\1/'", "mundo hola\n", 0},
		{"f=/a/b/app-2026.log; echo ${f##*-} ${f%.log} ${f##*/}", "2026.log /a/b/app-2026 app-2026.log\n", 0},
		{"tree", "bash: tree: command not found\n", 127},
		{"sudo apt install -y tree 2>&1 | tail -1", "E: Unable to locate package tree\n", 0},
		{"sudo apt update >/dev/null; sudo apt install -y tree >/dev/null; command -v tree; mkdir -p x/y; tree x", "/usr/bin/tree\nx\n└── y\n\n1 directory, 0 files\n", 0},
		{"echo $PATH", "/usr/local/bin:/usr/bin:/bin:/usr/local/games:/usr/games\n", 0},
		{"while true; do :; done", "bash: [emulador] demasiados comandos en una sola línea (¿bucle infinito?)\n", 130},
	}
	for _, c := range casos {
		sh := nuevo(t)
		r := sh.Exec(c.src)
		if r.Out != c.out || r.Code != c.code {
			t.Errorf("%q:\n obtenido %q (código %d)\n esperado %q (código %d)", c.src, r.Out, r.Code, c.out, c.code)
		}
	}
}

func TestIncompleta(t *testing.T) {
	for src, quiere := range map[string]bool{
		"echo 'hola": true, "if true; then": true, "cat > f <<'EOF'": true, "cat > f <<EOF\nlinea": true,
		"cat > f <<'EOF'\n#!/bin/bash\nEOF": false, "cat <<-FIN\n\tx\n\tFIN": false, "echo hola": false, "for x in a; do": true,
	} {
		if Incompleta(src) != quiere {
			t.Errorf("Incompleta(%q) = %v", src, !quiere)
		}
	}
}

func TestScriptsYProcesos(t *testing.T) {
	sh := nuevo(t)
	pasos := []struct{ src, contiene string }{
		{"mkdir -p ~/bin && printf '#!/bin/bash\\necho \"hola $1\"\\n' > ~/bin/saludo", ""},
		{"~/bin/saludo ana", "Permission denied"},
		{"chmod +x ~/bin/saludo; saludo ana", "command not found"}, // ~/bin aún no está en el PATH de esta sesión
	}
	for _, p := range pasos {
		r := sh.Exec(p.src)
		if p.contiene != "" && !strings.Contains(r.Out, p.contiene) {
			t.Fatalf("%q: %q no contiene %q", p.src, r.Out, p.contiene)
		}
	}
	sh.Login("forja") // un shell de login nuevo lee ~/.profile y añade ~/bin
	if r := sh.Exec("saludo ana"); r.Out != "hola ana\n" {
		t.Fatalf("tras login: %q", r.Out)
	}
	if r := sh.Exec("sleep 300 &"); !strings.HasPrefix(r.Out, "[1] ") {
		t.Fatalf("sleep &: %q", r.Out)
	}
	if r := sh.Exec("ps -eo user,args | grep -c 'sleep 300'"); r.Out != "1\n" {
		t.Fatalf("ps: %q", r.Out)
	}
	if r := sh.Exec("pkill -f 'sleep 300'; pgrep -f 'sleep 300'; echo $?"); r.Out != "1\n" {
		t.Fatalf("pkill: %q", r.Out)
	}
	if r := sh.Exec("sleep 2 & sleep 5; ps -eo args | grep -c '^sleep 2$'"); !strings.HasSuffix(r.Out, "\n0\n") {
		t.Fatalf("el proceso debería haber terminado: %q", r.Out)
	}
}

// FuzzShell: ninguna entrada debe colgar, agotar memoria ni hacer caer el intérprete.
func FuzzShell(f *testing.F) {
	for _, s := range []string{"echo hola | grep h > f; cat f", "for i in $(seq 1 3); do mkdir -p d$i; done", "x=${y:-z}; [[ $x == z ]] && echo ok",
		"f() { f; }; f", "cat <<EOF\n$HOME\nEOF", "sudo useradd -m ana; id ana", "while true; do :; done", "a=$(( 1 << 62 ))"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, src string) {
		if len(src) > 2048 {
			return
		}
		sh := nuevo(t)
		t0 := time.Now()
		_ = sh.Exec(src)
		_ = sh.Exec(src)
		if d := time.Since(t0); d > 3*time.Second {
			t.Fatalf("demasiado lento (%v): %q", d, src)
		}
	})
}
