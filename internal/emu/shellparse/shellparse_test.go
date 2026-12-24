package shellparse

import (
	"errors"
	"reflect"
	"strings"
	"testing"
)

func TestSplit(t *testing.T) {
	casos := map[string][]string{
		`docker run -d --name forja-web -p 8080:80 nginx:1.30-alpine`: {"docker", "run", "-d", "--name", "forja-web", "-p", "8080:80", "nginx:1.30-alpine"},
		`echo 'hola mundo'`:              {"echo", "hola mundo"},
		`echo "dijo \"hola\""`:           {"echo", `dijo "hola"`},
		`echo a\ b`:                      {"echo", "a b"},
		`kubectl get pods # comentario`:  {"kubectl", "get", "pods"},
		`   `:                            nil,
		`# solo comentario`:              nil,
		`echo ''`:                        {"echo", ""},
		`echo x"y"'z'`:                   {"echo", "xyz"},
		`kubectl get deploy -o=jsonpath`: {"kubectl", "get", "deploy", "-o=jsonpath"},
	}
	for in, want := range casos {
		got, err := Split(in)
		if err != nil {
			t.Fatalf("%q: %v", in, err)
		}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("%q: got %q want %q", in, got, want)
		}
	}
}

func TestSplitNoSoportado(t *testing.T) {
	for _, in := range []string{"ls | grep x", "a; b", "a && b", "echo > f", "echo $HOME", "echo `id`", `echo "$(id)"`, "(a)", "a &"} {
		_, err := Split(in)
		if !errors.Is(err, ErrNoSoportado) {
			t.Errorf("%q: quiero ErrNoSoportado, got %v", in, err)
		}
	}
	for _, in := range []string{`echo "abierta`, `echo 'abierta`, `echo \`, strings.Repeat("a", 9000)} {
		if _, err := Split(in); err == nil {
			t.Errorf("%q: debería fallar", in)
		}
	}
}

func FuzzSplit(f *testing.F) {
	for _, s := range []string{`docker run -p 8080:80 x`, `echo "a\"b"`, `'`, `a\`, "a|b", "ñandú 'á'"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		toks, err := Split(s)
		if err != nil {
			return
		}
		if len(toks) > 513 {
			t.Fatal("demasiados tokens")
		}
	})
}
