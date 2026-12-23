# Evaluación

Cómo reviso cada PR y cómo vas avanzando de nivel.

## 1. Proceso de revisión

Cuando me digas **"revisa el PR #N"**:

1. Leo la tarea en `TAREAS.md` y el diff completo (`gh pr diff N`).
2. Bajo la rama y corro `make check` y, si aplica, `scripts/paridad.sh` contra Kotlin.
3. Dejo comentarios en el PR (como comentario de revisión; al ser tu propio repo, GitHub no me
   deja "aprobar" ni "pedir cambios", así que el veredicto va en el texto):
   - 🔴 **Bloqueante** — bug, regla de negocio incumplida, rompe paridad o seguridad. Hay que corregir.
   - 🟡 **Sugerencia** — más idiomático, más claro o más simple. Corrígelo o defiende tu versión.
   - 🟢 **Bien hecho** — lo que vale la pena repetir.
   - 📚 **Para aprender** — explicación de un concepto de Go relacionado (no requiere acción).
4. Califico con la rúbrica (abajo) y dejo la nota en el PR.
5. Cuando lo mergeas, la registro en la bitácora de este archivo.

Re-revisión: cuando corrijas, dime "listo #N" y reviso solo lo que cambió. La nota final es la
de la última revisión, pero la bitácora guarda cuántas rondas hicieron falta.

## 2. Rúbrica (por PR)

Cinco criterios, cada uno de **1 a 4**. Total máximo: **20**.

| Criterio | 1 — Inicial | 2 — En progreso | 3 — Sólido | 4 — Ejemplar |
|---|---|---|---|---|
| **Correctitud** | No cumple los criterios de aceptación | Cumple el camino feliz, fallan casos borde | Cumple todo; paridad OK | Además encontró/documentó casos que Kotlin no cubría |
| **Go idiomático** | Kotlin escrito con sintaxis de Go | Funciona pero pelea con el lenguaje (getters, herencia simulada, `panic`) | Nombres, paquetes, errores e interfaces al estilo Go | Código que podría estar en la stdlib |
| **Manejo de errores** | Errores ignorados (`_ =`) o `panic` | Se propagan pero sin contexto | Envueltos con `%w` y contexto útil; traducidos bien a HTTP | Además los mensajes ayudan a depurar sin filtrar datos internos |
| **Pruebas** | Sin pruebas | Solo camino feliz | Tabla con casos borde; integración donde hay BD | Pruebas que documentan el comportamiento; reloj/red falsos; `-race` |
| **Diseño y legibilidad** | Difícil de seguir | Funciones largas, responsabilidades mezcladas | Capas claras (handler/servicio/repo), funciones cortas | Simple de verdad: nada sobra, nada falta |

Penalizaciones (se restan del total):

- −2 si `make check` estaba en rojo al pedir la revisión.
- −2 si el PR mezcla varias tareas.
- −2 si se mergea sin pedir revisión (la revisión se hace igual, después del merge).
- La tarea se marca **asistida** (sin penalización numérica) si te di la solución en lugar de pistas.

## 3. Niveles

Tu nivel sale del promedio de las últimas 5 notas y de las revisiones de cierre de módulo.

| Nivel | Promedio | Qué significa |
|---|---|---|
| 🌱 Gopher aprendiz | < 10 | Estás aprendiendo la sintaxis |
| 🌿 Gopher junior | 10 – 13 | Escribes Go que funciona |
| 🌳 Gopher intermedio | 14 – 16 | Escribes Go que otros gophers entienden sin esfuerzo |
| 🏔️ Gopher senior | 17 – 18 | Diseñas paquetes e interfaces con criterio |
| 🚀 Gopher experto | ≥ 19 | Tu código enseña |

## 4. Revisión de cierre de módulo

Al terminar cada módulo te hago:

- 3–5 preguntas conceptuales sobre lo nuevo del módulo (ej. *"¿qué pasa si no llamas
  `rows.Close()`?"*), respondidas en el chat sin ver la documentación.
- Una **kata** de 15–30 min, independiente de Nexora, en `katas/<módulo>/`.

Se califica de 0 a 10 y se registra abajo.

## 5. Bitácora

### PRs

| Fecha | Tarea | PR | Rondas | Corr. | Idiom. | Errores | Pruebas | Diseño | Total | Notas |
|---|---|---|---|---|---|---|---|---|---|---|
| 2026-12-03 | M00-T01 + T03 + T04 | [#1](https://github.com/1franky/nexora-api-go/pull/1) | 1 | 3 | 3 | n/a | n/a | 3 | 9/12 → **15/20** | Respuestas SQL correctas. Mejorar: buscar por id (no por nombre), comentario de paquete descriptivo, llenar ID y "Qué aprendí" en el PR |
| 2026-12-04 | M01-T01 | [#2](https://github.com/1franky/nexora-api-go/pull/2) | 1 | 3 | 3 | 3 | 2 | 3 | **14/20** · asistida | Mergeado sin corregir la ronda 1. Deuda: `CustomValues` usa valores iguales al default (6 de 7 mutaciones sobreviven), falta caso de varios errores, TTL 0, puerto 65535, APP_ENV=prod, decidir CORS `" , ,"` |
| 2026-12-07 | M01-T02 | [#3](https://github.com/1franky/nexora-api-go/pull/3) | 2 | 3 | 3 | 3 | 3 | 3 | 15 − 2 = **13/20** · asistida | Pruebas detectan 8/8 mutaciones (gran avance vs #2). −2: `make check` en rojo al pedir revisión (revive en `Register`, ya avisado). Ronda 2 la corrigió Claude a petición (noctx, fila HEAD, descripción del PR). Paridad de Content-Type pendiente (Docker caído) |
| 2026-12-07 | M01-T03 | [#4](https://github.com/1franky/nexora-api-go/pull/4) | 1 | 2 | 4 | 3 | 3 | 3 | **15/20** · asistida | Primer PR con `make check` verde. Código muy idiomático (`runApp` contra exitAfterDefer, `WithoutCancel`, canal con buffer). Correctitud 2: mergeado SIN la explicación de `NotifyContext`/goroutine que exige la tarea (3.er PR con descripción vacía). Pruebas corregidas por Claude |
| 2026-12-08 | M02-T01 | [#6](https://github.com/1franky/nexora-api-go/pull/6) | 2 | 3 | 3 | 4 | 3 | 3 | **16/20** · no asistida | Primer PR sin ayuda en el código. Buen diseño Is/As, `Message` seguro y prueba de cada rama de `Error()`. Pendiente: probar el mensaje de las variantes `…f` (la mutación sobrevive) y las 2 explicaciones del PR (pegó el texto de la revisión) |
| 2026-12-08 | M02-T02 | [#7](https://github.com/1franky/nexora-api-go/pull/7) | 2 | 3 | 3 | 4 | 3 | 3 | **16/20** · asistida | Buen `resolveError` y 500 sin filtrar (el error real va al log). Pruebas con ayuda de Gemini (declarado) y ronda 2 corregida por Claude a petición (orden exacto de campos, `captureLogs` para el slog del 500). No atendió: restos del esqueleto, referencia `APIError.kt` rota en docs (los limpió Claude), descripción del PR (ID vacío, `[x ]`, sin respuesta a la pregunta de diseño) |
| 2026-12-09 | M02-T03 | [#8](https://github.com/1franky/nexora-api-go/pull/8) | 0 | 3 | 3 | 4 | 3 | 3 | 16 − 2 = **14/20** · no asistida | Mergeado sin revisión y con la plantilla vacía (−2 a petición del autor; revisión post-merge). Buen mapeo con `errors.As` y lo desconocido termina en 500 con `%w`, probado con `failingReader`. Deuda: la prueba del límite se calcula con `maxBodyBytes` (sobreviven 3 mutaciones del límite), la fila de "sintaxis" es en realidad `ErrUnexpectedEOF` y falta el mensaje para cuerpo no-objeto (`[1,2]`). Deuda saldada por Claude a petición en [#9](https://github.com/1franky/nexora-api-go/pull/9) |
| 2026-12-09 | M02-T04 | [#10](https://github.com/1franky/nexora-api-go/pull/10) | 2 | 3 | 3 | 4 | 3 | 3 | **16/20** · asistida | Valor cero útil, `Err()` sin nil tipado y con copia del slice (no pedido), `httpx` → `validate` en la dirección correcta, buenos bordes (NaN, `Ana <…>`). Ronda 1: `Pattern` duplicaba el error y fallaba con alternancias, y había 90 líneas de un grep y del prompt de la terminal pegadas en el archivo. Ronda 2 corregida por Claude a petición (`MustPattern` con `^(?:…)$`, `TestParityWithKotlin`). Sin responder: método genérico vs función libre y la dirección de dependencias |
| 2026-12-10 | M02-T05 | [#11](https://github.com/1franky/nexora-api-go/pull/11) | 2 | 3 | 3 | 4 | 4 | 3 | 17 − 2 = **15/20** · asistida | Primeras pruebas con 4: traza exacta de `Chain`, `Authorization` fuera del log, `ErrAbortHandler` propagado, servidor vivo tras un panic (8/9 mutaciones). `statusRecorder` con `Unwrap` y logger inyectado en `main`. Respondió bien las 2 preguntas de diseño. −2: `make check` en rojo por `wrapcheck` (lo reportó con honestidad; la solución era un `//nolint` con razón, no tocar el `.yml`). Ronda 2 corregida por Claude a petición (`newHandler` + prueba del orden, un solo log por panic). Claude se equivocó al sugerir quitar el `ctx` del defer (`contextcheck` lo exige) |
| 2026-12-15 | M03-T01 | [#13](https://github.com/1franky/nexora-api-go/pull/13) → [#14](https://github.com/1franky/nexora-api-go/pull/14) | 1 | 3 | 3 | 3 | 3 | 3 | 15 − 2 = **13/20** · asistida | Suyo: `Connect` con ping, timeout y `pool.Close()` si falla, error sin la URL, `pool.Close` después del `Shutdown`, interfaz en health y 503 DOWN. Dejó las pruebas sin compilar (firmas nuevas). Claude terminó a petición: `dbtest` con testcontainers, migraciones con `go:embed`, pruebas de `Connect` y health (6/6 mutaciones). −2: entró a `main` sin revisión, dentro del #14 (la rama de T02 salía de la de T01; #13 se cerró). Borró otra vez comentarios que explicaban decisiones |
| 2026-12-17 | M03-T02 | [#15](https://github.com/1franky/nexora-api-go/pull/15) | 2 | 3 | 3 | 3 | 3 | 4 | **16/20** · no asistida | Capas en archivos (dto/model/repository/service/handler; el reparto lo movió Claude a petición, sin tocar lógica). Iniciativa propia: `userCreator` declarada por el handler; `appDB` compone `health.Database` + `users.Database`. INSERT + 23505 → 409 con la razón correcta (carrera), >72 bytes → 400 tras detectar que Kotlin da 401 (bug documentado). Pruebas por capa + integración con `dbtest`: 12/13 mutaciones (la de `Truncate` solo sobrevive en macOS por la resolución del reloj). Login en Kotlin con usuario de Go: 200. Costó varias rondas de pistas (`fmt.Errorf` descartado, `pkg/errors`, `wantErr bool`). La pista del email con espacios del esqueleto era errónea (de Claude). Sin atender: título, explicar 72 bytes/`appDB`/`Truncate` en el PR; volvió a borrar un comentario explicativo |
| 2026-12-18 | M03-T03 | [#16](https://github.com/1franky/nexora-api-go/pull/16) | 1 | 3 | 3 | 4 | 4 | 3 | **17/20** · no asistida | Tarea ampliada (lo original quedó en #15). `userRepository` movida al servicio y con solo `Save` (bien justificado); `FindByEmail` con `lower()` sobre el índice, `ErrNoRows` → `(user{}, false, nil)` sin filtrar `pgx`; reloj inyectado con `newUserService` y `panic` ante nil; doble en memoria con `map`. Prueba de integración determinista (hora fija en µs) y comparación del struct completo igualando fechas solo si son `Equal` (idea propia). 7/7 mutaciones, incluida "sin `Truncate`" ya en macOS. Tropiezos: map nil y `now` nil en pruebas armadas a mano. Explicaciones superficiales (la 1 repite la regla del TODO; la 3 dice qué hace el `panic`, no por qué); prefirió no reescribirlas para subir a 18. Título del PR sin formato |

### Cierres de módulo

| Fecha | Módulo | Preguntas | Kata | Nota | Comentario |
|---|---|---|---|---|---|
| 2026-12-08 | M01 · Hola HTTP | 5.5/10 | 9/10 ([#5](https://github.com/1franky/nexora-api-go/pull/5)) | **7.3/10** | Kata excelente: buffer `len(tareas)` contra leaks, `select` sobre el ctx de quien llama. Preguntas flojas al EXPLICAR (por qué la goroutine, qué pasa sin buffer, `Fatalf` en goroutines): sabe hacerlo, le cuesta explicarlo |
| 2026-12-15 | M02 · Plataforma HTTP | 8.75/10 | 9/10 ([#12](https://github.com/1franky/nexora-api-go/pull/12)) | **8.9/10** | Preguntas mucho mejor que en M01: nil con tipo y panic en goroutine exactos. Faltó precisión en `%v` (`Is` da false) y en por qué envolver ResponseWriter (no expone el status) y `Unwrap`. Kata correcta e idiomática a la primera; −1 por borrar comentarios de revisión en 5 archivos ajenos a la kata |
| 2026-12-22 | M03 · Base de datos + Usuarios | 7.75/10 | 8/10 ([#17](https://github.com/1franky/nexora-api-go/pull/17)) | **7.9/10** | Kata correcta a la primera (mutex sin retenerlo durante `Load`, mismo criterio `>=` en `Get` y `Purge`, `New` inicializa el map); −1 por CI/`make check` en rojo (doc comment de `LoaderFunc.Load`). Preguntas: muy buena la 3 (quién traduce `ErrNoRows`); a medias la 4 (no explicó por qué sobrevivía en macOS) y la 5 (faltó el paso a paso A/B de la carrera); la 1 sin nombrar la satisfacción implícita. Estilo de 3–5 distinto al habitual; se le pidió declarar si usó asistente |

### Nivel actual

🌳 **Gopher intermedio** — promedio 15.4/20 en las últimas 5 entregas (16, 15, 13, 16, 17). #15 y #16 seguidos sin pedir que Claude termine el código, con 4 en Diseño (#15) y en Errores y Pruebas (#16): ya propone interfaces y pruebas deterministas por su cuenta. El cierre de M02 (8.9) mejora claramente al de M01 (7.3). Lo que frena: explicar el *porqué* por escrito (en #16 repitió las reglas en lugar de razonarlas), mergear sin revisión (#8, #14) y los PRs asistidos (2 de los últimos 5).

Nota: los criterios que no aplican a una tarea se marcan *n/a* y el total se escala a 20.
