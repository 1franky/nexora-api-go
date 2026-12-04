package health

import (
	"testing"
)

// [Esqueleto M01-T02] Prueba en tabla del endpoint de health.
//
// Idea: arma un mux nuevo, llama a Register y hazle peticiones FALSAS con
// net/http/httptest, sin abrir ningún puerto:
//
//	req := httptest.NewRequest(método, ruta, nil)
//	rec := httptest.NewRecorder()   // un ResponseWriter que guarda todo
//	mux.ServeHTTP(rec, req)
//	// rec.Code, rec.Body.String(), rec.Header().Get("...")
//
// Casos mínimos (criterios de aceptación):
//   - GET  /actuator/health → 200 y el cuerpo exacto.
//   - POST /actuator/health → 405 (y revisa el header Allow: ¿qué trae?).
//
// Casos que te sugiero agregar:
//   - Content-Type de la respuesta.
//   - Una ruta que no existe → ¿qué código da el mux?
//
// Ojo con el cuerpo: json.Encoder agrega un "\n" al final. Decide si comparas
// el texto exacto o si lo decodificas y comparas el struct. Hay argumentos a
// favor de ambos (¿qué protege mejor la PARIDAD con Kotlin?).
//
// Antes de abrir el PR: rompe el código a propósito (cambia "UP", quita el
// método del patrón, cambia el orden de los campos) y confirma que alguna
// fila falla.
func TestHealth(t *testing.T) {
	t.Skip("TODO(tú): implementa la prueba y borra este t.Skip")
}
