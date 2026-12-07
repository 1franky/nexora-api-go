// Package health expone GET /actuator/health con la misma respuesta que
// Spring Boot Actuator en nexora-api.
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

// Register añade al mux la ruta GET /actuator/health.
//
// [Revisión] revive exige que el comentario EMPIECE con "Register " (el
// nombre seguido de un espacio y texto en la MISMA línea): así go doc lo
// muestra como una frase. Antes tenías "// Register" solo en una línea y el
// resto abajo, por eso seguía fallando. (También corregí "handdler".)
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
