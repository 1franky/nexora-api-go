# Cierre M03 · Preguntas

Responde con tus palabras, como se lo explicarías a un compañero que viene de
Kotlin/Spring. Cortas y concretas; un ejemplo de tu código vale más que una
definición. Pega las respuestas en la descripción del PR de la kata.

1. **Interfaces del consumidor.** En Kotlin, `UserRepository` la declara el
   módulo de dominio y JPA la implementa con `: JpaRepository`. En Go
   `userRepository` vive en `service.go` y `pgUserRepository` nunca la menciona.
   ¿Qué propiedad del lenguaje permite eso, y qué ganas tú (en pruebas y en
   dependencias entre paquetes) con declararla del lado del servicio y con
   solo los métodos que usa?

2. **Valores cero.** En M03 te tronaron dos pruebas: `assignment to entry in
   nil map` y `nil pointer dereference` al llamar `s.now()`. Explica por qué
   cada una, y por qué `var v validate.Validator` (que tiene un slice) sí
   funciona sin inicializar. ¿Qué haría un `Validator` con un `map` adentro?

3. **"No existe" no es un error.** ¿Por qué `FindByEmail` no devuelve
   `pgx.ErrNoRows` tal cual? ¿Qué capa traduce y a qué? Compara
   `(user, bool, error)` con un centinela `errUserNotFound`: ¿cuál es más
   difícil de usar mal para quien llama, y por qué?

4. **El reloj.** ¿Por qué la mutación "quitar `Truncate`" sobrevivía en tu Mac
   y moría en Linux? ¿Qué cambió al inyectar `now func() time.Time` para que
   muera en cualquier máquina? ¿Por qué `newUserService` hace `panic` con
   `now == nil` en vez de devolver un `error`?

5. **INSERT + 23505.** Describe paso a paso (petición A, petición B) cómo dos
   registros simultáneos con el mismo email pasarían el `SELECT` previo de
   Kotlin. Y: ¿por qué ninguna prueba con `fakeDatabase` detectó los
   argumentos del INSERT invertidos, pero `TestRegister_OK` sí?
