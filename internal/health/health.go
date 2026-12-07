// Package health expone GET /actuator/health con la misma respuesta que
// Spring Boot Actuator en nexora-api.
//
// [Esqueleto M01-T02] Completa los TODO(tú). Este archivo compila tal cual,
// pero todavía no hace nada.
package health

import (
	"encoding/json"
	"log/slog"
	"net/http"
)

type response struct {
	Groups []string `json:"groups"`
	Status string   `json:"status"`
}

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
