package apperr

import (
	"errors"
	"fmt"
	"testing"
)

func wrapTwice(err error) error {
	wrapped := fmt.Errorf("repo: %w", err)
	return fmt.Errorf("servicio: %w", wrapped)
}

func TestIs(t *testing.T) {
	allKinds := []error{
		ErrNotFound,
		ErrBusinessRule,
		ErrForbidden,
		ErrConflict,
		ErrUnauthorized,
	}

	tests := []struct {
		name    string
		err     error
		want    error
		wantMsg string
	}{
		{
			name:    "NotFound envuelto dos veces",
			err:     wrapTwice(NotFound("Movimiento no encontrado.")),
			want:    ErrNotFound,
			wantMsg: "Movimiento no encontrado.",
		},
		{
			name:    "BusinessRule envuelto dos veces",
			err:     wrapTwice(BusinessRule("Monto inválido.")),
			want:    ErrBusinessRule,
			wantMsg: "Monto inválido.",
		},
		{
			name:    "Forbidden envuelto dos veces",
			err:     wrapTwice(Forbidden("Sin permisos.")),
			want:    ErrForbidden,
			wantMsg: "Sin permisos.",
		},
		{
			name:    "Conflict envuelto dos veces",
			err:     wrapTwice(Conflict("Registro duplicado.")),
			want:    ErrConflict,
			wantMsg: "Registro duplicado.",
		},
		{
			name:    "Unauthorized envuelto dos veces",
			err:     wrapTwice(Unauthorized("Credenciales inválidas.")),
			want:    ErrUnauthorized,
			wantMsg: "Credenciales inválidas.",
		},
		// formateados
		{
			name:    "NotFound envuelto dos veces formateado",
			err:     wrapTwice(NotFoundf("Movimiento no encontrado. %s", "test")),
			want:    ErrNotFound,
			wantMsg: "Movimiento no encontrado. test",
		},
		{
			name:    "BusinessRule envuelto dos veces formateado",
			err:     wrapTwice(BusinessRulef("Monto inválido. %d", 15)),
			want:    ErrBusinessRule,
			wantMsg: "Monto inválido. 15",
		},
		{
			name:    "Forbidden envuelto dos veces formateado",
			err:     wrapTwice(Forbiddenf("Sin permisos. %s", "/path/")),
			want:    ErrForbidden,
			wantMsg: "Sin permisos. /path/",
		},
		{
			name:    "Conflict envuelto dos veces formateado",
			err:     wrapTwice(Conflictf("Registro duplicado. %s", "id:15")),
			want:    ErrConflict,
			wantMsg: "Registro duplicado. id:15",
		},
		{
			name:    "Unauthorized envuelto dos veces formateado",
			err:     wrapTwice(Unauthorizedf("Credenciales inválidas. %s", "email o pass word incorrect")),
			want:    ErrUnauthorized,
			wantMsg: "Credenciales inválidas. email o pass word incorrect",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if !errors.Is(tt.err, tt.want) {
				t.Fatalf("errors.Is(%v, %v) = false, want true", tt.err, tt.want)
			}

			for _, other := range allKinds {
				if errors.Is(other, tt.want) {
					continue
				}
				if errors.Is(tt.err, other) {
					t.Errorf("errors.Is(%v, %v) = true, want false", tt.err, other)
				}
			}
			gotMsg, ok := Message(tt.err)
			if !ok {
				t.Fatalf("Message(%v) ok = false, want true", tt.err)
			}
			if gotMsg != tt.wantMsg {
				t.Errorf("Message(%v) = %q, want %q", tt.err, gotMsg, tt.wantMsg)
			}
		})
	}
}

func TestMessage(t *testing.T) {
	const wantMsg = "Movimiento no encontrado."

	tests := []struct {
		name    string
		err     error
		wantMsg string
		wantOK  bool
	}{
		{
			name:    "DomainError directo",
			err:     NotFound(wantMsg),
			wantMsg: wantMsg,
			wantOK:  true,
		},
		{
			name:    "DomainError envuelto dos veces",
			err:     wrapTwice(NotFound(wantMsg)),
			wantMsg: wantMsg,
			wantOK:  true,
		},
		{
			name:    "error interno no expone mensaje al cliente",
			err:     errors.New("pgx: conn reset"),
			wantMsg: "",
			wantOK:  false,
		},
		{
			name:    "nil devuelve vacío y false",
			err:     nil,
			wantMsg: "",
			wantOK:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotMsg, gotOK := Message(tt.err)
			if gotMsg != tt.wantMsg || gotOK != tt.wantOK {
				t.Fatalf("Message(%v) = (%q, %v), want (%q, %v)", tt.err, gotMsg, gotOK, tt.wantMsg, tt.wantOK)
			}
		})
	}
}

func TestError(t *testing.T) {
	err := NotFound("Movimiento no encontrado.")
	wantDirect := "not found: Movimiento no encontrado."
	if got := err.Error(); got != wantDirect {
		t.Errorf("err.Error() = %q, want %q", got, wantDirect)
	}

	wrapped := fmt.Errorf("servicio: %w", err)
	wantWrapped := "servicio: not found: Movimiento no encontrado."
	if got := wrapped.Error(); got != wantWrapped {
		t.Errorf("wrapped.Error() = %q, want %q", got, wantWrapped)
	}
}

func TestError_Cases(t *testing.T) {
	var nilErr *DomainError

	tests := []struct {
		name string
		err  *DomainError
		want string
	}{
		{
			name: "receptor nil",
			err:  nilErr,
			want: "<nil>",
		},
		{
			name: "Kind y Message presentes",
			err: &DomainError{
				Kind:    ErrNotFound,
				Message: "Movimiento no encontrado.",
			},
			want: "not found: Movimiento no encontrado.",
		},
		{
			name: "solo Message presente",
			err: &DomainError{
				Kind:    nil,
				Message: "Solo mensaje de dominio.",
			},
			want: "Solo mensaje de dominio.",
		},
		{
			name: "solo Kind presente",
			err: &DomainError{
				Kind:    ErrConflict,
				Message: "",
			},
			want: "conflict",
		},
		{
			name: "sin Kind ni Message (default)",
			err:  &DomainError{},
			want: "domain error",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.err.Error(); got != tt.want {
				t.Errorf("(*DomainError).Error() = %q, want %q", got, tt.want)
			}
		})
	}
}

func ExampleNotFound() {
	err := NotFound("Movimiento no encontrado.")
	msg, ok := Message(err)
	fmt.Println(msg, ok, errors.Is(err, ErrNotFound))
	// Output:
	// Movimiento no encontrado. true true
}
