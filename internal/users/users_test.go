package users

import "testing"

// [Esqueleto M03-T02] Borra los t.Skip al empezar. Las de integración usan
// dbtest.New(t): cada prueba recibe una BD limpia con las 15 migraciones.
//
// TestRegister_Validation (sin BD). Tabla sobre el handler:
//   - cuerpo vacío / campo desconocido → 400 (esto ya lo hace DecodeJSON)
//   - email "", "no-es-email"; password "", "corta"; displayName "   "
//   - compara fieldErrors COMPLETOS (field + message), incluido el doble
//     error de password "".
//   Pista: si la validación falla, el servicio ni se llama. ¿Cómo lo pruebas
//   sin BD? (Hoy, con un pool nil; en M03-T03, con un doble.)
//
// TestRegister_OK (integración). POST → 201, body con id, email en
//   minúsculas y sin espacios ("  Ana@Example.COM " → "ana@example.com"),
//   displayName recortado, createdAt en UTC y SIN el hash.
//   Después lee la fila con SQL: password_hash empieza con "$2a$" y
//   bcrypt.CompareHashAndPassword con la contraseña original da nil;
//   status = 'ACTIVE'; created_by IS NULL; created_at = createdAt del body.
//
// TestRegister_DuplicateEmail (integración). Registra "ana@example.com" y
//   luego "ANA@example.com" → 409 con el mensaje exacto. La tabla sigue
//   teniendo UNA fila.
//
// Criterio de aceptación manual (va en el PR): crea un usuario con tu API y
//   haz login en Kotlin (`make kotlin-up`, POST :3005/api/v1/auth/login).
//
// Mutaciones que deben morir:
//   - no pasar el email a minúsculas
//   - guardar la contraseña sin hashear
//   - responder 200 en vez de 201
//   - incluir el hash en la respuesta
//   - no traducir el 23505 (o el duplicado) a 409

func TestRegister_Validation(t *testing.T)     { t.Skip("TODO(tú)") }
func TestRegister_OK(t *testing.T)             { t.Skip("TODO(tú)") }
func TestRegister_DuplicateEmail(t *testing.T) { t.Skip("TODO(tú)") }
