// Package apperr define los errores de dominio del API: el equivalente en Go
// de las excepciones de common/domain/DomainExceptions.kt en nexora-api.
package apperr

import (
	"errors"
	"fmt"
)

var (
	// ErrNotFound indica que el recurso solicitado no existe.
	ErrNotFound = errors.New("not found")
	// ErrBusinessRule indica una violación de regla de negocio.
	ErrBusinessRule = errors.New("business rule violation")
	// ErrForbidden indica que el usuario no tiene permisos para la acción.
	ErrForbidden = errors.New("forbidden")
	// ErrConflict indica un conflicto con el estado actual o duplicidad.
	ErrConflict = errors.New("conflict")
	// ErrUnauthorized indica falta o invalidez de autenticación.
	ErrUnauthorized = errors.New("unauthorized")
)

// DomainError es un error de dominio: una clase (Kind) y un mensaje para el cliente.
type DomainError struct {
	Kind    error  // uno de los centinelas de arriba
	Message string // el texto para el cliente, igual que en Kotlin
}

func (d *DomainError) Error() string {
	switch {
	case d == nil:
		return "<nil>"

	case d.Kind != nil && d.Message != "":
		return d.Kind.Error() + ": " + d.Message

	case d.Message != "":
		return d.Message

	case d.Kind != nil:
		return d.Kind.Error()

	default:
		return "domain error"
	}
}

func (d *DomainError) Unwrap() error {
	if d == nil {
		return nil
	}
	return d.Kind
}

// NotFound crea un error de dominio 404 con el mensaje dado.
func NotFound(message string) error {
	return &DomainError{
		Kind:    ErrNotFound,
		Message: message,
	}
}

// NotFoundf crea un error de dominio 404 con el mensaje formateado.
func NotFoundf(format string, args ...any) error {
	return NotFound(fmt.Sprintf(format, args...))
}

// BusinessRule crea un error de dominio 422 con el mensaje dado.
func BusinessRule(message string) error {
	return &DomainError{
		Kind:    ErrBusinessRule,
		Message: message,
	}
}

// BusinessRulef crea un error de dominio 422 con el mensaje formateado.
func BusinessRulef(format string, args ...any) error {
	return BusinessRule(fmt.Sprintf(format, args...))
}

// Forbidden crea un error de dominio 403 con el mensaje dado.
func Forbidden(message string) error {
	return &DomainError{
		Kind:    ErrForbidden,
		Message: message,
	}
}

// Forbiddenf crea un error de dominio 403 con el mensaje formateado.
func Forbiddenf(format string, args ...any) error {
	return Forbidden(fmt.Sprintf(format, args...))
}

// Conflict crea un error de dominio 409 con el mensaje dado.
func Conflict(message string) error {
	return &DomainError{
		Kind:    ErrConflict,
		Message: message,
	}
}

// Conflictf crea un error de dominio 409 con el mensaje formateado.
func Conflictf(format string, args ...any) error {
	return Conflict(fmt.Sprintf(format, args...))
}

// Unauthorized crea un error de dominio 401 con el mensaje dado.
func Unauthorized(message string) error {
	return &DomainError{
		Kind:    ErrUnauthorized,
		Message: message,
	}
}

// Unauthorizedf crea un error de dominio 401 con el mensaje formateado.
func Unauthorizedf(format string, args ...any) error {
	return Unauthorized(fmt.Sprintf(format, args...))
}

// Message devuelve ("", false) cuando err no contiene un *DomainError (por ejemplo, si es un error de base de datos, red o nil).
func Message(err error) (string, bool) {
	var target *DomainError
	if !errors.As(err, &target) || target == nil {
		return "", false
	}
	return target.Message, true
}
