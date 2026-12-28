# Atajos de desarrollo. `make help` lista todo.
SHELL := /bin/bash

# Variables de .env (si existe) disponibles para los comandos de abajo y para `go run`.
-include .env
export

DATABASE_URL ?= postgres://nexora:nexora@localhost:5433/nexora?sslmode=disable
JWT_SECRET ?= dev-only-secret-change-me-0123456789-0123456789
NEXORA_SAT_ENCRYPTION_KEY ?= dev-only-sat-key-change-me-0123456789-0123456789
KOTLIN_REPO  ?= ../nexora-api
HAS_GO_MOD   := $(wildcard go.mod)

.DEFAULT_GOAL := help

## —— Go ————————————————————————————————————————————————
.PHONY: run build test test-race fmt vet lint check

run: ## Ejecuta el API (cmd/api)
	go run ./cmd/api

build: ## Compila el binario en bin/nexora-api
	go build -o bin/nexora-api ./cmd/api

test: ## Corre las pruebas
	go test -count=1 ./...

test-race: ## Corre las pruebas con el detector de carreras
	go test -race -count=1 ./...

fmt: ## Formatea el código (gofmt + goimports vía golangci-lint)
	golangci-lint fmt

vet: ## go vet
	go vet ./...

lint: ## golangci-lint
	golangci-lint run

check: ## Lo mismo que corre el CI: formato, vet, lint y pruebas con -race
ifeq ($(HAS_GO_MOD),)
	@echo "Todavía no hay go.mod (tarea M00-T03): nada que revisar."
else
	@test -z "$$(gofmt -l .)" || (echo "Archivos sin formato:"; gofmt -l .; exit 1)
	go vet ./...
	golangci-lint run
	go test -race -count=1 ./...
endif

## —— Base de datos (Docker) ————————————————————————————————
.PHONY: db-up db-down db-reset db-psql db-logs db-tools migrate-version

db-up: ## Levanta Postgres (la primera vez aplica esquema + datos de prueba)
	docker compose up -d --wait postgres

db-down: ## Detiene Postgres (conserva los datos)
	docker compose down

db-reset: ## Borra la base y la vuelve a sembrar desde cero
	docker compose down -v
	docker compose up -d --wait postgres
	@echo "Base lista con datos de prueba frescos."

db-psql: ## Abre psql dentro del contenedor
	docker exec -it nexora-go-postgres psql -U nexora -d nexora

db-logs: ## Logs de Postgres
	docker compose logs -f postgres

db-tools: ## Levanta Adminer en http://localhost:8081
	docker compose --profile tools up -d

migrate-version: ## Versión de migraciones según golang-migrate
	migrate -path db/migrations -database "$(DATABASE_URL)" version

## —— API de referencia en Kotlin (paridad) ———————————————————
.PHONY: kotlin-build kotlin-up kotlin-down

kotlin-build: ## Construye la imagen del API Kotlin desde $(KOTLIN_REPO)
	docker build -t nexora-api-kotlin:local $(KOTLIN_REPO)

kotlin-up: ## API Kotlin en :3005 contra la misma base (Flyway y validación de esquema apagados)
	@docker image inspect nexora-api-kotlin:local >/dev/null 2>&1 || $(MAKE) kotlin-build
	-docker rm -f nexora-kotlin-ref >/dev/null 2>&1
	docker run -d --name nexora-kotlin-ref -p 127.0.0.1:3005:3005 \
		-e SPRING_PROFILES_ACTIVE=dev -e SPRING_FLYWAY_ENABLED=false \
		-e SPRING_JPA_HIBERNATE_DDL_AUTO=none \
		-e DB_URL=jdbc:postgresql://host.docker.internal:5433/nexora \
		-e DB_USERNAME=nexora -e DB_PASSWORD=nexora \
		-e JWT_SECRET="$(JWT_SECRET)" \
		-e NEXORA_SAT_ENCRYPTION_KEY="$(NEXORA_SAT_ENCRYPTION_KEY)" \
		nexora-api-kotlin:local
	@until curl -sf localhost:3005/actuator/health >/dev/null; do \
		if [ "$$(docker inspect -f '{{.State.Running}}' nexora-kotlin-ref 2>/dev/null)" != "true" ]; then \
			echo "El contenedor nexora-kotlin-ref se detuvo; últimas líneas del log:" >&2; \
			docker logs --tail 40 nexora-kotlin-ref >&2; exit 1; \
		fi; \
		sleep 2; \
	done
	@echo "API Kotlin lista en http://localhost:3005"

kotlin-down: ## Detiene el API Kotlin
	-docker rm -f nexora-kotlin-ref

## —— Ayuda ————————————————————————————————————————————————
.PHONY: help
help:
	@grep -hE '^[a-zA-Z_-]+:.*?## ' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-16s\033[0m %s\n", $$1, $$2}'
