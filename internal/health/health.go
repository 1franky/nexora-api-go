// Package health expone GET /actuator/health con la misma respuesta que
// Spring Boot Actuator en nexora-api.
package health

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"time"
)

// Database es lo único que health necesita de la base: poder hacerle ping.
// *pgxpool.Pool la cumple sin declararlo (las interfaces en Go son implícitas).
//
// [Asistida M03-T01] La interfaz la declara health, que es quien la USA: así
// health no importa pgxpool y en las pruebas basta un doble de un método.
type Database interface {
	Ping(ctx context.Context) error
}

type response struct {
	Groups []string `json:"groups"`
	Status string   `json:"status"`
}

// pingTimeout acota el ping: un health que tarda lo que tarde la BD no sirve
// para que un balanceador decida rápido.
const pingTimeout = 2 * time.Second

// Register añade al mux la ruta GET /actuator/health: UP (200) si la BD
// responde al ping, DOWN (503) si no, como Spring Actuator.
func Register(mux *http.ServeMux, db Database) {
	mux.HandleFunc("GET /actuator/health", handleHealth(db))
}

func handleHealth(db Database) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		payload := response{
			Groups: []string{"liveness", "readiness"},
			Status: "UP",
		}

		statusCode := http.StatusOK

		// Comprobar disponibilidad de PostgreSQL.
		ctx, cancel := context.WithTimeout(r.Context(), pingTimeout)
		defer cancel()

		if err := db.Ping(ctx); err != nil {
			payload.Status = "DOWN"
			statusCode = http.StatusServiceUnavailable

			slog.Warn("database health check failed", "error", err)
		}

		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(statusCode)

		if err := json.NewEncoder(w).Encode(payload); err != nil {
			slog.Error("failed to encode health response", "error", err)
		}
	}
}
