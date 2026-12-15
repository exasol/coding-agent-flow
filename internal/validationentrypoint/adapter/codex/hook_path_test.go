package codex

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/exasol/coding-agent-flow/internal/global"
)

// TestUserStopHookConfigurationPathUsesCodexHome checks the explicit Codex home location.
//
//   - CODEX_HOME points to a temporary directory.
//   - The selected configuration is hooks.json inside that directory.
//   - No real user configuration is accessed.
//
// [utest -> dsn~codex-stop-hook-installation~1]
func TestUserStopHookConfigurationPathUsesCodexHome(t *testing.T) {
	codexHome := t.TempDir()
	t.Setenv("CODEX_HOME", codexHome)

	configurationPath, err := UserStopHookConfigurationPath()

	if err != nil {
		t.Fatal(err)
	}

	expected := filepath.Join(codexHome, "hooks.json")
	if configurationPath != expected {
		t.Fatalf("configuration path: got %q, want %q", configurationPath, expected)
	}
}

// TestUserStopHookConfigurationPathUsesDefaultCodexDirectory checks the default user location.
//
//   - CODEX_HOME is unset.
//   - The configuration path uses the current user's .codex directory.
//   - The test resolves only the path and does not access the real configuration.
//
// [utest -> dsn~codex-stop-hook-installation~1]
func TestUserStopHookConfigurationPathUsesDefaultCodexDirectory(t *testing.T) {
	t.Setenv("CODEX_HOME", "")

	userHome, err := os.UserHomeDir()
	if err != nil {
		t.Fatal(err)
	}

	configurationPath, err := UserStopHookConfigurationPath()
	if err != nil {
		t.Fatal(err)
	}

	expected := filepath.Join(userHome, ".codex", "hooks.json")
	if configurationPath != expected {
		t.Fatalf("configuration path: got %q, want %q", configurationPath, expected)
	}
}

// TestProjectStopHookConfigurationPathUsesTargetProject checks the project configuration location.
//
//   - The caller provides an already discovered Target Project.
//   - The configuration is placed inside the project's .codex directory.
//   - Path calculation does not access the filesystem.
//
// [utest -> dsn~codex-stop-hook-installation~1]
func TestProjectStopHookConfigurationPathUsesTargetProject(t *testing.T) {
	projectRoot := t.TempDir()
	targetProject := global.NewTargetProject(projectRoot)

	configurationPath := ProjectStopHookConfigurationPath(targetProject)

	expected := filepath.Join(projectRoot, ".codex", "hooks.json")
	if configurationPath != expected {
		t.Fatalf("configuration path: got %q, want %q", configurationPath, expected)
	}
}
