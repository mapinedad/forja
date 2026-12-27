package shell

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"mvdan.cc/sh/v3/expand"
	"mvdan.cc/sh/v3/syntax"

	"github.com/mapinedad/forja/internal/emu/vfs"
)

// bTest implementa test y [ (POSIX, con -a y -o).
func bTest(s *Shell, args []string, io3 stdio) error {
	a := args[1:]
	if args[0] == "[" {
		if len(a) == 0 || a[len(a)-1] != "]" {
			fmt.Fprintln(io3.err, "bash: [: missing `]'")
			return ret(s, 2)
		}
		a = a[:len(a)-1]
	}
	p := &testParser{s: s, a: a}
	ok, err := p.or()
	if err == nil && p.i < len(p.a) {
		err = fmt.Errorf("%s: unexpected argument", p.a[p.i])
	}
	if err != nil {
		fmt.Fprintf(io3.err, "bash: %s: %v\n", args[0], err)
		return ret(s, 2)
	}
	return ret(s, b2i(!ok))
}

type testParser struct {
	s *Shell
	a []string
	i int
}

func (p *testParser) peek() string {
	if p.i < len(p.a) {
		return p.a[p.i]
	}
	return ""
}

func (p *testParser) or() (bool, error) {
	l, err := p.and()
	for err == nil && p.peek() == "-o" {
		p.i++
		var r bool
		r, err = p.and()
		l = l || r
	}
	return l, err
}

func (p *testParser) and() (bool, error) {
	l, err := p.not()
	for err == nil && p.peek() == "-a" {
		p.i++
		var r bool
		r, err = p.not()
		l = l && r
	}
	return l, err
}

func (p *testParser) not() (bool, error) {
	if p.peek() == "!" && p.i+1 < len(p.a) {
		p.i++
		v, err := p.not()
		return !v, err
	}
	return p.prim()
}

var binarios = map[string]bool{"=": true, "==": true, "!=": true, "-eq": true, "-ne": true, "-lt": true, "-le": true, "-gt": true, "-ge": true, "-nt": true, "-ot": true, "<": true, ">": true}

func (p *testParser) prim() (bool, error) {
	if p.i >= len(p.a) {
		return false, nil
	}
	x := p.a[p.i]
	if x == "(" {
		p.i++
		v, err := p.or()
		if p.peek() != ")" {
			return false, fmt.Errorf("`)' expected")
		}
		p.i++
		return v, err
	}
	if p.i+2 < len(p.a)+1 && p.i+1 < len(p.a) && binarios[p.a[p.i+1]] && p.i+2 < len(p.a) {
		op, y := p.a[p.i+1], p.a[p.i+2]
		p.i += 3
		return p.s.binario(op, x, y)
	}
	if len(x) == 2 && x[0] == '-' && p.i+1 < len(p.a) {
		p.i += 2
		return p.s.unario(x, p.a[p.i-1])
	}
	p.i++
	return x != "", nil
}

func (s *Shell) binario(op, x, y string) (bool, error) {
	switch op {
	case "=", "==":
		return x == y, nil
	case "!=":
		return x != y, nil
	case "<":
		return x < y, nil
	case ">":
		return x > y, nil
	case "-nt", "-ot":
		ix, ex := s.FS.Stat(s.Cred, vfs.Abs(s.Cwd, x))
		iy, ey := s.FS.Stat(s.Cred, vfs.Abs(s.Cwd, y))
		if op == "-nt" {
			return ex == nil && (ey != nil || ix.MTime.After(iy.MTime)), nil
		}
		return ey == nil && (ex != nil || ix.MTime.Before(iy.MTime)), nil
	}
	a, err1 := strconv.Atoi(strings.TrimSpace(x))
	b, err2 := strconv.Atoi(strings.TrimSpace(y))
	if err1 != nil {
		return false, fmt.Errorf("%s: integer expression expected", x)
	}
	if err2 != nil {
		return false, fmt.Errorf("%s: integer expression expected", y)
	}
	switch op {
	case "-eq":
		return a == b, nil
	case "-ne":
		return a != b, nil
	case "-lt":
		return a < b, nil
	case "-le":
		return a <= b, nil
	case "-gt":
		return a > b, nil
	case "-ge":
		return a >= b, nil
	}
	return false, fmt.Errorf("%s: unknown operator", op)
}

func (s *Shell) unario(op, x string) (bool, error) {
	switch op {
	case "-z":
		return x == "", nil
	case "-n":
		return x != "", nil
	case "-v":
		return s.vars[x].IsSet(), nil
	}
	i, err := s.FS.Stat(s.Cred, vfs.Abs(s.Cwd, x))
	existe := err == nil
	switch op {
	case "-e", "-a":
		return existe, nil
	case "-f":
		return existe && !i.Dir, nil
	case "-d":
		return existe && i.Dir, nil
	case "-s":
		return existe && (i.Tam > 0 || i.Dir), nil
	case "-r", "-w", "-x":
		if !existe {
			return false, nil
		}
		bit := map[string]uint32{"-r": 4, "-w": 2, "-x": 1}[op]
		if s.Cred.UID == 0 {
			return bit != 1 || i.Dir || i.Modo&0o111 != 0, nil
		}
		shift := uint32(0)
		if s.Cred.UID == i.UID {
			shift = 6
		} else {
			for _, g := range append([]int{s.Cred.GID}, s.Cred.Grupos...) {
				if g == i.GID {
					shift = 3
				}
			}
		}
		return i.Modo&(bit<<shift) != 0, nil
	case "-L", "-h", "-p", "-S", "-b", "-c", "-t":
		return false, nil
	case "-O":
		return existe && i.UID == s.Cred.UID, nil
	case "-G":
		return existe && i.GID == s.Cred.GID, nil
	case "-k":
		return existe && i.Modo&0o1000 != 0, nil
	case "-u":
		return existe && i.Modo&0o4000 != 0, nil
	case "-g":
		return existe && i.Modo&0o2000 != 0, nil
	}
	return false, fmt.Errorf("%s: unary operator expected", op)
}

// testExpr evalúa [[ ... ]].
func (s *Shell) testExpr(e syntax.TestExpr, io3 stdio) (bool, error) {
	cfg := s.cfg(io3)
	switch x := e.(type) {
	case *syntax.Word:
		v, err := expand.Literal(cfg, x)
		return v != "", err
	case *syntax.ParenTest:
		return s.testExpr(x.X, io3)
	case *syntax.UnaryTest:
		if x.Op == syntax.TsNot {
			v, err := s.testExpr(x.X, io3)
			return !v, err
		}
		w, ok := x.X.(*syntax.Word)
		if !ok {
			return false, fmt.Errorf("[emulador] expresión de test no soportada")
		}
		v, err := expand.Literal(cfg, w)
		if err != nil {
			return false, err
		}
		return s.unario(x.Op.String(), v)
	case *syntax.BinaryTest:
		switch x.Op {
		case syntax.AndTest:
			l, err := s.testExpr(x.X, io3)
			if err != nil || !l {
				return false, err
			}
			return s.testExpr(x.Y, io3)
		case syntax.OrTest:
			l, err := s.testExpr(x.X, io3)
			if err != nil || l {
				return l, err
			}
			return s.testExpr(x.Y, io3)
		}
		lw, ok1 := x.X.(*syntax.Word)
		rw, ok2 := x.Y.(*syntax.Word)
		if !ok1 || !ok2 {
			return false, fmt.Errorf("[emulador] expresión de test no soportada")
		}
		l, err := expand.Literal(cfg, lw)
		if err != nil {
			return false, err
		}
		switch x.Op {
		case syntax.TsMatch, syntax.TsMatchShort, syntax.TsNoMatch:
			pat, err := expand.Pattern(cfg, rw)
			if err != nil {
				return false, err
			}
			m := coincide(pat, l)
			if x.Op == syntax.TsNoMatch {
				return !m, nil
			}
			return m, nil
		case syntax.TsReMatch:
			r, err := expand.Literal(cfg, rw)
			if err != nil {
				return false, err
			}
			re, err := regexp.Compile(r)
			if err != nil {
				return false, fmt.Errorf("expresión regular inválida: %v", err)
			}
			return re.MatchString(l), nil
		}
		r, err := expand.Literal(cfg, rw)
		if err != nil {
			return false, err
		}
		return s.binario(x.Op.String(), l, r)
	}
	return false, fmt.Errorf("[emulador] expresión de test no soportada")
}
