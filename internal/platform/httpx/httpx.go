// Package httpx reúne las piezas HTTP que usarán todos los handlers:
// escribir JSON y traducir errores a la respuesta APIError de nexora-api.
package httpx

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/1franky/nexora-api-go/internal/platform/apperr"
	"github.com/1franky/nexora-api-go/internal/platform/validate"
)

const genericInternalErrorMessage = "Ocurrió un error interno inesperado."

// FieldError describe un error de validación asociado a un campo específico.
type FieldError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

// APIError representa la respuesta JSON estándar para errores HTTP.
type APIError struct {
	Timestamp   time.Time    `json:"timestamp"`
	Status      int          `json:"status"`
	Error       string       `json:"error"`
	Message     string       `json:"message"`
	Path        string       `json:"path"`
	FieldErrors []FieldError `json:"fieldErrors"`
}

// WriteJSON escribe v como JSON con el código de estado HTTP indicado.
// Si json.NewEncoder(...).Encode(v) falla después de enviar las cabeceras,
// ya no es posible cambiar el código de estado y solo se registra el fallo.
func WriteJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)

	if err := json.NewEncoder(w).Encode(v); err != nil {
		slog.Error("fallo al codificar respuesta JSON", "status", status, "err", err)
	}
}

// WriteError traduce err a una respuesta APIError en JSON según las reglas de dominio
// y el código HTTP correspondiente. Para errores no reconocidos como DomainError,
// responde 500 con un mensaje genérico al cliente y registra el error real en slog.
func WriteError(w http.ResponseWriter, r *http.Request, err error) {
	status, msg, isKnown := resolveError(err)

	// Detectar errores de validación, incluso si están envueltos.
	var validationErr *validate.ValidationError

	if errors.As(err, &validationErr) {
		status = http.StatusBadRequest
		msg = "La solicitud contiene datos inválidos."
		isKnown = true
	}

	if !isKnown {
		slog.Error("error interno no controlado",
			"path", requestPath(r),
			"err", err,
		)
	}

	// Convertir los errores de validate al tipo FieldError de httpx.
	fieldErrors := []FieldError{}
	if validationErr != nil {
		fieldErrors = make([]FieldError, 0, len(validationErr.FieldErrors))
		for _, fieldErr := range validationErr.FieldErrors {
			fieldErrors = append(fieldErrors, FieldError{
				Field:   fieldErr.Field,
				Message: fieldErr.Message,
			})
		}
	}

	writeAPIError(w, r, status, msg, fieldErrors)
}

// [Revisión #11] writeAPIError solo ESCRIBE la respuesta; decidir el status y
// registrar el error es cosa de quien la llama. Se separó de WriteError para
// que Recover pueda responder el 500 sin que WriteError vuelva a registrarlo
// (antes un panic dejaba dos logs de error: el del panic y uno inventado).
func writeAPIError(w http.ResponseWriter, r *http.Request, status int, msg string, fieldErrors []FieldError) {
	WriteJSON(w, status, APIError{
		Timestamp:   time.Now().UTC(),
		Status:      status,
		Error:       http.StatusText(status),
		Message:     msg,
		Path:        requestPath(r),
		FieldErrors: fieldErrors,
	})
}

func requestPath(r *http.Request) string {
	if r == nil || r.URL == nil {
		return ""
	}
	return r.URL.Path
}

func resolveError(err error) (status int, msg string, isKnown bool) {
	if msg, ok := apperr.Message(err); ok {
		switch {
		case errors.Is(err, apperr.ErrNotFound):
			return http.StatusNotFound, msg, true
		case errors.Is(err, apperr.ErrBusinessRule):
			return http.StatusBadRequest, msg, true
		case errors.Is(err, apperr.ErrForbidden):
			return http.StatusForbidden, msg, true
		case errors.Is(err, apperr.ErrConflict):
			return http.StatusConflict, msg, true
		case errors.Is(err, apperr.ErrUnauthorized):
			return http.StatusUnauthorized, msg, true
		}
	}

	return http.StatusInternalServerError, genericInternalErrorMessage, false
}
