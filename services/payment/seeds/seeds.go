// Package seeds embeds the seed files of the service, one per slice
// (<slice>.sql, idempotent). `<svc> seed` runs them in name order.
package seeds

import "embed"

// FS holds the seed files; only *.sql entries are executed.
//
//go:embed *
var FS embed.FS
