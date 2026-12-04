#!/bin/sh
# Se ejecuta UNA sola vez, cuando el volumen de Postgres está vacío
# (docker-entrypoint-initdb.d). Para volver a correrlo: `make db-reset`.
#
# 1. Aplica las migraciones de db/migrations en orden (las mismas que Flyway
#    aplica en nexora-api, copiadas tal cual: el esquema es idéntico).
# 2. Registra la versión en schema_migrations, la tabla que usa
#    golang-migrate, para que `migrate up` no intente re-aplicarlas.
# 3. Carga los datos de prueba (db/seed/seed.sql).
set -eu

PSQL="psql -v ON_ERROR_STOP=1 --username $POSTGRES_USER --dbname $POSTGRES_DB --quiet"

last_version=0
for f in /migrations/*.up.sql; do
    echo "==> Migración $(basename "$f")"
    $PSQL -f "$f"
    last_version=$(basename "$f" | cut -d_ -f1 | sed 's/^0*//')
done

$PSQL <<SQL
CREATE TABLE IF NOT EXISTS schema_migrations (
    version BIGINT  NOT NULL PRIMARY KEY,
    dirty   BOOLEAN NOT NULL
);
INSERT INTO schema_migrations (version, dirty) VALUES ($last_version, false);
SQL

echo "==> Datos de prueba"
$PSQL -f /seed/seed.sql
echo "==> Listo: esquema v$last_version + datos de prueba"
