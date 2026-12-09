package validate

import "testing"

// [Esqueleto M02-T04] Borra los t.Skip al empezar. Cero dependencias externas.
//
// TestRules — tabla por helper. Cada fila: valor → ¿falla? Casos borde mínimos:
//   Required: "", "   ", "\t\n", "a"
//   Email:    "" (pasa), "ana@x.com", "ana", "ana@", "@x.com", "Ana <ana@x.com>" (tú decides, documéntalo)
//   MinLen 8: "", "1234567", "12345678", "contraseñ" (9 caracteres, 10 bytes) y "contrañ"+"a" (8 car.)
//   Pattern ^[A-Z]{3}$: "" (FALLA), "MXN", "mxn", "MXNN"
//   OneOf:    "CHECKING" en la lista, "checking" (¿distingue mayúsculas? Kotlin sí), ""
//   Positive: -1, 0 (falla), 1      NonNegative: -1, 0 (pasa), 1
//   Range 1..12: 0, 1, 12, 13
//
// TestValidator — el acumulador:
//   - sin reglas fallidas → Err() == nil. Compáralo con `err != nil`, NO con
//     reflect/fmt: es justo lo que la trampa del nil tipado rompe.
//   - varias reglas fallidas → los errores en el orden de las llamadas.
//   - paridad: email "" + Required + Email → UN error; password "" + Required +
//     MinLen(8) → DOS; currency "" + Required + Pattern → DOS.
//   - var v Validator (valor cero) se puede usar sin constructor.
//
// TestWriteError_Validation (en httpx) — 400, message exacto y fieldErrors con
//   los campos (orden incluido). Mira el body crudo: "field" y "message".
//
// Mutaciones que deben morir:
//   - Required sin TrimSpace
//   - MinLen con len(s) en lugar de contar caracteres
//   - Positive con >= en lugar de >
//   - Email que rechaza ""
//   - Err() que devuelve un *ValidationError nil tipado

func TestRules(t *testing.T) {
	t.Skip("TODO(tú): tabla por helper")
}

func TestValidator(t *testing.T) {
	t.Skip("TODO(tú): acumulador, orden, paridad y valor cero")
}
