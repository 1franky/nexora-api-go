package httpx

// [Esqueleto M02-T05] Completa los TODO(tú) y borra este bloque de pistas al terminar.
//
// Un middleware en Go es solo una función:
//
//	type Middleware func(http.Handler) http.Handler
//
// Recibe el handler "siguiente" y devuelve uno nuevo que hace algo antes y/o
// después de llamarlo. Es una closure: el handler devuelto "recuerda" a next.
// (En Spring esto eran los Filter / HandlerInterceptor; aquí no hay framework.)
//
// TODO(tú) 1 · El tipo Middleware y Chain(h http.Handler, mws ...Middleware) http.Handler.
//   Decide el ORDEN y documéntalo: con Chain(h, A, B), ¿la petición pasa
//   primero por A o por B? La convención más legible: el primero de la lista
//   es el más externo (A envuelve a B, que envuelve a h). Pista: recorre mws
//   de atrás hacia adelante.
//
// TODO(tú) 2 · statusRecorder: envuelve http.ResponseWriter para saber qué
//   status se respondió (Logging lo necesita).
//   - Embebe http.ResponseWriter en un struct y sobrescribe WriteHeader.
//   - Trampa 1: si el handler nunca llama WriteHeader y solo hace Write, el
//     status es 200 implícito. ¿Dónde lo capturas? (sobrescribe también Write,
//     o inicializa el campo con 200).
//   - Trampa 2: al envolver, el struct pierde las interfaces opcionales del
//     original (http.Flusher, etc.). Desde Go 1.20 basta con un método
//     Unwrap() http.ResponseWriter para que http.NewResponseController las
//     encuentre. Agrégalo.
//   - Opcional: cuenta los bytes escritos (útil en el log).
//
// TODO(tú) 3 · Logging(logger *slog.Logger) Middleware.
//   Un log por request DESPUÉS de atender: method, path, status, duration
//   (time.Since). Nivel: Info para < 500, Error para >= 500 (pista: logger.Log
//   con un slog.Level calculado, en vez de un if con dos llamadas).
//   Nunca registres el cuerpo ni el header Authorization (ahí viajará el JWT).
//   ¿Por qué recibir el logger como parámetro y no usar slog.Default()?
//   (piensa en la prueba).
//
// TODO(tú) 4 · Recover(logger *slog.Logger) Middleware.
//   defer + recover(): si el handler hace panic → log con el valor del panic
//   y el stack (runtime/debug.Stack()), y responde 500 con APIError
//   reutilizando WriteError (¿qué error le pasas? que NO filtre el valor del
//   panic al cliente).
//   - Trampa 1: http.ErrAbortHandler es un panic "a propósito" que usa la
//     stdlib para cortar una respuesta. Ese NO se atrapa: vuelve a hacer
//     panic(rec) para que net/http lo maneje.
//   - Trampa 2: si el handler ya escribió algo antes del panic, el status ya
//     salió y no puedes mandar otro. No intentes arreglarlo, solo entiende
//     por qué (pregunta para el PR).
//   - ¿Quién va por fuera, Logging o Recover? Si Recover va por fuera, ¿el
//     log de Logging verá el 500? Responde en el PR con el orden que elegiste.
//
// TODO(tú) 5 · Usa la cadena en cmd/api/main.go (newServer): el mux envuelto
//   con Chain(mux, …). Health debe seguir pasando sus pruebas.
//
// 📚 Antes de empezar: `go doc net/http.ResponseController`,
// `go doc net/http.ErrAbortHandler` y https://go.dev/blog/defer-panic-and-recover.
