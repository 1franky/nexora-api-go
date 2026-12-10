// Package validate acumula errores de validación por campo, con los mismos
// mensajes en español que usa nexora-api (Kotlin / Bean Validation).
package validate

import (
	"net/mail"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"
)

// FieldError representa un error de validación de un campo.
// No depende de ningún paquete HTTP.
type FieldError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

// ValidationError contiene todos los errores acumulados.
type ValidationError struct {
	FieldErrors []FieldError
}

func (e *ValidationError) Error() string {
	return "la solicitud contiene datos inválidos"
}

// Validator acumula errores de validación.
// Su valor cero está listo para utilizarse.
type Validator struct {
	errors []FieldError
}

// Check agrega un error cuando la condición no se cumple.
func (v *Validator) Check(ok bool, field, message string) {
	if !ok {
		v.errors = append(v.errors, FieldError{
			Field:   field,
			Message: message,
		})
	}
}

// Required implementa el comportamiento de @NotBlank.
func (v *Validator) Required(field, value, message string) {
	v.Check(strings.TrimSpace(value) != "", field, message)
}

// Email implementa una validación básica equivalente a @Email.
// Una cadena vacía se considera válida.
func (v *Validator) Email(field, value, message string) {
	if value == "" {
		return
	}

	address, err := mail.ParseAddress(value)

	v.Check(
		err == nil && address.Address == value && strings.Contains(value, "@"),
		field,
		message,
	)
}

// MinLen implementa @Size(min=N).
// Cuenta caracteres Unicode, no bytes.
func (v *Validator) MinLen(field, value string, minLen int, message string) {
	v.Check(utf8.RuneCountInString(value) >= minLen, field, message)
}

// MaxLen implementa @Size(max=N).
// Cuenta caracteres Unicode, no bytes.
func (v *Validator) MaxLen(field, value string, maxLen int, message string) {
	v.Check(utf8.RuneCountInString(value) <= maxLen, field, message)
}

// Pattern implementa @Pattern.
// Una cadena vacía también se evalúa contra la expresión regular.
func (v *Validator) Pattern(field, value string, re *regexp.Regexp, message string) {
	v.Check(re != nil && re.MatchString(value), field, message)
	matched := false

	if re != nil {
		loc := re.FindStringIndex(value)
		matched = loc != nil && loc[0] == 0 && loc[1] == len(value)
	}

	v.Check(matched, field, message)
}

// OneOf comprueba que un valor pertenezca a una lista permitida.
func (v *Validator) OneOf(field, value string, allowed []string, message string) {
	if slices.Contains(allowed, value) {
		return
	}
	v.Check(false, field, message)
}

// Numeric representa los tipos numéricos admitidos por los validadores.
type Numeric interface {
	~int | ~int8 | ~int16 | ~int32 | ~int64 |
		~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64 | ~uintptr |
		~float32 | ~float64
}

// Positive comprueba que el valor sea mayor que cero
func Positive[T Numeric](v *Validator, field string, value T, message string) {
	v.Check(value > 0, field, message)
}

// NonNegative comprueba que el valor no sea mayor o igual a cero
func NonNegative[T Numeric](v *Validator, field string, value T, message string) {
	v.Check(value >= 0, field, message)
}

// Range comprueba que un valor este dentro de un intervalo
func Range[T Numeric](v *Validator, field string, value, minLen, maxLen T, message string) {
	v.Check(value >= minLen && value <= maxLen, field, message)
}

// Err devuelve nil cuando no existen errores de validacion.
// si existen devuelve un ValidationError.
func (v *Validator) Err() error {
	if len(v.errors) == 0 {
		return nil
	}
	return &ValidationError{
		FieldErrors: append([]FieldError(nil), v.errors...),
	}
}

/*
var v validate.Validator

v.Required("email", req.Email, "El email es obligatorio.")
v.Email("email", req.Email, "El email no es válido.")
v.MinLen("password", req.Password, 8,
    "La contraseña debe tener al menos 8 caracteres.")

validate.Positive(&v, "amount", req.Amount,
    "El importe debe ser mayor a cero.")

if err := v.Err(); err != nil {
    // Integración posterior con httpx.WriteError
}
*/

/*
exora-api/src/main/kotlin/com/nexora/api/transaction/web/TransactionDtos.kt:15:    @field:NotNull(message = "El tipo de movimiento es obligatorio.")
nexora-api/src/main/kotlin/com/nexora/api/transaction/web/TransactionDtos.kt:18:    @field:NotNull(message = "La cuenta es obligatoria.")
nexora-api/src/main/kotlin/com/nexora/api/transaction/web/TransactionDtos.kt:21:    @field:NotNull(message = "El monto es obligatorio.")
nexora-api/src/main/kotlin/com/nexora/api/transaction/web/TransactionDtos.kt:22:    @field:DecimalMin(value = "0.0", inclusive = false, message = "El monto debe ser mayor a cero.")
nexora-api/src/main/kotlin/com/nexora/api/transaction/web/TransactionDtos.kt:25:    @field:NotNull(message = "La fecha es obligatoria.")
nexora-api/src/main/kotlin/com/nexora/api/transaction/web/TransactionDtos.kt:35:    @field:NotNull(message = "El monto es obligatorio.")
nexora-api/src/main/kotlin/com/nexora/api/transaction/web/TransactionDtos.kt:36:    @field:DecimalMin(value = "0.0", inclusive = false, message = "El monto debe ser mayor a cero.")
nexora-api/src/main/kotlin/com/nexora/api/transaction/web/TransactionDtos.kt:39:    @field:NotNull(message = "La fecha es obligatoria.")
nexora-api/src/main/kotlin/com/nexora/api/transaction/web/TransactionDtos.kt:48:    @field:NotNull(message = "La cuenta origen es obligatoria.")
nexora-api/src/main/kotlin/com/nexora/api/transaction/web/TransactionDtos.kt:51:    @field:NotNull(message = "La cuenta destino es obligatoria.")
nexora-api/src/main/kotlin/com/nexora/api/transaction/web/TransactionDtos.kt:54:    @field:NotNull(message = "El monto es obligatorio.")
nexora-api/src/main/kotlin/com/nexora/api/transaction/web/TransactionDtos.kt:55:    @field:DecimalMin(value = "0.0", inclusive = false, message = "El monto debe ser mayor a cero.")
nexora-api/src/main/kotlin/com/nexora/api/transaction/web/TransactionDtos.kt:58:    @field:NotNull(message = "La fecha es obligatoria.")
nexora-api/src/main/kotlin/com/nexora/api/scheduledcharge/web/ScheduledChargeDtos.kt:22:    @field:NotNull(message = "La cuenta es obligatoria.")
nexora-api/src/main/kotlin/com/nexora/api/scheduledcharge/web/ScheduledChargeDtos.kt:25:    @field:NotBlank(message = "El nombre es obligatorio.")
nexora-api/src/main/kotlin/com/nexora/api/scheduledcharge/web/ScheduledChargeDtos.kt:26:    @field:Size(max = 120, message = "El nombre no puede pasar de 120 caracteres.")
nexora-api/src/main/kotlin/com/nexora/api/scheduledcharge/web/ScheduledChargeDtos.kt:29:    @field:NotNull(message = "El monto es obligatorio.")
nexora-api/src/main/kotlin/com/nexora/api/scheduledcharge/web/ScheduledChargeDtos.kt:30:    @field:DecimalMin(value = "0.0", inclusive = false, message = "El monto debe ser mayor a cero.")
nexora-api/src/main/kotlin/com/nexora/api/scheduledcharge/web/ScheduledChargeDtos.kt:35:    @field:Size(max = 500, message = "La descripción no puede pasar de 500 caracteres.")
nexora-api/src/main/kotlin/com/nexora/api/scheduledcharge/web/ScheduledChargeDtos.kt:38:    @field:NotNull(message = "La frecuencia es obligatoria.")
nexora-api/src/main/kotlin/com/nexora/api/scheduledcharge/web/ScheduledChargeDtos.kt:41:    @field:NotNull(message = "El día es obligatorio.")
nexora-api/src/main/kotlin/com/nexora/api/scheduledcharge/web/ScheduledChargeDtos.kt:42:    @field:Min(value = 1, message = "El día debe estar entre 1 y 31.")
nexora-api/src/main/kotlin/com/nexora/api/scheduledcharge/web/ScheduledChargeDtos.kt:43:    @field:Max(value = 31, message = "El día debe estar entre 1 y 31.")
nexora-api/src/main/kotlin/com/nexora/api/scheduledcharge/web/ScheduledChargeDtos.kt:47:    @field:Min(value = 1, message = "El mes debe estar entre 1 y 12.")
nexora-api/src/main/kotlin/com/nexora/api/scheduledcharge/web/ScheduledChargeDtos.kt:48:    @field:Max(value = 12, message = "El mes debe estar entre 1 y 12.")
nexora-api/src/main/kotlin/com/nexora/api/scheduledcharge/web/ScheduledChargeDtos.kt:52:    @field:NotNull(message = "La fecha de inicio es obligatoria.")
nexora-api/src/main/kotlin/com/nexora/api/category/web/CategoryDtos.kt:13:    @field:NotBlank(message = "El nombre es obligatorio.")
nexora-api/src/main/kotlin/com/nexora/api/category/web/CategoryDtos.kt:16:    @field:NotNull(message = "El tipo de categoría es obligatorio.")
nexora-api/src/main/kotlin/com/nexora/api/category/web/CategoryDtos.kt:27:    @field:NotBlank(message = "El nombre es obligatorio.")
nexora-api/src/main/kotlin/com/nexora/api/auth/web/AuthDtos.kt:11:    @field:NotBlank(message = "El email es obligatorio.")
nexora-api/src/main/kotlin/com/nexora/api/auth/web/AuthDtos.kt:12:    @field:Email(message = "El email no es válido.")
nexora-api/src/main/kotlin/com/nexora/api/auth/web/AuthDtos.kt:15:    @field:NotBlank(message = "La contraseña es obligatoria.")
nexora-api/src/main/kotlin/com/nexora/api/auth/web/AuthDtos.kt:21:    @field:NotBlank(message = "El refresh token es obligatorio.")
nexora-api/src/main/kotlin/com/nexora/api/auth/web/AuthDtos.kt:27:    @field:NotBlank(message = "El email es obligatorio.")
nexora-api/src/main/kotlin/com/nexora/api/auth/web/AuthDtos.kt:28:    @field:Email(message = "El email no es válido.")
nexora-api/src/main/kotlin/com/nexora/api/auth/web/AuthDtos.kt:34:    @field:NotBlank(message = "El email es obligatorio.")
nexora-api/src/main/kotlin/com/nexora/api/auth/web/AuthDtos.kt:35:    @field:Email(message = "El email no es válido.")
nexora-api/src/main/kotlin/com/nexora/api/auth/web/AuthDtos.kt:38:    @field:NotBlank(message = "El código es obligatorio.")
nexora-api/src/main/kotlin/com/nexora/api/auth/web/AuthDtos.kt:39:    @field:Pattern(regexp = "\\d{6}", message = "El código debe tener 6 dígitos.")
nexora-api/src/main/kotlin/com/nexora/api/auth/web/AuthDtos.kt:42:    @field:NotBlank(message = "La contraseña es obligatoria.")
nexora-api/src/main/kotlin/com/nexora/api/auth/web/AuthDtos.kt:43:    @field:Size(min = 8, message = "La contraseña debe tener al menos 8 caracteres.")
nexora-api/src/main/kotlin/com/nexora/api/notification/web/NotificationDtos.kt:26:            message = notification.message,
nexora-api/src/main/kotlin/com/nexora/api/user/web/UserDtos.kt:13:    @field:NotBlank(message = "El email es obligatorio.")
nexora-api/src/main/kotlin/com/nexora/api/user/web/UserDtos.kt:14:    @field:Email(message = "El email no es válido.")
nexora-api/src/main/kotlin/com/nexora/api/user/web/UserDtos.kt:18:    @field:NotBlank(message = "La contraseña es obligatoria.")
nexora-api/src/main/kotlin/com/nexora/api/user/web/UserDtos.kt:19:    @field:Size(min = 8, message = "La contraseña debe tener al menos 8 caracteres.")
nexora-api/src/main/kotlin/com/nexora/api/user/web/UserDtos.kt:23:    @field:NotBlank(message = "El nombre es obligatorio.")
nexora-api/src/main/kotlin/com/nexora/api/sat/web/SatDtos.kt:82:    @field:NotBlank(message = "El RFC es obligatorio.")
nexora-api/src/main/kotlin/com/nexora/api/creditcard/web/CreditCardDtos.kt:18:    @field:NotBlank(message = "El nombre es obligatorio.")
nexora-api/src/main/kotlin/com/nexora/api/creditcard/web/CreditCardDtos.kt:21:    @field:NotBlank(message = "El banco es obligatorio.")
nexora-api/src/main/kotlin/com/nexora/api/creditcard/web/CreditCardDtos.kt:24:    @field:NotBlank(message = "Los últimos 4 dígitos son obligatorios.")
nexora-api/src/main/kotlin/com/nexora/api/creditcard/web/CreditCardDtos.kt:25:    @field:Pattern(regexp = "^[0-9]{4}$", message = "Deben ser exactamente 4 dígitos.")
nexora-api/src/main/kotlin/com/nexora/api/creditcard/web/CreditCardDtos.kt:28:    @field:NotNull(message = "El límite de crédito es obligatorio.")
nexora-api/src/main/kotlin/com/nexora/api/creditcard/web/CreditCardDtos.kt:29:    @field:DecimalMin(value = "0.0", inclusive = false, message = "El límite de crédito debe ser mayor a cero.")
nexora-api/src/main/kotlin/com/nexora/api/creditcard/web/CreditCardDtos.kt:32:    @field:NotNull(message = "El día de corte es obligatorio.")
nexora-api/src/main/kotlin/com/nexora/api/creditcard/web/CreditCardDtos.kt:37:    @field:NotNull(message = "El día límite de pago es obligatorio.")
nexora-api/src/main/kotlin/com/nexora/api/creditcard/web/CreditCardDtos.kt:42:    @field:NotBlank(message = "La moneda es obligatoria.")
nexora-api/src/main/kotlin/com/nexora/api/creditcard/web/CreditCardDtos.kt:43:    @field:Pattern(regexp = "^[A-Z]{3}$", message = "La moneda debe ser un código ISO 4217 de 3 letras (ej. MXN).")
nexora-api/src/main/kotlin/com/nexora/api/creditcard/web/CreditCardDtos.kt:48:    @field:NotBlank(message = "El nombre es obligatorio.")
nexora-api/src/main/kotlin/com/nexora/api/creditcard/web/CreditCardDtos.kt:51:    @field:NotBlank(message = "El banco es obligatorio.")
nexora-api/src/main/kotlin/com/nexora/api/creditcard/web/CreditCardDtos.kt:54:    @field:NotNull(message = "El límite de crédito es obligatorio.")
nexora-api/src/main/kotlin/com/nexora/api/creditcard/web/CreditCardDtos.kt:55:    @field:DecimalMin(value = "0.0", inclusive = false, message = "El límite de crédito debe ser mayor a cero.")
nexora-api/src/main/kotlin/com/nexora/api/creditcard/web/CreditCardDtos.kt:58:    @field:NotNull(message = "El día de corte es obligatorio.")
nexora-api/src/main/kotlin/com/nexora/api/creditcard/web/CreditCardDtos.kt:63:    @field:NotNull(message = "El día límite de pago es obligatorio.")
nexora-api/src/main/kotlin/com/nexora/api/creditcard/web/CreditCardDtos.kt:110:    @field:NotNull(message = "El monto es obligatorio.")
nexora-api/src/main/kotlin/com/nexora/api/creditcard/web/CreditCardDtos.kt:111:    @field:DecimalMin(value = "0.0", inclusive = false, message = "El monto debe ser mayor a cero.")
nexora-api/src/main/kotlin/com/nexora/api/creditcard/web/CreditCardDtos.kt:114:    @field:NotNull(message = "La fecha es obligatoria.")
nexora-api/src/main/kotlin/com/nexora/api/creditcard/web/CreditCardDtos.kt:117:    @field:NotBlank(message = "El comercio es obligatorio.")
nexora-api/src/main/kotlin/com/nexora/api/creditcard/web/CreditCardDtos.kt:126:    @field:NotNull(message = "El monto es obligatorio.")
nexora-api/src/main/kotlin/com/nexora/api/creditcard/web/CreditCardDtos.kt:127:    @field:DecimalMin(value = "0.0", inclusive = false, message = "El monto debe ser mayor a cero.")
nexora-api/src/main/kotlin/com/nexora/api/creditcard/web/CreditCardDtos.kt:130:    @field:NotNull(message = "La fecha es obligatoria.")
nexora-api/src/main/kotlin/com/nexora/api/creditcard/web/CreditCardDtos.kt:133:    @field:NotBlank(message = "El comercio es obligatorio.")
nexora-api/src/main/kotlin/com/nexora/api/creditcard/web/CreditCardDtos.kt:142:    @field:NotNull(message = "La cuenta de origen del pago es obligatoria.")
nexora-api/src/main/kotlin/com/nexora/api/creditcard/web/CreditCardDtos.kt:146:    @field:NotNull(message = "El monto es obligatorio.")
nexora-api/src/main/kotlin/com/nexora/api/creditcard/web/CreditCardDtos.kt:147:    @field:DecimalMin(value = "0.0", inclusive = false, message = "El monto debe ser mayor a cero.")
nexora-api/src/main/kotlin/com/nexora/api/creditcard/web/CreditCardDtos.kt:150:    @field:NotNull(message = "La fecha es obligatoria.")
nexora-api/src/main/kotlin/com/nexora/api/installment/web/InstallmentDtos.kt:20:    @field:NotNull(message = "El monto es obligatorio.")
nexora-api/src/main/kotlin/com/nexora/api/installment/web/InstallmentDtos.kt:21:    @field:DecimalMin(value = "0.0", inclusive = false, message = "El monto debe ser mayor a cero.")
nexora-api/src/main/kotlin/com/nexora/api/installment/web/InstallmentDtos.kt:24:    @field:NotNull(message = "La fecha es obligatoria.")
nexora-api/src/main/kotlin/com/nexora/api/installment/web/InstallmentDtos.kt:27:    @field:NotBlank(message = "El comercio es obligatorio.")
nexora-api/src/main/kotlin/com/nexora/api/installment/web/InstallmentDtos.kt:30:    @field:NotNull(message = "El número de cuotas es obligatorio.")
nexora-api/src/main/kotlin/com/nexora/api/installment/web/InstallmentDtos.kt:31:    @field:Min(2, message = "Debe haber al menos 2 cuotas (una compra de 1 sola exhibición se registra como compra normal).")
nexora-api/src/main/kotlin/com/nexora/api/installment/web/InstallmentDtos.kt:35:    @field:DecimalMin(value = "0.0", message = "La tasa de interés no puede ser negativa.")
nexora-api/src/main/kotlin/com/nexora/api/installment/web/InstallmentDtos.kt:45:    @field:NotNull(message = "El monto es obligatorio.")
nexora-api/src/main/kotlin/com/nexora/api/installment/web/InstallmentDtos.kt:46:    @field:DecimalMin(value = "0.0", inclusive = false, message = "El monto debe ser mayor a cero.")
nexora-api/src/main/kotlin/com/nexora/api/installment/web/InstallmentDtos.kt:49:    @field:NotNull(message = "La fecha es obligatoria.")
nexora-api/src/main/kotlin/com/nexora/api/installment/web/InstallmentDtos.kt:52:    @field:NotBlank(message = "El comercio es obligatorio.")
nexora-api/src/main/kotlin/com/nexora/api/installment/web/InstallmentDtos.kt:55:    @field:NotNull(message = "El número de cuotas es obligatorio.")
nexora-api/src/main/kotlin/com/nexora/api/installment/web/InstallmentDtos.kt:56:    @field:Min(2, message = "Debe haber al menos 2 cuotas (una compra de 1 sola exhibición se registra como compra normal).")
nexora-api/src/main/kotlin/com/nexora/api/installment/web/InstallmentDtos.kt:60:    @field:DecimalMin(value = "0.0", message = "La tasa de interés no puede ser negativa.")
nexora-api/src/main/kotlin/com/nexora/api/account/web/AccountDtos.kt:17:    @field:NotBlank(message = "El nombre es obligatorio.")
nexora-api/src/main/kotlin/com/nexora/api/account/web/AccountDtos.kt:20:    @field:NotNull(message = "El tipo de cuenta es obligatorio.")
nexora-api/src/main/kotlin/com/nexora/api/account/web/AccountDtos.kt:24:    @field:NotBlank(message = "La moneda es obligatoria.")
nexora-api/src/main/kotlin/com/nexora/api/account/web/AccountDtos.kt:25:    @field:Pattern(regexp = "^[A-Z]{3}$", message = "La moneda debe ser un código ISO 4217 de 3 letras (ej. MXN).")
nexora-api/src/main/kotlin/com/nexora/api/account/web/AccountDtos.kt:29:    @field:DecimalMin(value = "0.0", message = "El saldo inicial no puede ser negativo.")
nexora-api/src/main/kotlin/com/nexora/api/account/web/AccountDtos.kt:42:    @field:NotBlank(message = "El nombre es obligatorio.")
nexora-api/src/main/kotlin/com/nexora/api/budget/web/BudgetDtos.kt:18:    @field:NotNull(message = "El monto es obligatorio.")
nexora-api/src/main/kotlin/com/nexora/api/budget/web/BudgetDtos.kt:19:    @field:DecimalMin(value = "0.0", inclusive = false, message = "El monto debe ser mayor a cero.")
nexora-api/src/main/kotlin/com/nexora/api/budget/web/BudgetDtos.kt:26:    @field:NotNull(message = "El monto es obligatorio.")
nexora-api/src/main/kotlin/com/nexora/api/budget/web/BudgetDtos.kt:27:    @field:DecimalMin(value = "0.0", inclusive = false, message = "El monto debe ser mayor a cero.")

╭─   ~/projects/nexora ·································································································································  06:12:17 p.m.
╰─❯
*/
