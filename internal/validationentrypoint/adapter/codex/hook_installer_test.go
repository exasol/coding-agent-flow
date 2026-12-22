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
//   - The new configuration uses private permissions.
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
	info, err := os.Stat(configurationPath)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != newConfigurationMode {
		t.Fatalf("configuration permissions: got %v, want %v", info.Mode().Perm(), newConfigurationMode)
	}
}

// TestInstallStopHookConfigurationPreservesExistingFile checks installation into an existing hooks.json.
//
//   - The existing file contains an unrelated setting and hook.
//   - Installation preserves the existing values.
//   - Installation preserves the existing file permissions.
//   - Installation adds the CAF Stop Hook.
//   - The result reports that the configuration changed.
//
// [utest -> dsn~codex-stop-hook-installation~1]
func TestInstallStopHookConfigurationPreservesExistingFile(t *testing.T) {
	configurationPath := filepath.Join(t.TempDir(), "hooks.json")
	existing := []byte(`{"theme":"dark","hooks":{"PreToolUse":[{"hooks":[{"type":"command","command":"existing-check"}]}]}}`)
	expected := `{"theme":"dark","hooks":{"PreToolUse":[{"hooks":[{"type":"command","command":"existing-check"}]}],"Stop":[{"hooks":[{"type":"command","command":"caf validate --agent codex"}]}]}}`

	if err := os.WriteFile(configurationPath, existing, 0o640); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(configurationPath, 0o640); err != nil {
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
	info, err := os.Stat(configurationPath)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o640 {
		t.Fatalf("configuration permissions: got %v, want 0640", info.Mode().Perm())
	}
}

// TestInstallStopHookConfigurationRejectsNonRegularTargets checks safe file-type handling.
//
//   - A configuration path may be a directory or a symbolic link to a directory.
//   - Installation rejects both paths before trying to read configuration content.
//   - Installation reports no change and leaves each path unchanged.
//
// [utest -> dsn~codex-stop-hook-installation~1]
func TestInstallStopHookConfigurationRejectsNonRegularTargets(t *testing.T) {
	directory := t.TempDir()
	targetDirectory := filepath.Join(directory, "configuration-directory")
	if err := os.Mkdir(targetDirectory, 0o700); err != nil {
		t.Fatal(err)
	}
	linkPath := filepath.Join(directory, "hooks.json")
	if err := os.Symlink(targetDirectory, linkPath); err != nil {
		t.Fatal(err)
	}

	for name, path := range map[string]string{
		"directory":            targetDirectory,
		"symlink to directory": linkPath,
	} {
		t.Run(name, func(t *testing.T) {
			changed, err := installStopHookConfiguration(path)

			if err == nil || !strings.Contains(err.Error(), "regular file") {
				t.Fatalf("expected a regular-file error, got %v", err)
			}
			if changed {
				t.Fatal("expected the configuration to remain unchanged")
			}
		})
	}

	linkInfo, err := os.Lstat(linkPath)
	if err != nil {
		t.Fatal(err)
	}
	if linkInfo.Mode()&os.ModeSymlink == 0 {
		t.Fatal("expected hooks.json to remain a symbolic link")
	}
}

// TestInstallStopHookConfigurationPreservesSymlinkAndTargetMode checks symlink-safe installation.
//
//   - hooks.json is a symbolic link to a managed configuration file.
//   - Installation updates the symlink target.
//   - The symbolic link remains unchanged.
//   - The target keeps its existing permissions.
//
// [utest -> dsn~codex-stop-hook-installation~1]
func TestInstallStopHookConfigurationPreservesSymlinkAndTargetMode(t *testing.T) {
	directory := t.TempDir()
	targetPath := filepath.Join(directory, "dotfiles-hooks.json")
	linkPath := filepath.Join(directory, "hooks.json")

	if err := os.WriteFile(targetPath, []byte(`{}`), 0o640); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(targetPath, 0o640); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(targetPath, linkPath); err != nil {
		t.Fatal(err)
	}

	changed, err := installStopHookConfiguration(linkPath)

	if err != nil {
		t.Fatal(err)
	}
	if !changed {
		t.Fatal("expected the configuration to change")
	}

	linkInfo, err := os.Lstat(linkPath)
	if err != nil {
		t.Fatal(err)
	}
	if linkInfo.Mode()&os.ModeSymlink == 0 {
		t.Fatal("expected hooks.json to remain a symbolic link")
	}

	content, err := os.ReadFile(targetPath)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(content), stopHookCommand) {
		t.Fatalf("symlink target does not contain the CAF Stop Hook: %s", content)
	}

	targetInfo, err := os.Stat(targetPath)
	if err != nil {
		t.Fatal(err)
	}
	if targetInfo.Mode().Perm() != 0o640 {
		t.Fatalf("target permissions: got %v, want 0640", targetInfo.Mode().Perm())
	}
}

// TestInstallStopHookConfigurationKeepsProjectWritesInsideTargetProject checks the project write boundary.
//
//   - A project hooks.json symlink may point to a file outside the Target Project.
//   - A project .codex directory symlink may point to a directory outside the Target Project.
//   - Installation rejects both paths and leaves the outside configuration unchanged.
//
// [utest -> dsn~codex-stop-hook-installation~1]
func TestInstallStopHookConfigurationKeepsProjectWritesInsideTargetProject(t *testing.T) {
	binaryDirectory := t.TempDir()
	if err := os.WriteFile(filepath.Join(binaryDirectory, "caf"), []byte("test executable"), 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", binaryDirectory)

	outsideDirectory := t.TempDir()
	outsideConfiguration := filepath.Join(outsideDirectory, "hooks.json")
	existing := []byte(`{"theme":"dark"}`)
	if err := os.WriteFile(outsideConfiguration, existing, 0o600); err != nil {
		t.Fatal(err)
	}

	configurationLinkProject := t.TempDir()
	configurationDirectory := filepath.Join(configurationLinkProject, ".codex")
	if err := os.Mkdir(configurationDirectory, 0o700); err != nil {
		t.Fatal(err)
	}
	configurationLink := filepath.Join(configurationDirectory, "hooks.json")
	if err := os.Symlink(outsideConfiguration, configurationLink); err != nil {
		t.Fatal(err)
	}

	directoryLinkProject := t.TempDir()
	if err := os.Symlink(outsideDirectory, filepath.Join(directoryLinkProject, ".codex")); err != nil {
		t.Fatal(err)
	}
	directoryLinkConfiguration := filepath.Join(directoryLinkProject, ".codex", "hooks.json")

	for name, test := range map[string]struct {
		configurationPath string
		projectRoot       string
	}{
		"configuration link": {configurationLink, configurationLinkProject},
		"directory link":     {directoryLinkConfiguration, directoryLinkProject},
	} {
		t.Run(name, func(t *testing.T) {
			changed, err := InstallStopHook(test.configurationPath, test.projectRoot)

			if err == nil || !strings.Contains(err.Error(), stopHookInstallationErrorCode) || !strings.Contains(err.Error(), "outside the allowed root") {
				t.Fatalf("expected an outside-root error, got %v", err)
			}
			if changed {
				t.Fatal("expected the configuration to remain unchanged")
			}
		})
	}

	content, err := os.ReadFile(outsideConfiguration)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(content, existing) {
		t.Fatalf("outside configuration changed:\ngot:  %s\nwant: %s", content, existing)
	}
}

// TestWriteConfigurationAtomicallyWithinRootRejectsSymlinkEscape checks writes stay beneath the opened project root.
//
//   - The project configuration directory is a symbolic link to an outside directory.
//   - Rooted replacement refuses to create a temporary file through that link.
//   - The outside directory remains unchanged.
//
// [utest -> dsn~codex-stop-hook-installation~1]
func TestWriteConfigurationAtomicallyWithinRootRejectsSymlinkEscape(t *testing.T) {
	projectRoot := t.TempDir()
	outsideDirectory := t.TempDir()
	outsideConfiguration := filepath.Join(outsideDirectory, "hooks.json")
	existing := []byte(`{"theme":"dark"}`)
	if err := os.WriteFile(outsideConfiguration, existing, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outsideDirectory, filepath.Join(projectRoot, ".codex")); err != nil {
		t.Fatal(err)
	}

	root, err := os.OpenRoot(projectRoot)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()

	err = writeConfigurationAtomicallyWithinRoot(root, filepath.Join(".codex", "hooks.json"), []byte(`{}`), 0o600)
	if err == nil {
		t.Fatal("expected rooted replacement to reject the outside symlink")
	}

	content, err := os.ReadFile(outsideConfiguration)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(content, existing) {
		t.Fatalf("outside configuration changed:\ngot:  %s\nwant: %s", content, existing)
	}
	entries, err := os.ReadDir(outsideDirectory)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 || entries[0].Name() != "hooks.json" {
		t.Fatalf("outside directory contains unexpected files: %v", entries)
	}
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

	err := writeConfigurationAtomically(configurationPath, []byte(`{"hooks":{}}`), 0o600)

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

	changed, err := InstallStopHook(configurationPath, "")

	if err == nil {
		t.Fatal("expected an error")
	}
	if !strings.Contains(err.Error(), "caf command is not available on PATH") {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(err.Error(), cafCommandUnavailableErrorCode) {
		t.Fatalf("error has no stable code: %v", err)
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

// TestInstallStopHookReportsInvalidConfigurationWithoutContent checks safe configuration diagnostics.
//
//   - The caf executable is available on PATH.
//   - The selected configuration contains invalid JSON and a synthetic secret.
//   - Installation returns the stable configuration error code.
//   - The error does not quote configuration content.
//
// [utest -> dsn~codex-stop-hook-installation~1]
func TestInstallStopHookReportsInvalidConfigurationWithoutContent(t *testing.T) {
	testRoot := t.TempDir()
	binaryDirectory := filepath.Join(testRoot, "bin")
	configurationPath := filepath.Join(testRoot, "hooks.json")
	secret := "SYNTHETIC-SECRET"
	existing := []byte(`{"token":"` + secret)

	if err := os.Mkdir(binaryDirectory, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(binaryDirectory, "caf"), []byte("test executable"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(configurationPath, existing, 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", binaryDirectory)

	changed, err := InstallStopHook(configurationPath, "")

	if err == nil {
		t.Fatal("expected an error")
	}
	if changed {
		t.Fatal("expected the configuration to remain unchanged")
	}
	if !strings.Contains(err.Error(), stopHookInstallationErrorCode) {
		t.Fatalf("error has no stable code: %v", err)
	}
	if strings.Contains(err.Error(), secret) {
		t.Fatalf("error quotes configuration content: %v", err)
	}
	content, readErr := os.ReadFile(configurationPath)
	if readErr != nil {
		t.Fatal(readErr)
	}
	if !bytes.Equal(content, existing) {
		t.Fatalf("configuration changed:\ngot:  %s\nwant: %s", content, existing)
	}
}

// TestInstallStopHookErrorNamesConfigurationOnce checks installation diagnostics avoid repeating the target path.
//
//   - The caf executable is available on PATH.
//   - The selected configuration contains invalid JSON.
//   - The safe error reports the configuration path exactly once.
//
// [utest -> dsn~codex-stop-hook-installation~1]
func TestInstallStopHookErrorNamesConfigurationOnce(t *testing.T) {
	testRoot := t.TempDir()
	binaryDirectory := filepath.Join(testRoot, "bin")
	configurationPath := filepath.Join(testRoot, "hooks.json")
	if err := os.Mkdir(binaryDirectory, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(binaryDirectory, "caf"), []byte("test executable"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(configurationPath, []byte(`{"hooks":`), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", binaryDirectory)

	_, err := InstallStopHook(configurationPath, "")
	if err == nil {
		t.Fatal("expected invalid configuration to fail")
	}
	if count := strings.Count(err.Error(), configurationPath); count != 1 {
		t.Fatalf("configuration path appears %d times in error: %v", count, err)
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

	changed, err := InstallStopHook(configurationPath, "")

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
