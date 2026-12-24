package limits

import (
	"bytes"
	"sync"
	"testing"
)

func TestRingBufferConservaUltimos(t *testing.T) {
	r := NewRingBuffer(5)
	r.Write([]byte("abc"))
	if got := r.String(); got != "abc" || r.Truncated() {
		t.Fatalf("got %q truncated=%v", got, r.Truncated())
	}
	r.Write([]byte("defg"))
	if got := r.String(); got != "cdefg" || !r.Truncated() {
		t.Fatalf("got %q truncated=%v", got, r.Truncated())
	}
	r.Write([]byte("0123456789"))
	if got := r.String(); got != "56789" {
		t.Fatalf("got %q", got)
	}
}

func TestRingBufferExactoNoTrunca(t *testing.T) {
	r := NewRingBuffer(3)
	r.Write([]byte("xyz"))
	if r.Truncated() || r.String() != "xyz" {
		t.Fatalf("got %q truncated=%v", r.String(), r.Truncated())
	}
}

func TestRingBufferConcurrente(t *testing.T) {
	r := NewRingBuffer(1024)
	var wg sync.WaitGroup
	for i := 0; i < 16; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 1000; j++ {
				r.Write([]byte("hola mundo\n"))
			}
		}()
	}
	wg.Wait()
	if r.Len() != 1024 {
		t.Fatalf("len=%d", r.Len())
	}
}

func FuzzRingBuffer(f *testing.F) {
	f.Add([]byte("hola"), []byte("mundo"), 4)
	f.Fuzz(func(t *testing.T, a, b []byte, c int) {
		if c <= 0 || c > 4096 {
			c = 8
		}
		r := NewRingBuffer(c)
		r.Write(a)
		r.Write(b)
		all := append(append([]byte{}, a...), b...)
		want := all
		if len(all) > c {
			want = all[len(all)-c:]
		}
		if !bytes.Equal(r.Bytes(), want) {
			t.Fatalf("got %q want %q", r.Bytes(), want)
		}
	})
}
