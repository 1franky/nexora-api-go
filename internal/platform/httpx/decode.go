package httpx

// [Esqueleto M02-T03] Completa los TODO(tú) y borra este bloque de pistas al terminar.
//
// Objetivo: DecodeJSON lee el cuerpo de un request y lo vuelca en dst.
// Si algo falla, devuelve un error que WriteError ya sabe traducir a
// 400 + APIError (pista: ¿qué constructor de apperr da 400?).
//
// ── Referencia Kotlin (ojo, aquí NO copiamos a Kotlin al pie de la letra) ──
//   - JSON mal formado: Spring lanza HttpMessageNotReadableException y NO
//     tiene handler en GlobalExceptionHandler, así que responde con su propio
//     formato de error (sin message ni fieldErrors). En Go responderemos con
//     APIError: es una mejora deliberada.
//   - Campos desconocidos: Jackson en Spring Boot los IGNORA por defecto.
//     Esta tarea pide rechazarlos (más estricto que Kotlin). Anótalo en el PR:
//     cuando migremos cada endpoint habrá que confirmar que web y android no
//     mandan campos de más, o romperíamos a esos clientes.
//
// ── Mensajes sugeridos (en español, sin detalles internos) ──
//   cuerpo vacío              → "El cuerpo de la solicitud está vacío."
//   JSON mal formado          → "El cuerpo de la solicitud no es un JSON válido."
//   tipo incorrecto           → "El campo \"<campo>\" tiene un tipo inválido."
//   campo desconocido         → "El campo \"<campo>\" no está permitido."
//   cuerpo > 1 MB             → "El cuerpo de la solicitud supera el tamaño máximo de 1 MB."
//   más de un objeto JSON     → "El cuerpo de la solicitud debe contener un solo objeto JSON."
//
// TODO(tú) 1 · Una constante con el límite: 1 MB = 1 << 20 bytes.
//
// TODO(tú) 2 · DecodeJSON. La tarea dice DecodeJSON(r, &dst), pero mira la firma
//   de http.MaxBytesReader: pide un http.ResponseWriter. ¿Para qué lo quiere?
//   (lee su doc). Decide si tu firma lleva w y justifícalo en el PR.
//   Pasos:
//   a) Limita el cuerpo con http.MaxBytesReader.
//   b) json.NewDecoder(...) + DisallowUnknownFields() + Decode(dst).
//   c) Traduce el error de Decode. Con errors.As / errors.Is distingue:
//        *json.SyntaxError, *json.UnmarshalTypeError (tiene .Field),
//        *http.MaxBytesError, io.EOF (cuerpo vacío),
//        io.ErrUnexpectedEOF (JSON cortado: también es "mal formado").
//      El de campo desconocido NO tiene tipo propio: es un error de texto que
//      empieza con `json: unknown field "x"`. Aquí no queda otra que mirar
//      el texto (strings). Saca el nombre del campo para el mensaje.
//      Cualquier otro error: no lo traduzcas a 400 a ciegas. ¿Qué debería
//      pasar con él? (piensa en el 500 de WriteError).
//   d) Trampa: `{"a":1} basura` o `{}{}` se decodifica SIN error con un
//      solo Decode. Haz un segundo Decode y exige io.EOF.
//
// 📚 Antes de empezar: lee la doc de json.Decoder.Decode y de
//   http.MaxBytesReader (`go doc encoding/json.Decoder.Decode`,
//   `go doc net/http.MaxBytesReader`).
