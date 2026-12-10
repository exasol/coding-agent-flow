package codex

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestInstallStopHookConfigurationCreatesMissingFile checks installation when hooks.json does not exist.
//
//   - The test uses a temporary directory and never changes real user configuration.
//   - The parent .codex directory does not exist initially.
//   - Installation creates hooks.json with the CAF Stop Hook.
//   - The result reports that the configuration changed.
//
// [utest -> dsn~codex-stop-hook-installation~1]
func TestInstallStopHookConfigurationCreatesMissingFile(t *testing.T) {
	configurationPath := filepath.Join(t.TempDir(), ".codex", "hooks.json")

	changed, err := installStopHookConfiguration(configurationPath)

	if err != nil {
		t.Fatal(err)
	}
	if !changed {
		t.Fatal("expected the configuration to change")
	}

	content, err := os.ReadFile(configurationPath)
	if err != nil {
		t.Fatal(err)
	}
	assertJSONEqual(t, "installed configuration", string(StopHookDefinition()), string(content))
}

// TestInstallStopHookConfigurationPreservesExistingFile checks installation into an existing hooks.json.
//
//   - The existing file contains an unrelated setting and hook.
//   - Installation preserves the existing values.
//   - Installation adds the CAF Stop Hook.
//   - The result reports that the configuration changed.
//
// [utest -> dsn~codex-stop-hook-installation~1]
func TestInstallStopHookConfigurationPreservesExistingFile(t *testing.T) {
	configurationPath := filepath.Join(t.TempDir(), "hooks.json")
	existing := []byte(`{"theme":"dark","hooks":{"PreToolUse":[{"hooks":[{"type":"command","command":"existing-check"}]}]}}`)
	expected := `{"theme":"dark","hooks":{"PreToolUse":[{"hooks":[{"type":"command","command":"existing-check"}]}],"Stop":[{"hooks":[{"type":"command","command":"caf validate --agent codex"}]}]}}`

	if err := os.WriteFile(configurationPath, existing, 0o600); err != nil {
		t.Fatal(err)
	}

	changed, err := installStopHookConfiguration(configurationPath)

	if err != nil {
		t.Fatal(err)
	}
	if !changed {
		t.Fatal("expected the configuration to change")
	}

	content, err := os.ReadFile(configurationPath)
	if err != nil {
		t.Fatal(err)
	}
	assertJSONEqual(t, "installed configuration", expected, string(content))
}

// TestInstallStopHookConfigurationKeepsInstalledFileUnchanged checks filesystem idempotency.
//
//   - The existing file already contains the CAF Stop command.
//   - The file uses formatting that CAF must preserve.
//   - Installation reports that nothing changed.
//   - The file content remains byte-for-byte unchanged.
//
// [utest -> dsn~codex-stop-hook-installation~1]
func TestInstallStopHookConfigurationKeepsInstalledFileUnchanged(t *testing.T) {
	configurationPath := filepath.Join(t.TempDir(), "hooks.json")
	existing := []byte("{\n  \"hooks\": {\"Stop\": [{\"hooks\": [{\"type\": \"command\", \"command\": \"caf validate --agent codex\"}]}]}\n}\n")

	if err := os.WriteFile(configurationPath, existing, 0o600); err != nil {
		t.Fatal(err)
	}

	changed, err := installStopHookConfiguration(configurationPath)

	if err != nil {
		t.Fatal(err)
	}
	if changed {
		t.Fatal("expected the configuration to remain unchanged")
	}

	content, err := os.ReadFile(configurationPath)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(content, existing) {
		t.Fatalf("configuration changed:\ngot:  %s\nwant: %s", content, existing)
	}
}

// TestInstallStopHookConfigurationKeepsInvalidFileUnchanged checks fail-safe installation.
//
//   - The existing hooks.json contains invalid JSON.
//   - Installation returns an error.
//   - Installation reports no change.
//   - The file remains byte-for-byte unchanged.
//
// [utest -> dsn~codex-stop-hook-installation~1]
func TestInstallStopHookConfigurationKeepsInvalidFileUnchanged(t *testing.T) {
	configurationPath := filepath.Join(t.TempDir(), "hooks.json")
	existing := []byte(`{"hooks":`)

	if err := os.WriteFile(configurationPath, existing, 0o600); err != nil {
		t.Fatal(err)
	}

	changed, err := installStopHookConfiguration(configurationPath)

	if err == nil {
		t.Fatal("expected an error")
	}
	if changed {
		t.Fatal("expected the configuration to remain unchanged")
	}

	content, readErr := os.ReadFile(configurationPath)
	if readErr != nil {
		t.Fatal(readErr)
	}
	if !bytes.Equal(content, existing) {
		t.Fatalf("configuration changed:\ngot:  %s\nwant: %s", content, existing)
	}
}

// TestWriteConfigurationAtomicallyCleansUpAfterReplacementFailure checks safe failure handling.
//
//   - The target path is an existing directory, so replacing it with a file fails.
//   - The existing target remains a directory.
//   - The temporary configuration file is removed.
//
// [utest -> dsn~codex-stop-hook-installation~1]
func TestWriteConfigurationAtomicallyCleansUpAfterReplacementFailure(t *testing.T) {
	configurationDirectory := t.TempDir()
	configurationPath := filepath.Join(configurationDirectory, "hooks.json")
	if err := os.Mkdir(configurationPath, 0o700); err != nil {
		t.Fatal(err)
	}

	err := writeConfigurationAtomically(configurationPath, []byte(`{"hooks":{}}`))

	if err == nil {
		t.Fatal("expected replacement to fail")
	}
	if !strings.Contains(err.Error(), "replace Codex configuration") {
		t.Fatalf("unexpected error: %v", err)
	}
	info, statErr := os.Stat(configurationPath)
	if statErr != nil {
		t.Fatal(statErr)
	}
	if !info.IsDir() {
		t.Fatal("expected the existing target directory to remain unchanged")
	}
	entries, readErr := os.ReadDir(configurationDirectory)
	if readErr != nil {
		t.Fatal(readErr)
	}
	for _, entry := range entries {
		if strings.HasPrefix(entry.Name(), ".hooks-") {
			t.Fatalf("temporary configuration was not removed: %q", entry.Name())
		}
	}
}

// TestInstallStopHookKeepsConfigurationUnchangedWhenCAFIsUnavailable checks command availability.
//
//   - PATH contains no caf executable.
//   - The selected configuration contains existing settings.
//   - Installation returns a clear error.
//   - Installation reports no change.
//   - The existing configuration remains byte-for-byte unchanged.
//
// [utest -> dsn~codex-stop-hook-installation~1]
func TestInstallStopHookKeepsConfigurationUnchangedWhenCAFIsUnavailable(t *testing.T) {
	configurationPath := filepath.Join(t.TempDir(), "hooks.json")
	existing := []byte(`{"theme":"dark"}`)

	if err := os.WriteFile(configurationPath, existing, 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", t.TempDir())

	changed, err := InstallStopHook(configurationPath)

	if err == nil {
		t.Fatal("expected an error")
	}
	if !strings.Contains(err.Error(), "caf command is not available on PATH") {
		t.Fatalf("unexpected error: %v", err)
	}
	if changed {
		t.Fatal("expected the configuration to remain unchanged")
	}

	content, readErr := os.ReadFile(configurationPath)
	if readErr != nil {
		t.Fatal(readErr)
	}
	if !bytes.Equal(content, existing) {
		t.Fatalf("configuration changed:\ngot:  %s\nwant: %s", content, existing)
	}
}

// TestInstallStopHookInstallsWhenCAFIsAvailable checks successful command validation.
//
//   - PATH contains an executable named caf.
//   - The selected configuration does not exist.
//   - Installation creates the configuration.
//   - Installation reports that the configuration changed.
//
// [utest -> dsn~codex-stop-hook-installation~1]
func TestInstallStopHookInstallsWhenCAFIsAvailable(t *testing.T) {
	testRoot := t.TempDir()
	binaryDirectory := filepath.Join(testRoot, "bin")
	configurationPath := filepath.Join(testRoot, "hooks.json")

	if err := os.Mkdir(binaryDirectory, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(binaryDirectory, "caf"), []byte("test executable"), 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", binaryDirectory)

	changed, err := InstallStopHook(configurationPath)

	if err != nil {
		t.Fatal(err)
	}
	if !changed {
		t.Fatal("expected the configuration to change")
	}

	content, err := os.ReadFile(configurationPath)
	if err != nil {
		t.Fatal(err)
	}
	assertJSONEqual(t, "installed configuration", string(StopHookDefinition()), string(content))
}
