package users

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"

	"github.com/1franky/nexora-api-go/internal/platform/apperr"
)

// [Esqueleto M03-T03] TODO(tú) 3 · Reloj inyectable.
//   Hoy Create llama a time.Now() directo: la prueba no controla la hora, y en
//   macOS (resolución de µs) la mutación "quitar Truncate" sobrevive.
//   - Agrega un campo a userService con el tipo de time.Now: func() time.Time.
//   - En RegisterUser (users.go) pásale time.Now (la función, SIN paréntesis).
//   - En la prueba, una función que devuelva una hora FIJA con nanosegundos,
//     p. ej. time.Date(2026, 12, 17, 10, 0, 0, 123456789, time.UTC), y verifica
//     que CreatedAt quedó en ...123456000 (µs).
//   - ¿Qué pasa si alguien arma userService{} sin el campo y llama a Create?
//     (valor cero de una func). Decide: ¿lo documentas, o un constructor
//     newUserService(...) que lo exija?
//   📚 Es el mismo patrón que docs/ANALISIS-API-KOTLIN.md pide para "hoy" en
//   America/Mexico_City: lo vas a reusar en cuotas y recordatorios.

type userService struct {
	repository userRepository
}

func (s *userService) Create(ctx context.Context, req RegisterUserRequest) (user, error) {
	req.Email = strings.ToLower(strings.TrimSpace(req.Email))
	ahora := time.Now().UTC().Truncate(time.Microsecond)
	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if errors.Is(err, bcrypt.ErrPasswordTooLong) {
		return user{}, apperr.BusinessRule("La contraseña es demasiado larga.")
	}
	if err != nil {
		return user{}, fmt.Errorf("bcrypt hash: %w", err)
	}

	u := user{
		ID:           uuid.New(),
		Email:        req.Email,
		PasswordHash: string(hash),
		DisplayName:  strings.TrimSpace(req.DisplayName),
		Status:       "ACTIVE",
		CreatedAt:    ahora,
		UpdatedAt:    ahora,
	}
	if err := s.repository.Save(ctx, u); err != nil {
		return user{}, err
	}
	return u, nil
}
