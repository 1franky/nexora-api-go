// Package health expone GET /actuator/health con la misma respuesta que
// Spring Boot Actuator en nexora-api.
package health

import (
	"encoding/json"
	"log/slog"
	"net/http"
)

// [Esqueleto M03-T01] Completa los TODO(tú) y borra este bloque de pistas al terminar.
//
// TODO(tú) 4 · Health consulta la BD. Si no responde → 503 con
//   {"groups":["liveness","readiness"],"status":"DOWN"} (Spring Actuator
//   responde 503 cuando el estado es DOWN, con el mismo cuerpo que UP).
//   - Dependencia: health NO debe importar pgxpool. Declara AQUÍ una interfaz
//     mínima con solo el método que necesitas (mira la firma de
//     pgxpool.Pool.Ping). *pgxpool.Pool la cumple sin decir nada: en Go las
//     interfaces se cumplen implícitamente. Esta es la idea central de
//     M03-T03: la interfaz la declara quien la USA.
//   - Register tendrá que recibirla. ¿Cómo pasa del Register al handler? (Una
//     closure, igual que tus middlewares.)
//   - Timeout del ping: el ctx del request vive mientras el cliente espere.
//     Pon un límite corto propio (Spring no lo hace, pero un health que
//     tarda 30 s no sirve para nada).
//   - ¿Registras el error del ping? Sí, sin la URL, y piensa en el nivel: un
//     balanceador llama /health cada pocos segundos.
//   - Las pruebas que ya tienes deben seguir pasando. Necesitarás un doble
//     de la interfaz que devuelva nil o un error (sin BD, sin Docker).
//   - HEAD también debe dar 503 cuando la BD no responde.

type response struct {
	Groups []string `json:"groups"`
	Status string   `json:"status"`
}

// Register añade al mux la ruta GET /actuator/health.
func Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /actuator/health", handleHealth)
}

func handleHealth(w http.ResponseWriter, _ *http.Request) {
	payload := response{
		Groups: []string{"liveness", "readiness"},
		Status: "UP",
	}

	// 1. Headers antes de WriteHeader y antes de escribir el cuerpo.
	w.Header().Set("Content-Type", "application/json; charset=utf-8")

	// 2. Código de estado antes de escribir el cuerpo.
	w.WriteHeader(http.StatusOK)

	// 3. Cuerpo al final; si Encode falla tras WriteHeader, ya no se puede cambiar el status code.
	if err := json.NewEncoder(w).Encode(payload); err != nil {
		slog.Error("failed to encode health response", "error", err)
	}
}
