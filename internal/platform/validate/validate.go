// Package validate acumula errores de validación por campo, con los mismos
// mensajes en español que usa nexora-api (Kotlin / Bean Validation).
//
// [Esqueleto M02-T04] Completa los TODO(tú) y borra este bloque de pistas al terminar.
//
// ── Cómo se usará desde un handler (M03 en adelante) ──
//
//	var v validate.Validator
//	v.Required("email", req.Email, "El email es obligatorio.")
//	v.Email("email", req.Email, "El email no es válido.")
//	v.MinLen("password", req.Password, 8, "La contraseña debe tener al menos 8 caracteres.")
//	if err := v.Err(); err != nil {
//	    httpx.WriteError(w, r, err) // → 400 + fieldErrors
//	    return
//	}
//
// El mensaje lo pasa quien llama: en Kotlin cada campo trae el suyo
// (búscalos con `grep -rn 'message = ' ../nexora-api/src/main --include='*Dtos.kt'`).
//
// ── Reglas de Bean Validation que hay que copiar (TRAMPAS de paridad) ──
//   - @NotBlank: falla con "", y también con "   " (solo espacios).
//   - @Email:    "" se considera VÁLIDO. Con email "" Kotlin devuelve UN solo
//     error ("El email es obligatorio."), no dos.
//   - @Pattern:  "" NO se salta: se evalúa contra la regex. Con currency ""
//     Kotlin devuelve DOS errores (obligatoria + ISO 4217).
//   - @Size(min=8): "" tiene largo 0 → falla. Con password "" salen DOS errores.
//     Y cuenta CARACTERES, no bytes: "contraseñ" son 9, no 10.
//     (pista: unicode/utf8).
//   - @DecimalMin("0.0", inclusive=false) = "mayor a cero" (Positive);
//     @DecimalMin("0.0") = "no negativo" (NonNegative). 0 pasa en uno y falla en el otro.
//   - Varias reglas sobre el mismo campo se evalúan TODAS (no se detiene en la
//     primera), así que un campo puede aparecer varias veces en fieldErrors.
//   - Spring no garantiza el orden de fieldErrors. Aquí conserva el orden en que
//     se llamaron las reglas (es determinista y fácil de probar).
//
// TODO(tú) 1 · El tipo FieldError (field, message) y el acumulador Validator.
// ¿El valor cero de Validator sirve sin constructor (como bytes.Buffer o
// sync.Mutex)? Intenta que `var v validate.Validator` funcione.
// Decisión de diseño para el PR: httpx ya tiene un FieldError. ¿Qué paquete
// importa a cuál? Un paquete de validación no debería saber de HTTP.
//
// TODO(tú) 2 · Los helpers. Cada uno recibe (field, valor, [parámetro], message)
// y agrega un error si la regla falla:
//   - Required(field, s, msg): @NotBlank (pista: strings.TrimSpace).
//   - Email(field, s, msg): @Email, "" pasa. Ojo: mail.ParseAddress acepta
//     "Ana <ana@x.com>". ¿Lo quieres?
//   - MinLen / MaxLen(field, s, n, msg): @Size, en caracteres.
//   - Pattern(field, s, re, msg): @Pattern. Recibe un *regexp.Regexp ya
//     compilado; compilar la regex en cada request es caro (usa
//     regexp.MustCompile en una var de paquete).
//   - OneOf(field, s, allowed, msg): enums (tipo de cuenta, frecuencia…).
//   - Positive / NonNegative(field, n, msg): @DecimalMin. Hazlos genéricos
//     para enteros y flotantes. ¿Qué restricción de tipo usas? (paquete cmp).
//     El dinero (decimal, M06) es un struct y no cumplirá esa restricción:
//     tendrá su propia comparación. Para eso existe el punto siguiente.
//   - Range(field, n, min, max, msg): @Min/@Max ("El mes debe estar entre 1 y 12.").
//   - Check(ok, field, msg): la regla genérica "si ok es false, agrega el error".
//     Sirve para cualquier condición que no tenga helper.
//
// Pregunta para el PR: desde Go 1.27 un método puede tener parámetros de tipo
// (func (v *Validator) Positive[T …](…)); antes había que usar una función
// libre + Check. ¿Cuál elegiste y por qué? (Si buscas ejemplos en internet,
// casi todos son anteriores a 1.27 y dirán que no se puede.)
//
// TODO(tú) 3 · Err() error: nil si no hubo errores; si hubo, un error que lleve
// la lista. Cuidado con la trampa del nil tipado de M02-T01: devolver un
// *ValidationError nil como `error` NO es nil.
//
// TODO(tú) 4 · En httpx.WriteError: si el error es de validación (errors.As),
// responde 400, message "La solicitud contiene datos inválidos." y fieldErrors
// con la lista. Va antes del 500. Es el único caso en que fieldErrors no es [].
package validate
