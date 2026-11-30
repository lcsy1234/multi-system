// Package migration embeds goose migration files so the migrate binary can
// run without shipping SQL files separately.
package migration

import "embed"

//go:embed *.sql
var FS embed.FS

// Dir is the directory inside FS that contains the migration files.
const Dir = "."
