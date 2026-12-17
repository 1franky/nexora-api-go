package users

import (
	"time"

	"github.com/1franky/nexora-api-go/internal/platform/validate"
)

// RegisterUserRequest DTO para registrar un usuario
type RegisterUserRequest struct {
	Email       string `json:"email"`
	Password    string `json:"password"`
	DisplayName string `json:"displayName"`
}

// UserResponse DTO que representa el json de salida
type UserResponse struct {
	ID          string    `json:"id"`
	Email       string    `json:"email"`
	DisplayName string    `json:"displayName"`
	CreatedAt   time.Time `json:"createdAt"`
}

// Validate aplica las mismas reglas que las anotaciones de Kotlin
// y devuelve un *validate.ValidationError con todos los errores.
func (r RegisterUserRequest) Validate() error {
	var v validate.Validator

	v.Required("email", r.Email, "El email es obligatorio.")
	v.Email("email", r.Email, "El email no es válido.")

	v.Required("password", r.Password, "La contraseña es obligatoria.")
	v.MinLen("password", r.Password, 8, "La contraseña debe tener al menos 8 caracteres.")
	v.Check(len(r.Password) <= 72, "password", "La contraseña es demasiado larga.")

	v.Required("displayName", r.DisplayName, "El nombre es obligatorio.")

	return v.Err()
}
