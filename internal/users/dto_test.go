package users

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/1franky/nexora-api-go/internal/platform/validate"
)

func TestRegisterUserRequest_Validate(t *testing.T) {
	tests := []struct {
		name           string
		request        RegisterUserRequest
		expectedErrors []validate.FieldError
	}{
		{
			name: "request valido",
			request: RegisterUserRequest{
				Email:       "ana@example.com",
				Password:    "password123",
				DisplayName: "Ana",
			},
			expectedErrors: nil,
		},
		{
			name: "sin email",
			request: RegisterUserRequest{
				Password:    "password123",
				DisplayName: "Ana",
			},
			expectedErrors: []validate.FieldError{
				{Field: "email", Message: "El email es obligatorio."},
			},
		},
		{
			name: "email invalido",
			request: RegisterUserRequest{
				Email:       "invalid-email",
				Password:    "password123",
				DisplayName: "Ana",
			},
			expectedErrors: []validate.FieldError{
				{Field: "email", Message: "El email no es válido."},
			},
		},
		{
			name: "password exactamente 72 bytes",
			request: RegisterUserRequest{
				Email:       "user@example.com",
				Password:    strings.Repeat("a", 72),
				DisplayName: "User",
			},
			expectedErrors: nil,
		},
		{
			name: "sin password",
			request: RegisterUserRequest{
				Email:       "ana@example.com",
				DisplayName: "Ana",
			},
			expectedErrors: []validate.FieldError{
				{Field: "password", Message: "La contraseña es obligatoria."},
				{Field: "password", Message: "La contraseña debe tener al menos 8 caracteres."},
			},
		},
		{
			name: "password corto",
			request: RegisterUserRequest{
				Email:       "ana@example.com",
				Password:    "corto",
				DisplayName: "Ana",
			},
			expectedErrors: []validate.FieldError{
				{Field: "password", Message: "La contraseña debe tener al menos 8 caracteres."},
			},
		},
		{
			name: "password mas de 72 bytes",
			request: RegisterUserRequest{
				Email:       "ana@example.com",
				Password:    strings.Repeat("a", 73),
				DisplayName: "Ana",
			},
			expectedErrors: []validate.FieldError{
				{Field: "password", Message: "La contraseña es demasiado larga."},
			},
		},
		{
			name: "sin display name",
			request: RegisterUserRequest{
				Email:    "ana@example.com",
				Password: "password123",
			},
			expectedErrors: []validate.FieldError{
				{Field: "displayName", Message: "El nombre es obligatorio."},
			},
		},
		{
			name:    "todo vacio",
			request: RegisterUserRequest{},
			expectedErrors: []validate.FieldError{
				{Field: "email", Message: "El email es obligatorio."},
				{Field: "password", Message: "La contraseña es obligatoria."},
				{Field: "password", Message: "La contraseña debe tener al menos 8 caracteres."},
				{Field: "displayName", Message: "El nombre es obligatorio."},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.request.Validate()

			if len(tt.expectedErrors) == 0 {
				if err != nil {
					t.Fatalf("Validate() error = %v, want nil", err)
				}
				return
			}
			ve, ok := errors.AsType[*validate.ValidationError](err)
			if !ok {
				t.Fatalf("Validate() error = %T, want *validate.ValidationError", err)
			}
			if !slices.Equal(ve.FieldErrors, tt.expectedErrors) {
				t.Errorf("FieldErrors = %+v, want %+v", ve.FieldErrors, tt.expectedErrors)

			}
		})
	}
}
