package migration

import "embed"

// Files contains every versioned SQL migration so the migrate command can run
// from a local checkout or from the production container.
//
//go:embed *.sql
var Files embed.FS
