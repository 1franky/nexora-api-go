// Package httpx reúne las piezas HTTP que usarán todos los handlers:
// escribir JSON y traducir errores a la respuesta ApiError de nexora-api.
//
// [Esqueleto M02-T02] Completa los TODO(tú) y borra estas dos líneas.
package httpx

// ---------------------------------------------------------------------------
// Referencia Kotlin: common/web/ApiError.kt + GlobalExceptionHandler.kt
// ---------------------------------------------------------------------------
//
//	data class ApiError(
//	    val timestamp: Instant = Instant.now(),
//	    val status: Int,
//	    val error: String,          // reason phrase: "Not Found", "Bad Request"…
//	    val message: String?,
//	    val path: String,           // request.requestURI → la ruta SIN query string
//	    val fieldErrors: List<FieldError> = emptyList(),
//	)
//	data class FieldError(val field: String, val message: String?)
//
// Ejemplo real (docs/ANALISIS-API-KOTLIN.md §4):
//
//	{"timestamp":"2026-12-04T00:17:44.164Z","status":404,"error":"Not Found",
//	 "message":"Cuenta no encontrada.","path":"/api/v1/accounts/…","fieldErrors":[]}
//
// Mapeo (GlobalExceptionHandler.kt), ya lo tienes en apperr:
//
//	ErrNotFound → 404 · ErrBusinessRule → 400 · ErrForbidden → 403
//	ErrConflict → 409 · ErrUnauthorized → 401
//
// Kotlin NO tiene handler para errores desconocidos (cae en el /error de
// Spring). Aquí la tarea pide algo mejor: 500 + mensaje GENÉRICO en español
// + log del error real. Decide el texto y documéntalo.

// TODO(tú) 1 · Los tipos ApiError y FieldError.
//   - Tags json con los nombres EXACTOS y en el MISMO ORDEN que Kotlin.
//   - timestamp: time.Time. encoding/json lo serializa como RFC 3339, pero
//     con la zona LOCAL si no lo conviertes: Kotlin siempre manda UTC ("Z").
//     ¿Dónde haces el .UTC()?
//   - message: en Kotlin es `String?`. ¿string o *string? (¿hay algún caso
//     tuyo en que salga null? si no lo hay, no compliques).
//   - fieldErrors: debe salir `[]`, NUNCA `null`. 📚 Un slice nil se
//     serializa como null; uno vacío (`[]FieldError{}`) como []. Este es el
//     criterio de aceptación más fácil de romper sin darse cuenta.

// TODO(tú) 2 · WriteJSON(w http.ResponseWriter, status int, v any).
//   - Ya lo hiciste en health: Content-Type → WriteHeader → Encode.
//   - Ahora es la versión REUTILIZABLE: el handler de health debería usarla
//     (refactor opcional en este mismo PR, es parte de "plataforma").
//   - ¿Qué haces si Encode falla? (ya no puedes cambiar el status).

// TODO(tú) 3 · WriteError(w http.ResponseWriter, r *http.Request, err error).
//   - Elige el status con errors.Is contra los centinelas de apperr (un
//     switch sin expresión, como en config).
//   - El message sale de apperr.Message(err).
//   - Error desconocido (ni un DomainError) → 500, mensaje genérico, y
//     slog.Error con el error REAL (y el path). Al cliente, nunca err.Error().
//   - error = http.StatusText(status). path = r.URL.Path.
//   - Reutiliza WriteJSON.
//
// 📚 Pregunta de diseño para el PR: el status 404/400/… ¿debería vivir en
// apperr (junto al centinela) o aquí en httpx? Piensa en quién importa a
// quién: ¿un servicio de dominio debería saber de HTTP?

// ⚠️ OJO, no es parte de esta tarea: el 401 que manda Spring Security cuando
// falta el token va SIN cuerpo y con header WWW-Authenticate. Eso lo harás en
// el middleware de auth (M04). Aquí el 401 es el de UnauthorizedException
// (login con credenciales malas), y ese SÍ lleva ApiError.
