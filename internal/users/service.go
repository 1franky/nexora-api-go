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
