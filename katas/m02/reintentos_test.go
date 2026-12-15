//go:build kata

package m02

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
)

var errRed = errors.New("red caída")

// fallaN devuelve una Op que falla con errRed las primeras n veces y luego
// tiene éxito. calls cuenta cuántas veces se llamó.
func fallaN(n int, calls *int) Op {
	return func(_ context.Context) error {
		*calls++
		if *calls <= n {
			return fmt.Errorf("llamada %d: %w", *calls, errRed)
		}
		return nil
	}
}

func TestAttemptError(t *testing.T) {
	var err error = &AttemptError{Attempt: 2, Err: errRed}

	if got, want := err.Error(), "intento 2: red caída"; got != want {
		t.Errorf("Error() = %q, want %q", got, want)
	}
	if !errors.Is(err, errRed) {
		t.Error("errors.Is(err, errRed) = false: falta Unwrap")
	}
}

func TestCompose(t *testing.T) {
	var trace []string
	deco := func(name string) Decorator {
		return func(next Op) Op {
			return func(ctx context.Context) error {
				trace = append(trace, name+"-antes")
				err := next(ctx)
				trace = append(trace, name+"-después")
				return err
			}
		}
	}
	op := func(context.Context) error { trace = append(trace, "op"); return nil }

	if err := Compose(op, deco("A"), deco("B"))(t.Context()); err != nil {
		t.Fatalf("err = %v, want nil", err)
	}

	want := "A-antes B-antes op B-después A-después"
	if got := strings.Join(trace, " "); got != want {
		t.Errorf("traza = %q, want %q", got, want)
	}
}

func TestWithRetry(t *testing.T) {
	tests := []struct {
		name      string
		fallas    int // cuántas veces falla antes de tener éxito
		max       int
		wantCalls int
		wantErr   bool
	}{
		{name: "éxito al primer intento", fallas: 0, max: 3, wantCalls: 1},
		{name: "éxito al tercer intento", fallas: 2, max: 3, wantCalls: 3},
		{name: "se agotan los intentos", fallas: 5, max: 3, wantCalls: 3, wantErr: true},
		{name: "max 0 se trata como 1", fallas: 5, max: 0, wantCalls: 1, wantErr: true},
		{name: "max negativo se trata como 1", fallas: 5, max: -2, wantCalls: 1, wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			calls := 0
			err := WithRetry(tt.max)(fallaN(tt.fallas, &calls))(t.Context())

			if calls != tt.wantCalls {
				t.Errorf("llamadas = %d, want %d", calls, tt.wantCalls)
			}
			if (err != nil) != tt.wantErr {
				t.Fatalf("err = %v, wantErr %v", err, tt.wantErr)
			}
			if err == nil {
				return
			}
			if !errors.Is(err, errRed) {
				t.Errorf("errors.Is(err, errRed) = false; err = %v", err)
			}
		})
	}
}

func TestWithRetry_UnAttemptErrorPorIntento(t *testing.T) {
	calls := 0
	err := WithRetry(3)(fallaN(10, &calls))(t.Context())

	// errors.Join devuelve algo que implementa Unwrap() []error.
	joined, ok := err.(interface{ Unwrap() []error }) //nolint:errorlint // queremos el Join de primer nivel
	if !ok {
		t.Fatalf("err = %T, want el resultado de errors.Join", err)
	}

	errs := joined.Unwrap()
	if len(errs) != 3 {
		t.Fatalf("len(errores) = %d, want 3: %v", len(errs), err)
	}
	for i, e := range errs {
		var ae *AttemptError
		if !errors.As(e, &ae) {
			t.Fatalf("errores[%d] = %T, want *AttemptError", i, e)
		}
		if ae.Attempt != i+1 {
			t.Errorf("errores[%d].Attempt = %d, want %d", i, ae.Attempt, i+1)
		}
	}

	want := "intento 1: llamada 1: red caída\nintento 2: llamada 2: red caída\nintento 3: llamada 3: red caída"
	if err.Error() != want {
		t.Errorf("err.Error() =\n%s\nwant\n%s", err.Error(), want)
	}
}

func TestWithRetry_Permanente(t *testing.T) {
	calls := 0
	op := func(context.Context) error {
		calls++
		return fmt.Errorf("cuenta 42: %w", ErrPermanent)
	}

	err := WithRetry(5)(op)(t.Context())

	if calls != 1 {
		t.Errorf("llamadas = %d, want 1 (un error permanente no se reintenta)", calls)
	}
	if !errors.Is(err, ErrPermanent) {
		t.Errorf("errors.Is(err, ErrPermanent) = false; err = %v", err)
	}
	var ae *AttemptError
	if !errors.As(err, &ae) || ae.Attempt != 1 {
		t.Errorf("se esperaba un *AttemptError del intento 1; err = %v", err)
	}
}

func TestWithRetry_ContextoCancelado(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	calls := 0
	op := func(context.Context) error {
		calls++
		if calls == 2 {
			cancel() // alguien cancela mientras se reintenta
		}
		return errRed
	}

	err := WithRetry(10)(op)(ctx)

	if calls != 2 {
		t.Errorf("llamadas = %d, want 2 (tras cancelar no se reintenta)", calls)
	}
	if !errors.Is(err, context.Canceled) {
		t.Errorf("errors.Is(err, context.Canceled) = false; err = %v", err)
	}
	if !errors.Is(err, errRed) {
		t.Errorf("errors.Is(err, errRed) = false; err = %v", err)
	}
}

func TestWithRecover(t *testing.T) {
	t.Run("convierte el panic en error", func(t *testing.T) {
		op := func(context.Context) error { panic("se rompió") }

		err := WithRecover()(op)(t.Context())

		if !errors.Is(err, ErrPanic) {
			t.Fatalf("errors.Is(err, ErrPanic) = false; err = %v", err)
		}
		if got, want := err.Error(), "panic en la operación: se rompió"; got != want {
			t.Errorf("Error() = %q, want %q", got, want)
		}
	})

	t.Run("sin panic devuelve el error de la Op tal cual", func(t *testing.T) {
		op := func(context.Context) error { return errRed }

		if err := WithRecover()(op)(t.Context()); err != errRed { //nolint:errorlint // debe ser el MISMO error
			t.Errorf("err = %v, want errRed sin envolver", err)
		}
	})

	t.Run("sin panic y sin error devuelve nil", func(t *testing.T) {
		op := func(context.Context) error { return nil }

		if err := WithRecover()(op)(t.Context()); err != nil {
			t.Errorf("err = %v, want nil", err)
		}
	})
}

// El orden importa: Recover por DENTRO de Retry convierte cada panic en un
// intento fallido (y se reintenta); por FUERA, el panic no se reintenta.
func TestCompose_OrdenRetryRecover(t *testing.T) {
	t.Run("Recover dentro: cada panic cuenta como intento", func(t *testing.T) {
		calls := 0
		op := func(context.Context) error {
			calls++
			if calls < 3 {
				panic("inestable")
			}
			return nil
		}

		err := Compose(op, WithRetry(3), WithRecover())(t.Context())

		if err != nil || calls != 3 {
			t.Errorf("err = %v, llamadas = %d; want nil y 3", err, calls)
		}
	})

	t.Run("Recover fuera: el panic corta los reintentos", func(t *testing.T) {
		calls := 0
		op := func(context.Context) error {
			calls++
			panic("inestable")
		}

		err := Compose(op, WithRecover(), WithRetry(3))(t.Context())

		if !errors.Is(err, ErrPanic) || calls != 1 {
			t.Errorf("err = %v, llamadas = %d; want ErrPanic y 1", err, calls)
		}
	})
}
