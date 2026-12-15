package codex

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/exasol/coding-agent-flow/internal/global"
)

// UserStopHookConfigurationPath returns the Codex Stop Hook configuration path for user scope.
//
//   - CODEX_HOME is used when it is configured.
//   - Otherwise, the current user's .codex directory is used.
//   - Failure to determine the user home directory is returned to the caller.
//
// [impl -> dsn~codex-stop-hook-installation~1]
func UserStopHookConfigurationPath() (string, error) {
	if codexHome := os.Getenv("CODEX_HOME"); codexHome != "" {
		return filepath.Join(codexHome, "hooks.json"), nil
	}

	userHome, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("determine user home directory: %w", err)
	}
	return filepath.Join(userHome, ".codex", "hooks.json"), nil
}

// ProjectStopHookConfigurationPath returns the Codex Stop Hook path for project scope.
//
//   - The Target Project must already be discovered by the caller.
//   - The configuration is stored in the project's .codex directory.
//   - This function only calculates the path and does not access the filesystem.
//
// [impl -> dsn~codex-stop-hook-installation~1]
func ProjectStopHookConfigurationPath(targetProject global.TargetProject) string {
	return filepath.Join(targetProject.Path(), ".codex", "hooks.json")
}
