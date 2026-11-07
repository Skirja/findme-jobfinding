// Package migrations embeds the goose migrations of the service
// (timestamp versions, Up and Down sections; ADR-0008).
package migrations

import "embed"

// FS holds the *.sql migration files.
//
//go:embed *.sql
var FS embed.FS
