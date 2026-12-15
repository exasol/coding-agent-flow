package codexstophookinstaller

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/exasol/coding-agent-flow/internal/validationentrypoint/adapter/codex"
	"github.com/exasol/coding-agent-flow/test/acceptance"
)

var cafBinary string

func TestMain(m *testing.M) {
	binary, cleanup, err := acceptance.BuildCAF()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	cafBinary = binary
	code := m.Run()
	cleanup()
	os.Exit(code)
}

// TestCAFInstallHooksInstallsInUserConfiguration proves the user-scope installation scenario.
//
//   - The test runs the compiled CAF binary.
//   - The binary is made available on PATH.
//   - CODEX_HOME points to a temporary directory.
//   - The installed hooks.json contains the versioned Stop Hook.
//
// [at -> scn~codex-stop-hook-installer_user-scope~1]
// [itest -> dsn~codex-stop-hook-installation~1]
func TestCAFInstallHooksInstallsInUserConfiguration(t *testing.T) {
	codexHome := t.TempDir()
	t.Setenv("CODEX_HOME", codexHome)
	addCAFBinaryToPath(t)

	exitCode, stdout, stderr := runCAF(
		t,
		t.TempDir(),
		"",
		"install",
		"hooks",
		"--agent",
		"codex",
	)

	if exitCode != 0 || stderr != "" {
		t.Fatalf("got exit %d and stderr %q", exitCode, stderr)
	}
	if !strings.Contains(stdout, "installed") {
		t.Fatalf("unexpected stdout: %q", stdout)
	}

	content, err := os.ReadFile(filepath.Join(codexHome, "hooks.json"))
	if err != nil {
		t.Fatal(err)
	}

	var expected, actual any
	if err := json.Unmarshal(codex.StopHookDefinition(), &expected); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(content, &actual); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(actual, expected) {
		t.Fatalf("installed configuration: got %v, want %v", actual, expected)
	}
}

// TestCAFInstallHooksPreservesExistingConfiguration proves configuration preservation.
//
//   - The existing configuration contains an unrelated setting and hook.
//   - The compiled CAF binary installs the Stop Hook.
//   - Existing values remain present in the resulting configuration.
//
// [at -> scn~codex-stop-hook-installer_preserve-configuration~1]
func TestCAFInstallHooksPreservesExistingConfiguration(t *testing.T) {
	codexHome := t.TempDir()
	configurationPath := filepath.Join(codexHome, "hooks.json")
	existing := []byte(`{
                "theme": "dark",
                "hooks": {
                        "PreToolUse": [
                                {"hooks": [{"type": "command", "command": "existing-check"}]}
                        ]
                }
        }`)
	expected := []byte(`{
                "theme": "dark",
                "hooks": {
                        "PreToolUse": [
                                {"hooks": [{"type": "command", "command": "existing-check"}]}
                        ],
                        "Stop": [
                                {"hooks": [{"type": "command", "command": "caf validate --agent codex"}]}
                        ]
                }
        }`)

	if err := os.WriteFile(configurationPath, existing, 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("CODEX_HOME", codexHome)
	addCAFBinaryToPath(t)

	exitCode, _, stderr := runCAF(
		t,
		t.TempDir(),
		"",
		"install",
		"hooks",
		"--agent",
		"codex",
	)
	if exitCode != 0 || stderr != "" {
		t.Fatalf("got exit %d and stderr %q", exitCode, stderr)
	}

	content, err := os.ReadFile(configurationPath)
	if err != nil {
		t.Fatal(err)
	}

	var expectedValue, actualValue any
	if err := json.Unmarshal(expected, &expectedValue); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(content, &actualValue); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(actualValue, expectedValue) {
		t.Fatalf("installed configuration: got %v, want %v", actualValue, expectedValue)
	}
}

// TestCAFInstallHooksInstallsInProjectConfiguration proves the project-scope installation scenario.
//
//   - The working directory is nested inside a configured Target Project.
//   - The compiled CAF binary discovers the Target Project.
//   - Project scope installs hooks.json in the Target Project's .codex directory.
//
// [at -> scn~codex-stop-hook-installer_project-scope~1]
func TestCAFInstallHooksInstallsInProjectConfiguration(t *testing.T) {
	projectRoot := t.TempDir()
	if err := os.WriteFile(filepath.Join(projectRoot, ".caf.yaml"), []byte("version: 1\nvalidators: []\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	workingDirectory := filepath.Join(projectRoot, "nested")
	if err := os.Mkdir(workingDirectory, 0o700); err != nil {
		t.Fatal(err)
	}
	addCAFBinaryToPath(t)

	exitCode, stdout, stderr := runCAF(
		t,
		workingDirectory,
		"",
		"install",
		"hooks",
		"--agent",
		"codex",
		"--scope",
		"project",
	)

	if exitCode != 0 || stderr != "" {
		t.Fatalf("got exit %d and stderr %q", exitCode, stderr)
	}
	if !strings.Contains(stdout, "installed") {
		t.Fatalf("unexpected stdout: %q", stdout)
	}

	content, err := os.ReadFile(filepath.Join(projectRoot, ".codex", "hooks.json"))
	if err != nil {
		t.Fatal(err)
	}

	var expected, actual any
	if err := json.Unmarshal(codex.StopHookDefinition(), &expected); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(content, &actual); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(actual, expected) {
		t.Fatalf("installed configuration: got %v, want %v", actual, expected)
	}
}

// TestCAFInstallHooksDoesNotDuplicateInstalledHook proves idempotent installation.
//
//   - The first command installs the Stop Hook.
//   - The second command succeeds and reports that it is already installed.
//   - The configuration remains byte-for-byte unchanged.
//   - The CAF command appears exactly once.
//
// [at -> scn~codex-stop-hook-installer_idempotent~1]
func TestCAFInstallHooksDoesNotDuplicateInstalledHook(t *testing.T) {
	codexHome := t.TempDir()
	configurationPath := filepath.Join(codexHome, "hooks.json")
	t.Setenv("CODEX_HOME", codexHome)
	addCAFBinaryToPath(t)

	firstExit, _, firstStderr := runCAF(t, t.TempDir(), "", "install", "hooks", "--agent", "codex")
	if firstExit != 0 || firstStderr != "" {
		t.Fatalf("first installation: exit %d, stderr %q", firstExit, firstStderr)
	}

	before, err := os.ReadFile(configurationPath)
	if err != nil {
		t.Fatal(err)
	}

	secondExit, secondStdout, secondStderr := runCAF(t, t.TempDir(), "", "install", "hooks", "--agent", "codex")
	if secondExit != 0 || secondStderr != "" {
		t.Fatalf("second installation: exit %d, stderr %q", secondExit, secondStderr)
	}
	if !strings.Contains(secondStdout, "already installed") {
		t.Fatalf("unexpected stdout: %q", secondStdout)
	}

	after, err := os.ReadFile(configurationPath)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(after, before) {
		t.Fatal("expected the configuration to remain byte-for-byte unchanged")
	}
	if count := strings.Count(string(after), "caf validate --agent codex"); count != 1 {
		t.Fatalf("CAF command count: got %d, want 1", count)
	}
}

// TestCAFInstallHooksKeepsConfigurationWhenCAFIsUnavailable proves fail-safe installation.
//
//   - PATH contains no caf executable.
//   - The selected configuration contains existing settings.
//   - Installation returns a tool failure and a clear error.
//   - The existing configuration remains byte-for-byte unchanged.
//
// [at -> scn~codex-stop-hook-installer_caf-unavailable~1]
func TestCAFInstallHooksKeepsConfigurationWhenCAFIsUnavailable(t *testing.T) {
	codexHome := t.TempDir()
	configurationPath := filepath.Join(codexHome, "hooks.json")
	existing := []byte(`{"theme":"dark"}`)
	if err := os.WriteFile(configurationPath, existing, 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("CODEX_HOME", codexHome)
	t.Setenv("PATH", t.TempDir())

	exitCode, stdout, stderr := runCAF(t, t.TempDir(), "", "install", "hooks", "--agent", "codex")

	if exitCode != 2 || stdout != "" {
		t.Fatalf("got exit %d and stdout %q", exitCode, stdout)
	}
	if !strings.Contains(stderr, "caf command is not available on PATH") {
		t.Fatalf("unexpected stderr: %q", stderr)
	}
	if !strings.Contains(stderr, "E-CAF-18") {
		t.Fatalf("stderr has no stable error code: %q", stderr)
	}

	content, err := os.ReadFile(configurationPath)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(content, existing) {
		t.Fatal("expected the configuration to remain byte-for-byte unchanged")
	}
}

// addCAFBinaryToPath makes the compiled acceptance-test binary discoverable by the installed hook command.
func addCAFBinaryToPath(t *testing.T) {
	t.Helper()
	path := filepath.Dir(cafBinary)
	if existingPath := os.Getenv("PATH"); existingPath != "" {
		path += string(os.PathListSeparator) + existingPath
	}
	t.Setenv("PATH", path)
}

func runCAF(t *testing.T, directory, input string, arguments ...string) (int, string, string) {
	return acceptance.RunCAF(t, cafBinary, directory, input, arguments...)
}
