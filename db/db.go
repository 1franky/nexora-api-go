// Package db embebe las migraciones SQL (las mismas que Flyway aplica en
// nexora-api) para que cualquier paquete, o el binario, las use sin depender
// del directorio actual.
package db

import "embed"

// Migrations contiene db/migrations/*.sql. Úsalo con el source iofs de
// golang-migrate: iofs.New(db.Migrations, "migrations").
//
//go:embed migrations/*.sql
var Migrations embed.FS
