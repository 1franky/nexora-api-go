package users

import (
	"context"
	"net/http"

	"github.com/1franky/nexora-api-go/internal/platform/httpx"
)

type userCreator interface {
	Create(
		ctx context.Context,
		req RegisterUserRequest,
	) (user, error)
}

func handleRegister(svc userCreator) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req RegisterUserRequest

		if err := httpx.DecodeJSON(w, r, &req); err != nil {
			httpx.WriteError(w, r, err)
			return
		}

		if err := req.Validate(); err != nil {
			httpx.WriteError(w, r, err)
			return
		}

		userCreated, err := svc.Create(r.Context(), req)
		if err != nil {
			httpx.WriteError(w, r, err)
			return
		}

		payload := UserResponse{
			ID:          userCreated.ID.String(),
			Email:       userCreated.Email,
			DisplayName: userCreated.DisplayName,
			CreatedAt:   userCreated.CreatedAt,
		}

		httpx.WriteJSON(w, http.StatusCreated, payload)
	}
}
