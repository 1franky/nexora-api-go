// Package health expone GET /actuator/health con la misma respuesta que
// Spring Boot Actuator en nexora-api.
//
// [Esqueleto M01-T02] Completa los TODO(tú). Este archivo compila tal cual,
// pero todavía no hace nada.
package health

import (
	"net/http"
)

// TODO(tú): define el tipo de la respuesta.
//
//   - Debe serializarse EXACTAMENTE como {"groups":["liveness","readiness"],"status":"UP"}.
//   - Usa tags `json:"..."` para los nombres en minúscula.
//   - encoding/json respeta el ORDEN de los campos del struct.
//   - ¿Debe ser exportado (Response) o no (response)? Pregúntate quién más
//     lo usa fuera de este paquete.

// Register registra las rutas de este paquete en mux.
//
// [Esqueleto] Patrón que repetirás en cada módulo: el paquete no crea su
// propio router, recibe el de main y se "cuelga" de él. Así main arma todo
// en un solo lugar y las pruebas pueden armar un mux con solo este módulo.
func Register(mux *http.ServeMux) {
	// TODO(tú): registra el handler con un patrón de Go 1.22 que incluya el
	// MÉTODO. Ese detalle es lo que hace que POST responda 405 sin que
	// escribas nada más.
	_ = mux // [Esqueleto] borra esta línea cuando uses mux.
}

// TODO(tú): escribe el handler.
//
//   - Firma: func(w http.ResponseWriter, r *http.Request).
//   - Orden en el ResponseWriter: 1) headers, 2) WriteHeader (opcional si
//     es 200), 3) cuerpo. Un header puesto después del cuerpo se ignora.
//   - Content-Type: compara con Kotlin (`curl -i localhost:3005/actuator/health`)
//     y decide; explica tu decisión en el PR.
//   - json.NewEncoder(w).Encode(...) devuelve un error. ¿Qué haces con él si
//     ya empezaste a escribir la respuesta? (errcheck no te dejará ignorarlo
//     en silencio).
//   - Si no usas r, el linter (revive) te pedirá llamarlo `_`.
