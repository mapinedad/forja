package git_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/mapinedad/forja/internal/emu/git"
	"github.com/mapinedad/forja/internal/emu/shell"
	"github.com/mapinedad/forja/internal/emu/vfs"
)

func nuevo(t *testing.T) *shell.Shell {
	t.Helper()
	ahora := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	sis := shell.NuevoSistema(vfs.New(), func() time.Time { return ahora }, func(d time.Duration) { ahora = ahora.Add(d) })
	shell.Archivos(sis.Comandos)
	shell.Texto(sis.Comandos)
	shell.SistemaCmds(sis.Comandos)
	git.Registrar(sis.Comandos)
	return shell.Nuevo(sis, "forja")
}

func ejecutar(t *testing.T, sh *shell.Shell, src string) string {
	t.Helper()
	r := sh.Exec(src)
	if r.Code != 0 {
		t.Fatalf("%q terminó con %d:\n%s", src, r.Code, r.Out)
	}
	return r.Out
}

const guion = `set -e
git config --global user.name "Ana Pérez"
git config --global user.email ana@example.com
mkdir -p proyecto/src && cd proyecto
git init -q
printf 'hola\n' > README.md
printf '#!/bin/bash\necho x\n' > src/run.sh
chmod +x src/run.sh
printf 'secreto\n' > .env
printf '.env\n*.log\n' > .gitignore
touch app.log
git add .
GIT_AUTHOR_DATE=2026-01-01T00:00:00Z GIT_COMMITTER_DATE=2026-01-01T00:00:00Z git commit -q -m "Primer commit"
git switch -q -c rama
printf 'adios\n' >> README.md
GIT_AUTHOR_DATE=2026-01-02T00:00:00Z GIT_COMMITTER_DATE=2026-01-02T00:00:00Z git commit -q -am "Cambio en rama"
git switch -q main
printf 'otro\n' > otro.txt
git add otro.txt
GIT_AUTHOR_DATE=2026-01-03T00:00:00Z GIT_COMMITTER_DATE=2026-01-03T00:00:00Z git commit -q -m "Otro"
GIT_AUTHOR_DATE=2026-01-04T00:00:00Z GIT_COMMITTER_DATE=2026-01-04T00:00:00Z git merge -q --no-edit rama -m "Fusión"
`

// Los hashes de los objetos deben coincidir con los de git real (si está instalado).
func TestHashesIgualQueGitReal(t *testing.T) {
	sh := nuevo(t)
	ejecutar(t, sh, guion)
	emu := ejecutar(t, sh, "cd ~/proyecto && git log --format='%T %s' && git ls-files -s && git status --porcelain --ignored")
	if _, err := exec.LookPath("git"); err != nil || runtime.GOOS == "windows" {
		t.Skip("sin git en un sistema tipo Unix: solo se comprueba el emulador")
	}
	dir := t.TempDir()
	home := filepath.Join(dir, "home")
	os.MkdirAll(home, 0o755)
	script := strings.ReplaceAll(guion, "set -e\n", "set -e\ncd "+home+"\n")
	cmd := exec.Command("bash", "-c", script+"\ngit log --format='%T %s' && git ls-files -s && git status --porcelain --ignored")
	cmd.Env = append(os.Environ(), "HOME="+home, "GIT_CONFIG_NOSYSTEM=1", "GIT_CONFIG_GLOBAL="+filepath.Join(home, ".gitconfig"))
	cmd.Env = append(cmd.Env, "GIT_CONFIG_COUNT=1", "GIT_CONFIG_KEY_0=init.defaultBranch", "GIT_CONFIG_VALUE_0=main")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git real: %v\n%s", err, out)
	}
	if string(out) != emu {
		t.Fatalf("difieren\n--- real\n%s\n--- emulado\n%s", out, emu)
	}
}

func TestConflictoYRemoto(t *testing.T) {
	sh := nuevo(t)
	ejecutar(t, sh, `git config --global user.name Ana; git config --global user.email a@b.c
git init -q --bare ~/servidor/p.git
git clone -q ~/servidor/p.git p 2>/dev/null; cd p
echo uno > a.txt; git add a.txt; git commit -q -m uno; git push -q -u origin main 2>/dev/null
git switch -q -c b; echo dos > a.txt; git commit -q -am dos; git switch -q main
echo tres > a.txt; git commit -q -am tres`)
	r := sh.Exec("cd ~/p && git merge b")
	if r.Code != 1 || !strings.Contains(r.Out, "CONFLICT (content): Merge conflict in a.txt") {
		t.Fatalf("se esperaba conflicto: %d %q", r.Code, r.Out)
	}
	if out := ejecutar(t, sh, "cat a.txt; git status --porcelain"); out != "<<<<<<< HEAD\ntres\n=======\ndos\n>>>>>>> b\nUU a.txt\n" {
		t.Fatalf("marcas: %q", out)
	}
	ejecutar(t, sh, "echo resuelto > a.txt; git add a.txt; git commit -q -m fusion; git push -q 2>/dev/null")
	if out := ejecutar(t, sh, "git -C ~/servidor/p.git log --format=%s -n 1"); out != "fusion\n" {
		t.Fatalf("push: %q", out)
	}
	if r := sh.Exec("git rebase main 2>&1"); r.Code != 0 {
		t.Fatalf("rebase al día: %q", r.Out)
	}
}
