package users

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
)

type fakeUserCreator struct {
	createdUser user
	createErr   error
	calls       int
	receivedReq RegisterUserRequest
}

func (f *fakeUserCreator) Create(
	_ context.Context,
	req RegisterUserRequest,
) (user, error) {
	f.calls++
	f.receivedReq = req

	return f.createdUser, f.createErr
}

func TestHandleRegister(t *testing.T) {
	tests := []struct {
		name       string
		body       string
		createErr  error
		wantStatus int
		wantCalls  int
	}{
		{
			name:       "JSON invalido",
			body:       `{invalido}`,
			wantStatus: http.StatusBadRequest,
			wantCalls:  0,
		},
		{
			name:       "request vacio",
			body:       `{}`,
			wantStatus: http.StatusBadRequest,
			wantCalls:  0,
		},
		{
			name: "email invalido",
			body: `{
                "email":"invalido",
                "password":"password123",
                "displayName":"Ana"
            }`,
			wantStatus: http.StatusBadRequest,
			wantCalls:  0,
		},
		{
			name: "registro exitoso",
			body: `{
                "email":"ana@example.com",
                "password":"password123",
                "displayName":"Ana"
            }`,
			wantStatus: http.StatusCreated,
			wantCalls:  1,
		},
		{
			name: "service error",
			body: `{
                "email":"ana@example.com",
                "password":"password123",
                "displayName":"Ana"
            }`,
			createErr:  errors.New("database error"),
			wantStatus: http.StatusInternalServerError,
			wantCalls:  1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			creator := &fakeUserCreator{
				createdUser: user{
					ID:           uuid.New(),
					Email:        "ana@example.com",
					DisplayName:  "Ana",
					CreatedAt:    time.Now().UTC(),
					PasswordHash: "secret-hash",
				},
				createErr: tt.createErr,
			}

			handler := handleRegister(creator)

			req := httptest.NewRequestWithContext(
				context.Background(),
				http.MethodPost,
				"/api/v1/users",
				strings.NewReader(tt.body),
			)

			rec := httptest.NewRecorder()

			handler.ServeHTTP(rec, req)

			if rec.Code != tt.wantStatus {
				t.Fatalf(
					"status = %d, want %d. Body: %s",
					rec.Code,
					tt.wantStatus,
					rec.Body.String(),
				)
			}

			if creator.calls != tt.wantCalls {
				t.Errorf(
					"Create() calls = %d, want %d",
					creator.calls,
					tt.wantCalls,
				)
			}

			if tt.wantStatus == http.StatusCreated {
				body := rec.Body.String()

				if !strings.Contains(body, `"id"`) {
					t.Error("response must contain id")
				}

				if strings.Contains(body, "secret-hash") {
					t.Error("response must not expose password hash")
				}

				if !strings.Contains(body, `"email":"ana@example.com"`) {
					t.Error("response must contain email")
				}
			}
		})
	}
}
