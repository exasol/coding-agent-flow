package codex

import (
	"bytes"
	_ "embed"
)

//go:embed stop_hook_definition.json
var stopHookDefinition []byte

// StopHookDefinition returns an independent copy of the Codex Stop Hook Definition
func StopHookDefinition() []byte {
	// [impl -> dsn~codex-stop-hook-definition~1]
	return bytes.Clone(stopHookDefinition)
}
