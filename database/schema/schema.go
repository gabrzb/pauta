package schema

import "embed"

// Dumps holds the application's schema dumps.
//
//go:embed *
var Dumps embed.FS
