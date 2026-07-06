package scenarios

import "embed"

// Builtins contains the scenarios shipped with the executable.
//
//go:embed builtin/*.json
var Builtins embed.FS
