package httpx

import (
	"testing"
)

// [Esqueleto M02-T02] Pruebas de WriteJSON y WriteError.
//
// Herramientas: httptest.NewRecorder (ya la conoces) y
// httptest.NewRequestWithContext(t.Context(), …) para tener un *http.Request
// con path (WriteError lo necesita).

// TODO(tú) TestWriteJSON — status, Content-Type y cuerpo de un struct
// sencillo. Incluye un caso con un slice vacío y otro con un slice nil
// para VER la diferencia [] vs null (y documentarla en la prueba).
func TestWriteJSON(t *testing.T) {
	t.Skip("TODO(tú): implementa y borra este t.Skip")
}

// TODO(tú) TestWriteError — prueba EN TABLA (criterio de aceptación):
//
// Filas: una por clase de apperr (5) + un error desconocido (500) + un
// DomainError envuelto 2 veces con %w (debe dar el mismo código).
// Campos sugeridos: name, err, wantStatus, wantError ("Not Found"…),
// wantMessage.
//
// En cada fila decodifica el cuerpo a un ApiError y comprueba:
//   - rec.Code == wantStatus y body.Status == wantStatus
//   - body.Error == wantError
//   - body.Message == wantMessage
//   - body.Path == el path de la petición (usa uno con query string,
//     ej. "/api/v1/accounts/x?page=2": ¿sale con o sin "?page=2"?)
//   - fieldErrors sale [] y NO null. ⚠️ Decodificando a un struct no lo
//     ves (null y [] dan el mismo slice vacío al decodificar). Busca en el
//     TEXTO del cuerpo `"fieldErrors":[]`, o decodifica a map[string]any.
//   - timestamp: no puedes compararlo exacto (cambia). Comprueba que termina
//     en "Z" (UTC) y que está "cerca" de time.Now().
//
// La fila del 500 debe comprobar además que el mensaje NO contiene el texto
// del error interno (ej. errors.New("pgx: password=secreta")).
//
// Mutaciones que debe detectar:
//   - fieldErrors nil (sale null)
//   - timestamp sin .UTC()
//   - BusinessRule mapeado a 422
//   - el 500 usando err.Error() como message
func TestWriteError(t *testing.T) {
	t.Skip("TODO(tú): implementa y borra este t.Skip")
}
