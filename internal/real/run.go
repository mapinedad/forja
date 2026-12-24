// Package real implementa el modo real: sondas de solo lectura, escenario y clúster kind propio.
// Solo se compila en el binario nativo; nunca en WASM.
package real

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os/exec"
	"time"

	"github.com/mapinedad/forja/internal/limits"
)

// Runner ejecuta un programa con argv fijo (sin shell). Se sustituye en pruebas.
type Runner interface {
	Run(ctx context.Context, name string, args ...string) (stdout []byte, stderr string, code int, err error)
}

// ExecRunner usa os/exec con timeout y salida acotada.
type ExecRunner struct {
	Timeout time.Duration
}

// ErrSalidaExcesiva indica que la salida superó limits.MaxSalidaSonda.
var ErrSalidaExcesiva = errors.New("la salida del comando supera el límite")

func (r ExecRunner) Run(ctx context.Context, name string, args ...string) ([]byte, string, int, error) {
	t := r.Timeout
	if t == 0 {
		t = 60 * time.Second
	}
	ctx, cancel := context.WithTimeout(ctx, t)
	defer cancel()
	cmd := exec.CommandContext(ctx, name, args...) // argv fijo: nunca se invoca un shell
	out := limits.NewRingBuffer(limits.MaxSalidaSonda + 1)
	errb := limits.NewRingBuffer(64 << 10)
	cmd.Stdout, cmd.Stderr = out, errb
	err := cmd.Run()
	if out.Len() > limits.MaxSalidaSonda {
		return nil, errb.String(), -1, ErrSalidaExcesiva
	}
	if ctx.Err() == context.DeadlineExceeded {
		return out.Bytes(), errb.String(), -1, fmt.Errorf("%s: tiempo agotado tras %s", name, t)
	}
	var ee *exec.ExitError
	if errors.As(err, &ee) {
		return out.Bytes(), errb.String(), ee.ExitCode(), nil
	}
	if err != nil {
		return nil, errb.String(), -1, fmt.Errorf("%s: %w", name, err)
	}
	return bytes.TrimSpace(out.Bytes()), errb.String(), 0, nil
}

// Disponible indica si un programa está en el PATH.
func Disponible(name string) bool {
	_, err := exec.LookPath(name)
	return err == nil
}
