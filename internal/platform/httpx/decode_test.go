package httpx

import "testing"

// [Esqueleto M02-T03] Prueba en tabla de DecodeJSON. Borra los t.Skip al empezar.
//
// Usa un tipo destino pequeño, por ejemplo:
//   type sampleRequest struct {
//       Name   string `json:"name"`
//       Amount int    `json:"amount"`
//   }
//
// Filas mínimas (cada una: body, ¿error?, y si hay error, el mensaje esperado):
//   - JSON válido               → sin error y dst con los valores.
//   - cuerpo vacío ("")         → error, mensaje de cuerpo vacío.
//   - mal formado (`{"name":`)  → error de JSON inválido (ojo: es io.ErrUnexpectedEOF).
//   - sintaxis (`{"name" "x"}`) → error de JSON inválido (*json.SyntaxError).
//   - tipo incorrecto (`{"amount":"diez"}`) → mensaje que nombra "amount".
//   - campo desconocido (`{"name":"a","extra":1}`) → mensaje que nombra "extra".
//   - dos objetos (`{}{}`) y basura al final (`{} x`) → error.
//   - cuerpo > 1 MB             → error de tamaño. Pista: strings.Repeat para
//                                 armar un JSON válido de 1 MB + 1 byte, así
//                                 pruebas el LÍMITE y no un error de sintaxis.
//   - justo en 1 MB             → ¿pasa? (caso borde del límite).
//
// Qué comprobar en cada fila de error:
//   - errors.Is(err, apperr.ErrBusinessRule) → para que WriteError dé 400.
//   - apperr.Message(err) == mensaje esperado (exacto, en español).
//   - El mensaje NO contiene "json:" (no se filtra el texto interno de Go).
//
// Una prueba extra de integración ligera: DecodeJSON + WriteError con
// httptest.NewRecorder, para ver el 400 con APIError completo (una fila basta).
//
// Mutaciones que tus pruebas deben matar:
//   - quitar DisallowUnknownFields
//   - quitar el segundo Decode (el de io.EOF)
//   - cambiar el límite a 1 << 21
//   - devolver err.Error() tal cual en lugar del mensaje en español

func TestDecodeJSON(t *testing.T) {
	t.Skip("TODO(tú): prueba en tabla de DecodeJSON")
}

func TestDecodeJSON_WriteError(t *testing.T) {
	t.Skip("TODO(tú): DecodeJSON + WriteError → 400 con APIError")
}
