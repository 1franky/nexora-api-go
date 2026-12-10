package httpx

import "testing"

// [Esqueleto M02-T05] Borra los t.Skip al empezar.
//
// TestChain — el orden: cada middleware de prueba agrega su nombre a un
//   []string antes y después de llamar a next. Con Chain(h, A, B) la traza
//   esperada es exacta: [A-antes B-antes h B-después A-después].
//   Caso borde: Chain(h) sin middlewares devuelve h tal cual.
//
// TestStatusRecorder — tabla: WriteHeader(201) → 201; solo Write → 200;
//   WriteHeader(404) y luego Write → 404. Comprueba también que
//   http.NewResponseController(rec).Flush() no falle (gracias a Unwrap).
//
// TestLogging — el logger escribe a un bytes.Buffer (slog.NewJSONHandler y
//   decodifica la línea: así compruebas campos y no texto suelto).
//   Comprueba method, path, status, que duration exista y el nivel
//   (INFO para 200/404, ERROR para 500). Fila extra: un request con
//   "Authorization: Bearer secreto" → "secreto" NO aparece en el log.
//
// TestRecover —
//   - handler que hace panic("boom") → 500, APIError con mensaje genérico,
//     "boom" NO está en el cuerpo pero SÍ en el log.
//   - handler que hace panic(http.ErrAbortHandler) → el panic se propaga
//     (pista: defer + recover() dentro de la prueba para atraparlo).
//   - handler normal → sin cambios y sin log de panic.
//
// TestServerSurvivesPanic (criterio de aceptación) — httptest.NewServer con
//   la cadena completa y un mux con /panic y /ok: GET /panic → 500, y después
//   GET /ok → 200 en el MISMO servidor. Usa http.NewRequestWithContext
//   (noctx) y cierra los bodies.
//
// Mutaciones que deben morir:
//   - Chain que aplica los middlewares en el orden inverso
//   - statusRecorder sin el 200 por defecto
//   - Recover que atrapa también ErrAbortHandler
//   - Recover que pone fmt.Sprint(rec) en el mensaje al cliente
//   - Logging con nivel Info para los 500

func TestChain(t *testing.T)               { t.Skip("TODO(tú)") }
func TestStatusRecorder(t *testing.T)      { t.Skip("TODO(tú)") }
func TestLogging(t *testing.T)             { t.Skip("TODO(tú)") }
func TestRecover(t *testing.T)             { t.Skip("TODO(tú)") }
func TestServerSurvivesPanic(t *testing.T) { t.Skip("TODO(tú)") }
