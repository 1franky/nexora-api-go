// Package db embebe las migraciones SQL (las mismas que Flyway aplica en
// nexora-api) para que cualquier paquete, o el binario, las use sin depender
// del directorio actual.
package db

import "embed"

// Migrations contiene db/migrations/*.sql. Úsalo con el source iofs de
// golang-migrate: iofs.New(db.Migrations, "migrations").
//
// [Asistida M03-T01] Se eligió go:embed y no runtime.Caller: `go test` corre en
// el directorio de cada paquete, y una ruta relativa funcionaría desde un
// paquete y fallaría desde otro. Con embed, los .sql viajan dentro del
// ejecutable de pruebas.
//
//go:embed migrations/*.sql
var Migrations embed.FS
