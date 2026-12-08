// Package apperr define los errores de dominio del API: el equivalente en Go
// de las excepciones de common/domain/DomainExceptions.kt en nexora-api.
//
// [Esqueleto M02-T01] Completa los TODO(tú) y borra estas dos líneas.
package apperr

// ---------------------------------------------------------------------------
// Cómo lo hace Kotlin (referencia)
// ---------------------------------------------------------------------------
//
//	class NotFoundException(message: String)     → 404
//	class BusinessRuleException(message: String) → 400
//	class ForbiddenException(message: String)    → 403
//	class ConflictException(message: String)     → 409
//	class UnauthorizedException(message: String) → 401
//
//	throw NotFoundException("Movimiento no encontrado.")
//	throw ConflictException("Ya existe una cuenta registrada con ese email.")
//
// GlobalExceptionHandler usa el TIPO de la excepción para elegir el código
// HTTP, y el MENSAJE (en español, va tal cual al cliente) para el cuerpo.
// Tu versión en Go necesita las dos cosas: un "tipo" y un mensaje.
//
// En Go no hay excepciones ni herencia. Hay dos herramientas:
//   - errores CENTINELA: variables `var ErrX = errors.New("…")` que se
//     comparan con errors.Is (¿ES de esta clase?).
//   - TIPOS de error: un struct que implementa `Error() string`, y que se
//     extrae con errors.As (¿qué DATOS trae?).
// Esta tarea combina ambos.

// TODO(tú) 1 · Los 5 centinelas: ErrNotFound, ErrBusinessRule, ErrForbidden,
// ErrConflict, ErrUnauthorized.
//   - Agrúpalos en un solo bloque `var ( … )`, cada uno con su comentario
//     (revive te los va a pedir: son exportados).
//   - ¿Qué texto les pones? Ese texto NO es el que verá el cliente (eso es
//     el Message de abajo). Piensa en quién SÍ lo va a leer.

// TODO(tú) 2 · El tipo que lleva el mensaje en español:
//
//	type DomainError struct {
//		Kind    error  // uno de los centinelas de arriba
//		Message string // el texto para el cliente, igual que en Kotlin
//	}
//
//   - Método Error() string: ¿qué devuelve? (lo que salga en los logs).
//   - Método Unwrap() error: devuelve Kind. ESTO es lo que hace que
//     errors.Is(err, ErrNotFound) encuentre el centinela "dentro" del
//     DomainError, aunque además venga envuelto con %w.
//   - ¿Receptor por valor (d DomainError) o por puntero (d *DomainError)?
//     Elige uno y sé CONSISTENTE: errors.As busca exactamente ese tipo.

// TODO(tú) 3 · Constructores para que el resto del código no arme el struct
// a mano, uno por clase:
//
//	return apperr.NotFound("Movimiento no encontrado.")
//
//   - ¿Deben devolver `error` o `*DomainError`? Pista: lee la TRAMPA de abajo
//     y quédate con `error`.
//   - Opcional: una variante con formato (como fmt.Errorf) si la necesitas
//     para mensajes con datos ("Categoría %q archivada.").

// TODO(tú) 4 · Una forma de que M02-T02 (WriteError) saque el mensaje:
//
//	// Message devuelve el mensaje para el cliente si err contiene un
//	// DomainError (aunque venga envuelto).
//	func Message(err error) (string, bool)
//
//   - Usa errors.As. ¿Qué devuelve si err es un error cualquiera (de pgx,
//     de red…)? Ese caso será un 500 con mensaje genérico: NUNCA se debe
//     filtrar el texto interno al cliente.

// ---------------------------------------------------------------------------
// ⚠️ TRAMPA (de la guía, M02): un nil de tipo concreto dentro de una
// interfaz NO es nil.
//
//	func buscar() error {
//		var e *DomainError // nil
//		return e           // ¡devuelve una interfaz NO nil!
//	}
//	buscar() != nil // true
//
// Por eso las funciones devuelven `error` (la interfaz) y escriben
// `return nil` literal, nunca una variable de tipo concreto que "vale nil".
// Para el PR: explica con TUS palabras por qué pasa esto (pista: una
// interfaz guarda dos cosas, el TIPO y el VALOR).
// ---------------------------------------------------------------------------
