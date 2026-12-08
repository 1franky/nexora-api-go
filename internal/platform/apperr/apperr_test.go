package apperr

import (
	"testing"
)

// [Esqueleto M02-T01] Pruebas de los errores de dominio.
//
// Criterio de aceptación: errors.Is(err, ErrNotFound) funciona aunque el
// error venga envuelto con %w DOS veces:
//
//	err := NotFound("Movimiento no encontrado.")
//	err = fmt.Errorf("repo: %w", err)
//	err = fmt.Errorf("servicio: %w", err)
//	errors.Is(err, ErrNotFound) // debe ser true
//
// Para el PR: explica con TUS palabras cómo errors.Is "atraviesa" las capas
// (¿quién llama a Unwrap y cuántas veces?).

// TODO(tú) TestIs — prueba en TABLA, una fila por clase de error.
//
// Campos sugeridos: name, err (ya envuelto 2 veces), want (el centinela).
// Y en cada fila comprueba DOS cosas:
//   - errors.Is(tt.err, tt.want) == true
//   - que NO es ninguna de las OTRAS clases (un NotFound no debe ser
//     también Conflict). Pista: recorre una lista con los 5 centinelas.
//
// Mutaciones que debe detectar:
//   - Unwrap devuelve nil
//   - el constructor de Conflict usa ErrNotFound (copy-paste)
func TestIs(t *testing.T) {
	t.Skip("TODO(tú): implementa y borra este t.Skip")
}

// TODO(tú) TestMessage — tabla:
//   - DomainError directo           → (mensaje, true)
//   - DomainError envuelto 2 veces  → (mensaje, true)
//   - errors.New("pgx: conn reset") → ("", false)  ← el que protege contra
//     filtrar detalles internos al cliente
//   - nil                           → ("", false)
func TestMessage(t *testing.T) {
	t.Skip("TODO(tú): implementa y borra este t.Skip")
}

// TODO(tú) (opcional) TestError — ¿qué imprime err.Error() de un
// DomainError, directo y envuelto? Decide el formato y fíjalo con una
// prueba: es lo que verás en los logs de producción.

// TODO(tú) (opcional, recomendado) ExampleNotFound — una función Example
// (ve `go doc testing` sección Examples): es documentación que además se
// ejecuta como prueba, comparando la salida con un comentario `// Output:`.
