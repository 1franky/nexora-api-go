package validate

import (
	"errors"
	"math"
	"reflect"
	"testing"
)

// ─────────────────────────────────────────────
// Validator y acumulación de errores
// ─────────────────────────────────────────────
func TestValidatorZeroValue(t *testing.T) {
	var v Validator

	if err := v.Err(); err != nil {
		t.Fatalf("se esperaba nil, se obtuvo: %v", err)
	}
}

func TestCheck(t *testing.T) {
	var v Validator

	v.Check(true, "email", "Error de email")
	v.Check(false, "password", "Error de contraseña")

	err := v.Err()
	if err == nil {
		t.Fatal("se esperaba un error")
	}

	var validationErr *ValidationError
	if !errors.As(err, &validationErr) {
		t.Fatalf("se esperaba *ValidationError, se obtuvo %T", err)
	}

	expected := []FieldError{
		{Field: "password", Message: "Error de contraseña"},
	}

	if !reflect.DeepEqual(validationErr.FieldErrors, expected) {
		t.Errorf("errores incorrectos: got %v, want %v",
			validationErr.FieldErrors, expected)
	}
}

func TestValidatorAccumulatesErrorsInOrder(t *testing.T) {
	var v Validator

	v.Required("email", "", "Email obligatorio")
	v.MinLen("password", "123", 8, "Password demasiado corto")
	v.Required("name", "   ", "Nombre obligatorio")

	err := v.Err()
	if err == nil {
		t.Fatal("se esperaban errores")
	}

	var validationErr *ValidationError
	if !errors.As(err, &validationErr) {
		t.Fatal("el error debe ser *ValidationError")
	}

	expected := []FieldError{
		{Field: "email", Message: "Email obligatorio"},
		{Field: "password", Message: "Password demasiado corto"},
		{Field: "name", Message: "Nombre obligatorio"},
	}

	if !reflect.DeepEqual(validationErr.FieldErrors, expected) {
		t.Errorf("orden incorrecto:\ngot  %v\nwant %v",
			validationErr.FieldErrors, expected)
	}
}

func TestErrReturnsIndependentErrorSlice(t *testing.T) {
	var v Validator

	v.Required("email", "", "Email obligatorio")

	err := v.Err()

	var validationErr *ValidationError
	if !errors.As(err, &validationErr) {
		t.Fatal("se esperaba ValidationError")
	}

	validationErr.FieldErrors[0].Message = "Modificado"

	secondErr := v.Err()

	var secondValidationErr *ValidationError
	if !errors.As(secondErr, &secondValidationErr) {
		t.Fatal("se esperaba ValidationError")
	}

	if secondValidationErr.FieldErrors[0].Message != "Email obligatorio" {
		t.Fatal("modificar el error devuelto no debe modificar el Validator")
	}
}

// ─────────────────────────────────────────────
// Required / NotBlank
// ─────────────────────────────────────────────
func TestRequired(t *testing.T) {
	tests := []struct {
		name    string
		value   string
		wantErr bool
	}{
		{"vacío", "", true},
		{"espacios", "   ", true},
		{"tabulaciones", "\t\n", true},
		{"valor válido", "Francisco", false},
		{"espacios alrededor", "  Francisco  ", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var v Validator

			v.Required("name", tt.value, "El nombre es obligatorio.")

			if got := v.Err() != nil; got != tt.wantErr {
				t.Errorf("got error=%v, want %v", got, tt.wantErr)
			}
		})
	}
}

// ─────────────────────────────────────────────
// Email
// ─────────────────────────────────────────────
func TestEmail(t *testing.T) {
	tests := []struct {
		name    string
		value   string
		wantErr bool
	}{
		{"vacío", "", false},
		{"email válido", "ana@example.com", false},
		{"dominio sin punto", "ana@localhost", false},
		{"sin arroba", "ana.example.com", true},
		{"sin dominio", "ana@", true},
		{"sin usuario", "@example.com", true},
		{"espacios", "ana @example.com", true},
		{"nombre y dirección", "Ana <ana@example.com>", true},
		{"dos arrobas", "ana@@example.com", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var v Validator

			v.Email("email", tt.value, "El email no es válido.")

			if got := v.Err() != nil; got != tt.wantErr {
				t.Errorf("got error=%v, want %v", got, tt.wantErr)
			}
		})
	}
}

// ─────────────────────────────────────────────
// MinLen / MaxLen
// ─────────────────────────────────────────────
func TestMinLen(t *testing.T) {
	tests := []struct {
		name    string
		value   string
		min     int
		wantErr bool
	}{
		{"vacío", "", 8, true},
		{"menos caracteres", "1234567", 8, true},
		{"longitud exacta", "12345678", 8, false},
		{"más caracteres", "123456789", 8, false},
		{"Unicode", "contraseñ", 9, false},
		{"Unicode insuficiente", "contrase", 9, true},
		// Distingue bytes de caracteres: "contrañ" son 7 caracteres pero 8 bytes.
		// Con len() pasaría; contando caracteres debe fallar.
		{"bytes alcanzan pero caracteres no", "contrañ", 8, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var v Validator

			v.MinLen("password", tt.value, tt.min, "Longitud insuficiente")

			if got := v.Err() != nil; got != tt.wantErr {
				t.Errorf("got error=%v, want %v", got, tt.wantErr)
			}
		})
	}
}

func TestMaxLen(t *testing.T) {
	tests := []struct {
		name    string
		value   string
		max     int
		wantErr bool
	}{
		{"vacío", "", 10, false},
		{"dentro del límite", "12345", 10, false},
		{"longitud exacta", "1234567890", 10, false},
		{"supera límite", "12345678901", 10, true},
		{"Unicode exacto", "contraseñ", 9, false},
		{"Unicode supera", "contraseña", 9, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var v Validator

			v.MaxLen("name", tt.value, tt.max, "Supera longitud máxima")

			if got := v.Err() != nil; got != tt.wantErr {
				t.Errorf("got error=%v, want %v", got, tt.wantErr)
			}
		})
	}
}

// ─────────────────────────────────────────────
// Pattern
// ─────────────────────────────────────────────
func TestPattern(t *testing.T) {
	tests := []struct {
		name    string
		value   string
		pattern string
		wantErr bool
	}{
		{"código válido", "123456", `\d{6}`, false},
		{"menos dígitos", "12345", `\d{6}`, true},
		{"más dígitos", "1234567", `\d{6}`, true},
		{"letras", "abcdef", `\d{6}`, true},
		{"vacío", "", `\d{6}`, true},
		{"moneda válida", "MXN", `[A-Z]{3}`, false},
		{"minúsculas", "mxn", `[A-Z]{3}`, true},
		{"caracteres adicionales", "MXN123", `[A-Z]{3}`, true},
		{"prefijo extra", "1MXN", `[A-Z]{3}`, true},
		// FindStringIndex devolvía "a" (la coincidencia más a la izquierda) y se
		// rechazaba "ab". Con ^(?:…)$ el motor prueba la rama que cubre todo.
		{"alternancia: rama larga", "ab", `a|ab`, false},
		{"alternancia: rama corta", "a", `a|ab`, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var v Validator
			re := MustPattern(tt.pattern)

			v.Pattern("value", tt.value, re, "Formato inválido")

			// Contar errores, no solo mirar si hay: la versión anterior
			// agregaba el MISMO error dos veces y `err != nil` no lo veía.
			want := 0
			if tt.wantErr {
				want = 1
			}
			if got := len(fieldErrors(t, v.Err())); got != want {
				t.Errorf("len(fieldErrors) = %d, want %d", got, want)
			}
		})
	}
}

// ─────────────────────────────────────────────
// OneOf
// ─────────────────────────────────────────────
func TestOneOf(t *testing.T) {
	allowed := []string{"SAVINGS", "DEBIT", "CREDIT"}

	tests := []struct {
		name    string
		value   string
		wantErr bool
	}{
		{"valor permitido", "SAVINGS", false},
		{"otro valor permitido", "CREDIT", false},
		{"valor no permitido", "INVALID", true},
		{"vacío", "", true},
		{"diferencia de mayúsculas", "savings", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var v Validator

			v.OneOf("type", tt.value, allowed, "Tipo inválido")

			if got := v.Err() != nil; got != tt.wantErr {
				t.Errorf("got error=%v, want %v", got, tt.wantErr)
			}
		})
	}
}

// ─────────────────────────────────────────────
// Positive / NonNegative
// ─────────────────────────────────────────────
func TestPositive(t *testing.T) {
	tests := []struct {
		name    string
		value   float64
		wantErr bool
	}{
		{"positivo", 10.5, false},
		{"cero", 0, true},
		{"negativo", -1, true},
		{"NaN", math.NaN(), true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var v Validator

			Positive(&v, "amount", tt.value, "Debe ser mayor a cero")

			if got := v.Err() != nil; got != tt.wantErr {
				t.Errorf("got error=%v, want %v", got, tt.wantErr)
			}
		})
	}
}

func TestPositiveWithIntegers(t *testing.T) {
	var v Validator

	Positive(&v, "amount", 100, "Debe ser mayor a cero")

	if err := v.Err(); err != nil {
		t.Errorf("un entero positivo no debe fallar: %v", err)
	}
}

func TestNonNegative(t *testing.T) {
	tests := []struct {
		name    string
		value   float64
		wantErr bool
	}{
		{"positivo", 10.5, false},
		{"cero", 0, false},
		{"negativo", -1, true},
		{"NaN", math.NaN(), true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var v Validator

			NonNegative(&v, "balance", tt.value, "No puede ser negativo")

			if got := v.Err() != nil; got != tt.wantErr {
				t.Errorf("got error=%v, want %v", got, tt.wantErr)
			}
		})
	}
}

// ─────────────────────────────────────────────
// Range
// ─────────────────────────────────────────────
func TestRange(t *testing.T) {
	tests := []struct {
		name    string
		value   int
		min     int
		max     int
		wantErr bool
	}{
		{"dentro del rango", 6, 1, 12, false},
		{"límite inferior", 1, 1, 12, false},
		{"límite superior", 12, 1, 12, false},
		{"menor al mínimo", 0, 1, 12, true},
		{"mayor al máximo", 13, 1, 12, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var v Validator

			Range(&v, "month", tt.value, tt.min, tt.max,
				"El mes debe estar entre 1 y 12.")

			if got := v.Err() != nil; got != tt.wantErr {
				t.Errorf("got error=%v, want %v", got, tt.wantErr)
			}
		})
	}
}

func TestRangeWithFloat(t *testing.T) {
	var v Validator

	Range(&v, "rate", 1.5, 0.0, 5.0, "Fuera de rango")

	if err := v.Err(); err != nil {
		t.Errorf("el valor está dentro del rango: %v", err)
	}
}

func TestValidationErrorError(t *testing.T) {
	err := &ValidationError{
		FieldErrors: []FieldError{
			{
				Field:   "email",
				Message: "El email es obligatorio.",
			},
		},
	}

	expected := "la solicitud contiene datos inválidos"

	if got := err.Error(); got != expected {
		t.Errorf("Error() = %q, want %q", got, expected)
	}
}

// fieldErrors devuelve la lista de errores de err (nil si err es nil).
func fieldErrors(t *testing.T, err error) []FieldError {
	t.Helper()
	if err == nil {
		return nil
	}
	var ve *ValidationError
	if !errors.As(err, &ve) {
		t.Fatalf("err = %T, want *ValidationError", err)
	}
	return ve.FieldErrors
}

// currencyRe se compila una vez, como se hará en los handlers.
var currencyRe = MustPattern(`[A-Z]{3}`)

// TestParityWithKotlin fija CUÁNTOS errores y en qué orden devuelve Bean
// Validation con los DTOs reales de nexora-api (UserDtos, AccountDtos).
func TestParityWithKotlin(t *testing.T) {
	tests := []struct {
		name     string
		validate func(v *Validator)
		want     []FieldError
	}{
		{
			name: "email vacío: @Email acepta \"\", solo falla @NotBlank",
			validate: func(v *Validator) {
				v.Required("email", "", "El email es obligatorio.")
				v.Email("email", "", "El email no es válido.")
			},
			want: []FieldError{{Field: "email", Message: "El email es obligatorio."}},
		},
		{
			name: "password vacío: fallan @NotBlank y @Size(min=8)",
			validate: func(v *Validator) {
				v.Required("password", "", "La contraseña es obligatoria.")
				v.MinLen("password", "", 8, "La contraseña debe tener al menos 8 caracteres.")
			},
			want: []FieldError{
				{Field: "password", Message: "La contraseña es obligatoria."},
				{Field: "password", Message: "La contraseña debe tener al menos 8 caracteres."},
			},
		},
		{
			name: "currency vacío: @Pattern NO se salta \"\"",
			validate: func(v *Validator) {
				v.Required("currency", "", "La moneda es obligatoria.")
				v.Pattern("currency", "", currencyRe, "La moneda debe ser un código ISO 4217 de 3 letras (ej. MXN).")
			},
			want: []FieldError{
				{Field: "currency", Message: "La moneda es obligatoria."},
				{Field: "currency", Message: "La moneda debe ser un código ISO 4217 de 3 letras (ej. MXN)."},
			},
		},
		{
			name: "currency en minúsculas: solo falla @Pattern",
			validate: func(v *Validator) {
				v.Required("currency", "mxn", "La moneda es obligatoria.")
				v.Pattern("currency", "mxn", currencyRe, "La moneda debe ser un código ISO 4217 de 3 letras (ej. MXN).")
			},
			want: []FieldError{
				{Field: "currency", Message: "La moneda debe ser un código ISO 4217 de 3 letras (ej. MXN)."},
			},
		},
		{
			name: "todo válido: Err() == nil",
			validate: func(v *Validator) {
				v.Required("email", "ana@example.com", "El email es obligatorio.")
				v.Email("email", "ana@example.com", "El email no es válido.")
				v.Pattern("currency", "MXN", currencyRe, "La moneda debe ser un código ISO 4217 de 3 letras (ej. MXN).")
			},
			want: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var v Validator
			tt.validate(&v)

			got := fieldErrors(t, v.Err())
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("fieldErrors =\n  %+v\nwant\n  %+v", got, tt.want)
			}
		})
	}
}
