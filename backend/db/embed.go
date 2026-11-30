// Package db embeds SQL migrations (and later seed data) into the binary.
package db

import (
	"embed"
	"io/fs"
)

//go:embed migrations/*.sql
var migrationsFS embed.FS

// Migrations is rooted at the migrations directory, as goose expects.
var Migrations, _ = fs.Sub(migrationsFS, "migrations")
