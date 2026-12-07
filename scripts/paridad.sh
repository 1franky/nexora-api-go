#!/usr/bin/env bash
# Compara la respuesta de una ruta entre el API Kotlin (referencia) y el API Go.
#
#   ./scripts/paridad.sh GET /actuator/health              # ruta pública: sin login
#   ./scripts/paridad.sh GET /api/v1/categories
#   ./scripts/paridad.sh GET /api/v1/accounts/summary beto@nexora.test
#   ./scripts/paridad.sh POST /api/v1/categories ana@nexora.test '{"name":"X","type":"EXPENSE"}'
#
# Hace login con el usuario indicado (default: Ana) en AMBAS APIs, pide la misma
# ruta y muestra el diff del status, el Content-Type y el JSON normalizado
# (claves ordenadas, sin `timestamp`).
# Las rutas públicas (/actuator/*, /api/v1/auth/*) van sin login; para forzar una
# petición anónima en cualquier otra ruta, pasa "-" como EMAIL.
# Cuidado: con POST/PUT/DELETE la operación se ejecuta DOS veces (una por API).
#
# Variables: KOTLIN_URL (default http://localhost:3005), GO_URL (default http://localhost:3015).
set -euo pipefail

METHOD=${1:?Uso: $0 MÉTODO RUTA [EMAIL] [CUERPO_JSON]}
PATH_=${2:?Falta la ruta, ej. /api/v1/categories}
EMAIL=${3:-ana@nexora.test}
BODY=${4:-}
PASSWORD=${PASSWORD:-Nexora123!}
KOTLIN_URL=${KOTLIN_URL:-http://localhost:3005}
GO_URL=${GO_URL:-http://localhost:3015}

command -v jq >/dev/null || { echo "Necesitas jq (brew install jq)"; exit 1; }

login() {
    curl -sf "$1/api/v1/auth/login" -H 'Content-Type: application/json' \
        -d "{\"email\":\"$EMAIL\",\"password\":\"$PASSWORD\"}" | jq -r .accessToken
}

call() { # base_url token -> imprime "HTTP status", "Content-Type" y el JSON normalizado
    local out
    out=$(mktemp)
    local args=(-s -o "$out" -w '%{http_code}\n%{content_type}' -X "$METHOD" "$1$PATH_")
    [[ -n "$2" ]] && args+=(-H "Authorization: Bearer $2")
    [[ -n "$BODY" ]] && args+=(-H 'Content-Type: application/json' -d "$BODY")
    local meta
    meta=$(curl "${args[@]}") || { echo "Sin respuesta de $1"; rm -f "$out"; return; }
    echo "HTTP ${meta%%$'\n'*}"
    echo "Content-Type: ${meta#*$'\n'}"
    if [[ -s "$out" ]]; then
        jq -S 'walk(if type == "object" then del(.timestamp) else . end)' "$out" 2>/dev/null \
            || cat "$out"
    fi
    rm -f "$out"
}

kt_token="" go_token=""
if [[ "$EMAIL" == "-" || "$PATH_" == /actuator/* || "$PATH_" == /api/v1/auth/* ]]; then
    EMAIL="anónimo"
else
    kt_token=$(login "$KOTLIN_URL") || { echo "No pude hacer login en Kotlin ($KOTLIN_URL). ¿Corriste make kotlin-up?"; exit 1; }
    go_token=$(login "$GO_URL")     || { echo "No pude hacer login en Go ($GO_URL). ¿Está corriendo make run?"; exit 1; }
fi

if diff -u --label "kotlin $METHOD $PATH_" --label "go $METHOD $PATH_" \
        <(call "$KOTLIN_URL" "$kt_token") <(call "$GO_URL" "$go_token"); then
    echo "✅ Paridad: $METHOD $PATH_ ($EMAIL)"
else
    echo "❌ Diferencias en $METHOD $PATH_ ($EMAIL)"
    exit 1
fi
