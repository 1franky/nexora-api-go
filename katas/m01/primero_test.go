//go:build kata

package m01

import (
	"context"
	"errors"
	"testing"
	"time"
)

// dormir simula trabajo que respeta ctx: tarda d o abandona si ctx se cancela.
func dormir(ctx context.Context, d time.Duration, resultado string, err error) (string, error) {
	select {
	case <-time.After(d):
		return resultado, err
	case <-ctx.Done():
		return "", ctx.Err()
	}
}

func tarea(d time.Duration, resultado string, err error) Tarea {
	return func(ctx context.Context) (string, error) {
		return dormir(ctx, d, resultado, err)
	}
}

// Regla 1.
func TestPrimero_SinTareas(t *testing.T) {
	_, err := Primero(t.Context())
	if !errors.Is(err, ErrSinTareas) {
		t.Fatalf("err = %v, want ErrSinTareas", err)
	}
}

// Regla 2.
func TestPrimero_Exito(t *testing.T) {
	errFalla := errors.New("falla rápida")

	tests := []struct {
		name   string
		tareas []Tarea
		want   string
	}{
		{
			name:   "una sola",
			tareas: []Tarea{tarea(time.Millisecond, "única", nil)},
			want:   "única",
		},
		{
			name: "gana la más rápida",
			tareas: []Tarea{
				tarea(200*time.Millisecond, "lenta", nil),
				tarea(5*time.Millisecond, "rápida", nil),
			},
			want: "rápida",
		},
		{
			name: "un error rápido no gana",
			tareas: []Tarea{
				tarea(time.Millisecond, "", errFalla),
				tarea(20*time.Millisecond, "correcta", nil),
			},
			want: "correcta",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Primero(t.Context(), tt.tareas...)
			if err != nil {
				t.Fatalf("Primero() error = %v, want nil", err)
			}
			if got != tt.want {
				t.Errorf("Primero() = %q, want %q", got, tt.want)
			}
		})
	}
}

// Regla 3.
func TestPrimero_CancelaPerdedoras(t *testing.T) {
	cancelada := make(chan struct{}, 1)
	perdedora := func(ctx context.Context) (string, error) {
		<-ctx.Done() // nunca termina sola: solo si la cancelan
		cancelada <- struct{}{}
		return "", ctx.Err()
	}

	got, err := Primero(t.Context(), perdedora, tarea(5*time.Millisecond, "ganadora", nil))
	if err != nil || got != "ganadora" {
		t.Fatalf("Primero() = (%q, %v), want (\"ganadora\", nil)", got, err)
	}

	select {
	case <-cancelada:
	case <-time.After(time.Second):
		t.Fatal("la perdedora nunca fue cancelada (¿cancelas el ctx al encontrar ganadora?)")
	}
}

// Regla 4.
func TestPrimero_TodasFallan(t *testing.T) {
	e1 := errors.New("falla 1")
	e2 := errors.New("falla 2")

	_, err := Primero(t.Context(), tarea(time.Millisecond, "", e1), tarea(5*time.Millisecond, "", e2))
	if err == nil {
		t.Fatal("Primero() error = nil, want error")
	}
	for _, want := range []error{e1, e2} {
		if !errors.Is(err, want) {
			t.Errorf("errors.Is(err, %q) = false; err = %v", want, err)
		}
	}
}

// Regla 5.
func TestPrimero_CtxCancelado(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 20*time.Millisecond)
	defer cancel()

	inicio := time.Now()
	_, err := Primero(ctx, tarea(time.Hour, "nunca", nil), tarea(time.Hour, "jamás", nil))

	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("err = %v, want que envuelva context.DeadlineExceeded", err)
	}
	if d := time.Since(inicio); d > time.Second {
		t.Errorf("Primero tardó %v; debía regresar poco después del timeout", d)
	}
}
