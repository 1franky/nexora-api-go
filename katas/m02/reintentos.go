// Package m02 es la kata de cierre del módulo M02: errores (centinelas, tipos
// propios, errors.Is/As/Join, Unwrap), tipos de función y closures que
// envuelven a otras funciones, lo mismo que Chain y los middlewares, sin HTTP.
//
// Tiempo objetivo: 20–30 min. Sin documentación externa más allá de `go doc`
// (ej. `go doc errors.Join`, `go doc errors.As`).
//
// Correr las pruebas (tienen build tag para no romper `make check` mientras
// la kata está sin resolver):
//
//	go test -tags kata -race -v ./katas/m02
//
// Las pruebas ya están escritas: NO las modifiques. Solo completa este archivo.
package m02

import (
	"context"
	"errors"
	"fmt"
	"slices"
)

// Op es una operación que puede fallar (una llamada a otro servicio, por ejemplo).
type Op func(ctx context.Context) error

// Decorator envuelve una Op y devuelve otra con comportamiento extra.
// Es el mismo patrón que Middleware en httpx, pero sobre funciones.
type Decorator func(Op) Op

// ErrPermanent marca un error que NO vale la pena reintentar (por ejemplo,
// "cuenta no encontrada"). Una Op lo indica envolviéndolo:
// fmt.Errorf("cuenta 42: %w", ErrPermanent).
var ErrPermanent = errors.New("error permanente")

// ErrPanic se usa cuando la Op hace panic (ver WithRecover).
var ErrPanic = errors.New("panic en la operación")

// AttemptError describe el fallo de UN intento.
type AttemptError struct {
	Attempt int   // número de intento, empezando en 1
	Err     error // el error de ese intento
}

func (e AttemptError) Error() string {
	return fmt.Sprintf("intento %d: %v", e.Attempt, e.Err)
}

func (e AttemptError) Unwrap() error {
	return e.Err
}

// Compose aplica los decoradores alrededor de op. El primero de la lista es el
// más externo: Compose(op, A, B) == A(B(op)).
func Compose(op Op, ds ...Decorator) Op {
	for _, d := range slices.Backward(ds) {
		op = d(op)
	}
	return op
}

// WithRetry ejecuta la Op hasta max veces (si max < 1, se trata como 1).
//
// Reglas, en este orden, después de cada intento:
//   - éxito (nil) → devuelve nil de inmediato.
//   - el error es (o envuelve) ErrPermanent → no reintenta.
//   - ctx ya está cancelado → no reintenta.
//
// Si al final no hubo éxito, devuelve errors.Join de un *AttemptError por
// cada intento hecho, en orden. Si ctx se canceló, agrega también ctx.Err()
// al Join (para que errors.Is(err, context.Canceled) funcione).
//
// No hace falta esperar entre intentos (sin backoff).
func WithRetry(maxAttempts int) Decorator {
	if maxAttempts < 1 {
		maxAttempts = 1
	}

	return func(op Op) Op {
		return func(ctx context.Context) error {
			attempts := make([]error, 0, maxAttempts)

			for i := 1; i <= maxAttempts; i++ {
				err := op(ctx)

				// Éxito.
				if err == nil {
					return nil
				}

				// Guardar el error del intento.
				attempts = append(attempts, &AttemptError{
					Attempt: i,
					Err:     err,
				})

				// Error permanente: no reintentar.
				if errors.Is(err, ErrPermanent) {
					break
				}

				// Contexto cancelado: no reintentar.
				if ctx.Err() != nil {
					attempts = append(attempts, ctx.Err())
					break
				}
			}

			return errors.Join(attempts...)
		}
	}
}

// WithRecover convierte un panic de la Op en un error que envuelve ErrPanic e
// incluye el valor del panic en el texto: "panic en la operación: <valor>".
func WithRecover() Decorator {
	return func(op Op) Op {
		return func(ctx context.Context) (err error) {
			defer func() {
				if r := recover(); r != nil {
					err = fmt.Errorf("%w: %v", ErrPanic, r)
				}
			}()

			return op(ctx)
		}
	}
}
