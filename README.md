# nexora-api-go

Migración a **Go** de [`nexora-api`](https://github.com/1franky/nexora-api) (Kotlin + Spring Boot),
el backend de Nexora, una plataforma de finanzas personales.

Es, a la vez, un **proyecto de aprendizaje de Go**: el API se reescribe módulo por módulo,
de lo más simple a lo más complejo, con cada tarea revisada en un PR y evaluada con una rúbrica.

```text
nexora-web      ──┐
nexora-android  ──┼──►  nexora-api (Kotlin)  ──►  PostgreSQL
watch-companion ──┘     nexora-api-go (Go)   ──►  (misma base, mismo contrato)
```

La meta final: que `nexora-api-go` reemplace a `nexora-api` **sin que ningún cliente lo note**:
mismo esquema de base de datos, mismo contrato OpenAPI, mismas reglas de negocio.

## Estado

🚧 En construcción — ver el progreso en [`docs/TAREAS.md`](docs/TAREAS.md).

## Documentación

| | |
|---|---|
| 🗺️ [Guía de migración](docs/GUIA-MIGRACION.md) | Ruta de aprendizaje, stack, arquitectura, cómo trabajamos |
| ✅ [Tareas](docs/TAREAS.md) | Lista de tareas por módulo con criterios de aceptación |
| 📊 [Evaluación](docs/EVALUACION.md) | Rúbrica de revisión y bitácora de calificaciones |
| 🔍 [Análisis del API Kotlin](docs/ANALISIS-API-KOTLIN.md) | Qué hace el API actual y trampas de compatibilidad |
| 🧪 [Datos de prueba](docs/DATOS-DE-PRUEBA.md) | Usuarios, ids y escenarios de la base de Docker |
| 📜 [Contrato OpenAPI](docs/contrato/openapi-v1.yaml) | La fuente de verdad de `/api/v1` |

## Arranque rápido

Requisitos: Docker Desktop, Go (última estable), `golangci-lint` v2, `golang-migrate`, `jq`.

```bash
brew install go golangci-lint golang-migrate jq

cp .env.example .env
make db-up          # Postgres en localhost:5433 con esquema + datos de prueba
make db-psql        # explorar la base
make run            # el API en http://localhost:3015 (a partir de la tarea M00-T03)
make check          # formato + vet + lint + pruebas (lo mismo que el CI)
make help           # todos los comandos
```

Usuarios de prueba (contraseña `Nexora123!`): `ana@nexora.test`, `beto@nexora.test`,
`carla@nexora.test` (deshabilitada).

### Comparar contra el API de Kotlin

La base de Docker es 100 % compatible con el API original. Si tienes `nexora-api` clonado al
lado de este repo:

```bash
make kotlin-up                                   # Kotlin en :3005, misma base
./scripts/paridad.sh GET /api/v1/categories      # diff Kotlin vs Go
```

## Puertos

| Servicio | Puerto |
|---|---|
| API Go (desarrollo) | 3015 |
| API Kotlin de referencia | 3005 |
| PostgreSQL | 5433 (solo `127.0.0.1`) |
| Adminer (opcional, `make db-tools`) | 8081 |

## Flujo de trabajo

1. Toma la siguiente tarea de [`docs/TAREAS.md`](docs/TAREAS.md).
2. `git switch -c tarea/M03-T02-registro`
3. Programa, prueba, `make check`.
4. Abre un PR a `main` (la plantilla trae el checklist).
5. Pide la revisión; corrige; mergea con *squash*; marca la tarea.

Detalles en la [guía](docs/GUIA-MIGRACION.md#1-cómo-vamos-a-trabajar).

## Estructura

```text
cmd/api/            punto de entrada (lo creas en M00-T03)
internal/           código del API (por módulo de negocio)
db/migrations/      esquema: mismas migraciones que Flyway en nexora-api (formato golang-migrate)
db/seed/            datos de prueba
db/init/            script que Docker corre al crear la base
docs/               guía, tareas, evaluación, análisis, contrato
scripts/            utilidades (paridad con Kotlin)
katas/              ejercicios de práctica fuera del API
```
