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

// TODO(tú) 1 · Error() con el formato exacto "intento N: <err>" y Unwrap().
// Piensa: ¿receptor de valor o de puntero? Las pruebas usan errors.As con
// *AttemptError.

// Compose aplica los decoradores alrededor de op. El primero de la lista es el
// más externo: Compose(op, A, B) == A(B(op)).
//
// TODO(tú) 2.
func Compose(op Op, ds ...Decorator) Op {
	_ = ds // borra esta línea al implementar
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
//
// TODO(tú) 3.
func WithRetry(maxAttempts int) Decorator {
	_ = maxAttempts // borra esta línea al implementar
	return func(op Op) Op { return op }
}

// WithRecover convierte un panic de la Op en un error que envuelve ErrPanic e
// incluye el valor del panic en el texto: "panic en la operación: <valor>".
//
// TODO(tú) 4. Pista: una función con resultado NOMBRADO (err error) es la
// única forma de que un defer cambie lo que la función devuelve.
func WithRecover() Decorator {
	return func(op Op) Op { return op }
}
