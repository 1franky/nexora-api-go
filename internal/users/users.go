// Package users registra usuarios: POST /api/v1/users.
package users

import "net/http"

// RegisterUser registra POST /api/v1/users en mux.
func RegisterUser(mux *http.ServeMux, db Database) {
	svc := &userService{repository: &pgUserRepository{db: db}}
	mux.HandleFunc("POST /api/v1/users", handleRegister(svc))
}
