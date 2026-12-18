// Package users registra usuarios: POST /api/v1/users.
package users

import (
	"net/http"
	"time"
)

// RegisterUser registra POST /api/v1/users en mux.
func RegisterUser(mux *http.ServeMux, db Database) {
	svc := newUserService(&pgUserRepository{db: db}, time.Now)
	mux.HandleFunc("POST /api/v1/users", handleRegister(svc))
}
