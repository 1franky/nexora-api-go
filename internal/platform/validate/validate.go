// Package validate acumula errores de validación por campo, con los mismos
// mensajes en español que usa nexora-api (Kotlin / Bean Validation).
package validate

import (
	"net/mail"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"
)

// FieldError representa un error de validación de un campo.
// No depende de ningún paquete HTTP.
type FieldError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

// ValidationError contiene todos los errores acumulados.
type ValidationError struct {
	FieldErrors []FieldError
}

func (e *ValidationError) Error() string {
	return "la solicitud contiene datos inválidos"
}

// Validator acumula errores de validación.
// Su valor cero está listo para utilizarse.
type Validator struct {
	errors []FieldError
}

// Check agrega un error cuando la condición no se cumple.
func (v *Validator) Check(ok bool, field, message string) {
	if !ok {
		v.errors = append(v.errors, FieldError{
			Field:   field,
			Message: message,
		})
	}
}

// Required implementa el comportamiento de @NotBlank.
func (v *Validator) Required(field, value, message string) {
	v.Check(strings.TrimSpace(value) != "", field, message)
}

// Email implementa una validación básica equivalente a @Email.
// Una cadena vacía se considera válida.
func (v *Validator) Email(field, value, message string) {
	if value == "" {
		return
	}

	address, err := mail.ParseAddress(value)

	v.Check(
		err == nil && address.Address == value && strings.Contains(value, "@"),
		field,
		message,
	)
}

// MinLen implementa @Size(min=N).
// Cuenta caracteres Unicode, no bytes.
func (v *Validator) MinLen(field, value string, minLen int, message string) {
	v.Check(utf8.RuneCountInString(value) >= minLen, field, message)
}

// MaxLen implementa @Size(max=N).
// Cuenta caracteres Unicode, no bytes.
func (v *Validator) MaxLen(field, value string, maxLen int, message string) {
	v.Check(utf8.RuneCountInString(value) <= maxLen, field, message)
}

// MustPattern compila expr para usarla con Pattern. Como @Pattern de Java
// (que usa matches()), TODO el valor debe coincidir: la expresión se envuelve
// en ^(?:…)$. Llámala una sola vez, en una var de paquete, nunca por request:
//
//	var currencyRe = validate.MustPattern(`[A-Z]{3}`)
//
// Envolver (en vez de buscar una coincidencia y comparar posiciones) también
// es correcto con alternancias: `a|ab` acepta "ab", porque el ^…$ obliga al
// motor a probar la rama que llega hasta el final.
func MustPattern(expr string) *regexp.Regexp {
	return regexp.MustCompile(`^(?:` + expr + `)$`)
}

// Pattern implementa @Pattern. re debe venir de MustPattern.
// Una cadena vacía también se evalúa contra la expresión regular.
func (v *Validator) Pattern(field, value string, re *regexp.Regexp, message string) {
	v.Check(re.MatchString(value), field, message)
}

// OneOf comprueba que un valor pertenezca a una lista permitida.
func (v *Validator) OneOf(field, value string, allowed []string, message string) {
	v.Check(slices.Contains(allowed, value), field, message)
}

// Numeric representa los tipos numéricos admitidos por los validadores.
type Numeric interface {
	~int | ~int8 | ~int16 | ~int32 | ~int64 |
		~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64 | ~uintptr |
		~float32 | ~float64
}

// Positive implementa @DecimalMin("0.0", inclusive=false): value > 0.
func Positive[T Numeric](v *Validator, field string, value T, message string) {
	v.Check(value > 0, field, message)
}

// NonNegative implementa @DecimalMin("0.0"): value >= 0.
func NonNegative[T Numeric](v *Validator, field string, value T, message string) {
	v.Check(value >= 0, field, message)
}

// Range implementa @Min/@Max: minValue <= value <= maxValue (ambos incluidos).
func Range[T Numeric](v *Validator, field string, value, minValue, maxValue T, message string) {
	v.Check(value >= minValue && value <= maxValue, field, message)
}

// Err devuelve nil cuando no existen errores de validacion.
// si existen devuelve un ValidationError.
func (v *Validator) Err() error {
	if len(v.errors) == 0 {
		return nil
	}
	return &ValidationError{
		FieldErrors: append([]FieldError(nil), v.errors...),
	}
}
