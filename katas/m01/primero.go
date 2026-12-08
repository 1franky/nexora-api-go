// Package m01 es la kata de cierre del módulo M01: goroutines, canales,
// select y context, lo mismo que usaste en el apagado limpio, sin HTTP.
//
// Tiempo objetivo: 15–30 min. Sin mirar documentación externa más allá de
// `go doc` (ej. `go doc context.WithCancel`, `go doc errors.Join`).
//
// Correr las pruebas (tienen build tag para no romper `make check` mientras
// la kata está sin resolver):
//
//	go test -tags kata -race -v ./katas/m01
package m01

import (
	"context"
	"errors"
	"fmt"
)

// Tarea es un trabajo que puede tardar y que debe respetar ctx: si ctx se
// cancela, debería abandonar y devolver ctx.Err().
type Tarea func(ctx context.Context) (string, error)

// ErrSinTareas se devuelve si Primero se llama sin tareas.
var ErrSinTareas = errors.New("sin tareas")

type resultadoTarea struct {
	valor string
	err   error
}

// Primero corre todas las tareas EN PARALELO y devuelve el resultado de la
// primera que termine SIN error.
//
// Reglas (cada una tiene su prueba en primero_test.go):
//  1. Sin tareas → ErrSinTareas.
//  2. Gana la primera que termine con éxito; las que fallen antes se ignoran.
//  3. Cuando hay ganadora, las demás deben ser CANCELADAS (su ctx se cancela).
//  4. Si TODAS fallan → un error que contenga todos sus errores
//     (errors.Is debe encontrar cada uno).
//  5. Si el ctx de quien llama se cancela antes → devolver un error que
//     envuelva ctx.Err().
//  6. Ninguna goroutine puede quedarse bloqueada para siempre (pista: el
//     tamaño del buffer del canal).
//
// Pistas: context.WithCancel, un `chan` de resultados, `select` dentro de un
// `for` que cuente cuántas tareas han respondido.
func Primero(ctx context.Context, tareas ...Tarea) (string, error) {
	if len(tareas) == 0 {
		return "", ErrSinTareas
	}

	taskCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	// Buffer igual al número de tareas para que ninguna goroutine quede
	// bloqueada enviando si ya salimos de Primero antes de leer todo.
	resultados := make(chan resultadoTarea, len(tareas))

	for _, t := range tareas {
		go func(fn Tarea) {
			val, err := fn(taskCtx)
			resultados <- resultadoTarea{valor: val, err: err}
		}(t)
	}

	errs := make([]error, 0, len(tareas))

	for range len(tareas) {
		select {
		case res := <-resultados:
			if res.err == nil {
				cancel()
				return res.valor, nil
			}
			errs = append(errs, res.err)
		case <-ctx.Done():
			cancel()
			return "", fmt.Errorf("contexto cancelado: %w", ctx.Err())
		}
	}

	return "", errors.Join(errs...)
}
