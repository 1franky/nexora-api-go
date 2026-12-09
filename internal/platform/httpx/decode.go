package httpx

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/1franky/nexora-api-go/internal/platform/apperr"
)

const (
	maxBodyBytes       int64 = 1 << 20
	unknownFieldPrefix       = `json: unknown field "`

	msgBodyTooLarge = "El cuerpo de la solicitud supera el tamaño máximo de 1 MB."
)

// DecodeJSON lee el cuerpo JSON de r (limitado a 1 MB) y lo decodifica en dst.
// Los errores de formato, tamaño o estructura devuelven un error de regla de
// negocio (400 en WriteError); los errores inesperados se devuelven envueltos
// para que WriteError los trate como 500.
func DecodeJSON(w http.ResponseWriter, r *http.Request, dst any) error {
	if r == nil || r.Body == nil {
		return apperr.BusinessRule("El cuerpo de la solicitud está vacío.")
	}

	r.Body = http.MaxBytesReader(w, r.Body, maxBodyBytes)

	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()

	if err := dec.Decode(dst); err != nil {
		return mapDecodeError(err)
	}

	// Evita aceptar cuerpos con múltiples objetos JSON o basura trailing, p.ej.: {"a":1}{"b":2}
	var extra any
	if err := dec.Decode(&extra); !errors.Is(err, io.EOF) {
		// Lo que viene después del primer objeto también cuenta para el límite:
		// si es enorme, el error correcto es el de tamaño, no el de "un solo objeto".
		var maxBytesErr *http.MaxBytesError
		if errors.As(err, &maxBytesErr) {
			return apperr.BusinessRule(msgBodyTooLarge)
		}
		return apperr.BusinessRule("El cuerpo de la solicitud debe contener un solo objeto JSON.")
	}

	return nil
}

func mapDecodeError(err error) error {
	var maxBytesErr *http.MaxBytesError
	if errors.As(err, &maxBytesErr) {
		return apperr.BusinessRule(msgBodyTooLarge)
	}

	var syntaxErr *json.SyntaxError
	if errors.As(err, &syntaxErr) {
		return apperr.BusinessRule("El cuerpo de la solicitud no es un JSON válido.")
	}

	var typeErr *json.UnmarshalTypeError
	if errors.As(err, &typeErr) {
		// Field vacío = el problema es el cuerpo entero (ej. `[1,2]` o `"hola"`
		// donde se esperaba un objeto), no un campo concreto.
		if typeErr.Field == "" {
			return apperr.BusinessRule("El cuerpo de la solicitud debe ser un objeto JSON.")
		}
		return apperr.BusinessRulef("El campo %q tiene un tipo inválido.", typeErr.Field)
	}

	if errors.Is(err, io.EOF) {
		return apperr.BusinessRule("El cuerpo de la solicitud está vacío.")
	}

	if errors.Is(err, io.ErrUnexpectedEOF) {
		return apperr.BusinessRule("El cuerpo de la solicitud no es un JSON válido.")
	}

	if field, ok := extractUnknownField(err.Error()); ok {
		return apperr.BusinessRulef("El campo %q no está permitido.", field)
	}

	return fmt.Errorf("decode json: %w", err)
}

func extractUnknownField(msg string) (string, bool) {
	if !strings.HasPrefix(msg, unknownFieldPrefix) {
		return "", false
	}
	rest := strings.TrimPrefix(msg, unknownFieldPrefix)
	idx := strings.IndexByte(rest, '"')
	if idx < 0 {
		return "", false
	}
	return rest[:idx], true
}
