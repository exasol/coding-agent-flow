package codex

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
)

// InstallStopHook verifies that CAF is available before installing its Codex Stop Hook.
//
//   - It verifies that the caf command is available on PATH.
//   - It returns an error before reading or changing the configuration when caf is unavailable.
//   - It delegates configuration merging and writing to the configuration installer.
//
// [impl -> dsn~codex-stop-hook-installation~1]
func InstallStopHook(configurationPath string) (bool, error) {
	if _, err := exec.LookPath("caf"); err != nil {
		return false, fmt.Errorf("caf command is not available on PATH: %w", err)
	}
	return installStopHookConfiguration(configurationPath)
}

// installStopHookConfiguration installs the CAF Stop Hook in the selected Codex configuration.
//
//   - A missing configuration starts as an empty JSON object.
//   - The parent directory is created only after the configuration merges successfully.
//   - New directories and files use private permissions.
//   - Existing configuration is not written when CAF is already installed.
//   - Filesystem and JSON errors are returned to the caller.
//
// [impl -> dsn~codex-stop-hook-installation~1]
func installStopHookConfiguration(configurationPath string) (bool, error) {
	existing, err := os.ReadFile(configurationPath)
	switch {
	case errors.Is(err, os.ErrNotExist):
		existing = []byte(`{}`)
	case err != nil:
		return false, fmt.Errorf("read Codex configuration %q: %w", configurationPath, err)
	}

	merged, changed, err := mergeStopHookConfiguration(existing)
	if err != nil {
		return false, fmt.Errorf("merge Codex configuration %q: %w", configurationPath, err)
	}
	if !changed {
		return false, nil
	}

	if err := os.MkdirAll(filepath.Dir(configurationPath), 0o700); err != nil {
		return false, fmt.Errorf("create Codex configuration directory: %w", err)
	}
	if err := writeConfigurationAtomically(configurationPath, merged); err != nil {
		return false, err
	}

	return true, nil
}

// writeConfigurationAtomically safely replaces a Codex configuration file.
//
//   - It creates a temporary file beside the target file.
//   - It writes and synchronizes the complete configuration.
//   - It applies private file permissions.
//   - It replaces the target only after every write operation succeeds.
//   - It removes the temporary file when an error occurs.
func writeConfigurationAtomically(configurationPath string, content []byte) error {
	directory := filepath.Dir(configurationPath)

	temporaryFile, err := os.CreateTemp(directory, ".hooks-*.tmp")
	if err != nil {
		return fmt.Errorf("create temporary Codex configuration: %w", err)
	}

	temporaryPath := temporaryFile.Name()
	defer os.Remove(temporaryPath)

	if err := temporaryFile.Chmod(0o600); err != nil {
		temporaryFile.Close()
		return fmt.Errorf("set temporary Codex configuration permissions: %w", err)
	}
	if _, err := temporaryFile.Write(content); err != nil {
		temporaryFile.Close()
		return fmt.Errorf("write temporary Codex configuration: %w", err)
	}
	if err := temporaryFile.Sync(); err != nil {
		temporaryFile.Close()
		return fmt.Errorf("synchronize temporary Codex configuration: %w", err)
	}
	if err := temporaryFile.Close(); err != nil {
		return fmt.Errorf("close temporary Codex configuration: %w", err)
	}
	if err := os.Rename(temporaryPath, configurationPath); err != nil {
		return fmt.Errorf("replace Codex configuration %q: %w", configurationPath, err)
	}
	return nil
}
