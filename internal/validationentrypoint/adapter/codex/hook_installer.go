package codex

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"

	exaerror "github.com/exasol/error-reporting-go"
)

const (
	newConfigurationMode           os.FileMode = 0o600
	cafCommandUnavailableErrorCode             = "E-CAF-18"
	stopHookInstallationErrorCode              = "E-CAF-19"
)

// InstallStopHook verifies that CAF is available before installing its Codex Stop Hook.
//
//   - It verifies that the caf command is available on PATH.
//   - It returns an error before reading or changing the configuration when caf is unavailable.
//   - A non-empty allowedWriteRoot keeps the configuration write inside that directory.
//   - It delegates configuration merging and writing to the configuration installer.
//
// [impl -> dsn~codex-stop-hook-installation~1]
func InstallStopHook(configurationPath string, allowedWriteRoot string) (bool, error) {
	if _, err := exec.LookPath("caf"); err != nil {
		return false, exaerror.New(cafCommandUnavailableErrorCode).
			Message("The caf command is not available on PATH.").
			Mitigation("Install CAF and make the caf executable available on PATH.")
	}
	changed, err := installStopHookConfigurationWithin(configurationPath, allowedWriteRoot)
	if err != nil {
		return false, stopHookInstallationError(configurationPath, err)
	}
	return changed, nil
}

// stopHookInstallationError reports a configuration failure without quoting configuration content.
func stopHookInstallationError(configurationPath string, cause error) error {
	return exaerror.New(stopHookInstallationErrorCode).
		Message("Failed to install the Codex Stop Hook in {{path}}: {{cause|uq}}.").
		Parameter("path", configurationPath).
		Parameter("cause", cause).
		Mitigation("Provide a writable hooks.json file containing one valid JSON object, then retry installation.")
}

// resolveConfigurationTarget selects the file that the installer must replace.
//
//   - A missing configuration keeps its requested path and uses private permissions.
//   - A regular file keeps its path and current permissions.
//   - A symbolic link resolves to its target so the link remains unchanged.
//   - A non-empty allowedWriteRoot rejects paths that resolve outside it.
//   - A broken or unreadable symbolic link returns an error.
func resolveConfigurationTarget(configurationPath string, allowedWriteRoot string) (string, os.FileMode, error) {
	info, err := os.Lstat(configurationPath)
	var writePath string
	var fileMode os.FileMode
	switch {
	case errors.Is(err, os.ErrNotExist):
		writePath, fileMode = configurationPath, newConfigurationMode
	case err != nil:
		return "", 0, fmt.Errorf("inspect Codex configuration %q: %w", configurationPath, err)
	case info.Mode()&os.ModeSymlink == 0:
		if !info.Mode().IsRegular() {
			return "", 0, fmt.Errorf("Codex configuration %q must be a regular file, got %s", configurationPath, info.Mode().Type())
		}
		writePath, fileMode = configurationPath, info.Mode().Perm()
	default:
		resolvedPath, resolveErr := filepath.EvalSymlinks(configurationPath)
		if resolveErr != nil {
			return "", 0, fmt.Errorf("resolve Codex configuration link %q: %w", configurationPath, resolveErr)
		}

		targetInfo, statErr := os.Stat(resolvedPath)
		if statErr != nil {
			return "", 0, fmt.Errorf("inspect Codex configuration target %q: %w", resolvedPath, statErr)
		}
		if !targetInfo.Mode().IsRegular() {
			return "", 0, fmt.Errorf("Codex configuration target %q must be a regular file, got %s", resolvedPath, targetInfo.Mode().Type())
		}
		writePath, fileMode = resolvedPath, targetInfo.Mode().Perm()
	}

	if allowedWriteRoot != "" {
		if err := requirePathInsideRoot(writePath, allowedWriteRoot); err != nil {
			return "", 0, err
		}
	}
	return writePath, fileMode, nil
}

// requirePathInsideRoot rejects a write path whose existing path components resolve outside root.
func requirePathInsideRoot(writePath string, root string) error {
	resolvedPath, err := resolvePathWithMissingSuffix(writePath)
	if err != nil {
		return fmt.Errorf("resolve Codex configuration path %q: %w", writePath, err)
	}
	resolvedRoot, err := resolvePathWithMissingSuffix(root)
	if err != nil {
		return fmt.Errorf("resolve allowed configuration root %q: %w", root, err)
	}
	relative, err := filepath.Rel(resolvedRoot, resolvedPath)
	if err != nil || !filepath.IsLocal(relative) {
		return fmt.Errorf("Codex configuration %q resolves outside the allowed root %q", writePath, root)
	}
	return nil
}

// resolvePathWithMissingSuffix resolves symbolic links in existing ancestors and retains missing final components.
func resolvePathWithMissingSuffix(path string) (string, error) {
	current, err := filepath.Abs(path)
	if err != nil {
		return "", err
	}
	var missing []string
	for {
		resolved, resolveErr := filepath.EvalSymlinks(current)
		if resolveErr == nil {
			for index := len(missing) - 1; index >= 0; index-- {
				resolved = filepath.Join(resolved, missing[index])
			}
			return filepath.Clean(resolved), nil
		}
		if !errors.Is(resolveErr, os.ErrNotExist) {
			return "", resolveErr
		}
		parent := filepath.Dir(current)
		if parent == current {
			return "", resolveErr
		}
		missing = append(missing, filepath.Base(current))
		current = parent
	}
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
	return installStopHookConfigurationWithin(configurationPath, "")
}

// installStopHookConfigurationWithin installs the hook and optionally confines the write to allowedWriteRoot.
func installStopHookConfigurationWithin(configurationPath string, allowedWriteRoot string) (bool, error) {
	writePath, fileMode, err := resolveConfigurationTarget(configurationPath, allowedWriteRoot)
	if err != nil {
		return false, err
	}
	var existing []byte
	var confinedRoot *os.Root
	var relativePath string
	if allowedWriteRoot != "" {
		confinedRoot, relativePath, err = openConfigurationRoot(allowedWriteRoot, writePath)
		if err != nil {
			return false, err
		}
		defer confinedRoot.Close()
		existing, err = confinedRoot.ReadFile(relativePath)
	} else {
		existing, err = os.ReadFile(writePath)
	}

	switch {
	case errors.Is(err, os.ErrNotExist):
		existing = []byte(`{}`)
	case err != nil:
		return false, fmt.Errorf("read Codex configuration: %w", err)
	}

	merged, changed, err := mergeStopHookConfiguration(existing)
	if err != nil {
		return false, fmt.Errorf("merge Codex configuration: %w", err)
	}
	if !changed {
		return false, nil
	}

	if confinedRoot != nil {
		if err := confinedRoot.MkdirAll(filepath.Dir(relativePath), 0o700); err != nil {
			return false, fmt.Errorf("create Codex configuration directory: %w", err)
		}
		if err := writeConfigurationAtomicallyWithinRoot(confinedRoot, relativePath, merged, fileMode); err != nil {
			return false, err
		}
		return true, nil
	}

	if err := os.MkdirAll(filepath.Dir(writePath), 0o700); err != nil {
		return false, fmt.Errorf("create Codex configuration directory: %w", err)
	}
	if err := writeConfigurationAtomically(writePath, merged, fileMode); err != nil {
		return false, err
	}

	return true, nil
}

func openConfigurationRoot(rootPath string, configurationPath string) (*os.Root, string, error) {
	resolvedRoot, err := resolvePathWithMissingSuffix(rootPath)
	if err != nil {
		return nil, "", fmt.Errorf("resolve Target Project root: %w", err)
	}
	resolvedConfiguration, err := resolvePathWithMissingSuffix(configurationPath)
	if err != nil {
		return nil, "", fmt.Errorf("resolve Codex configuration path: %w", err)
	}
	relativePath, err := filepath.Rel(resolvedRoot, resolvedConfiguration)
	if err != nil || !filepath.IsLocal(relativePath) || relativePath == "." {
		return nil, "", fmt.Errorf("Codex configuration resolves outside the allowed root %q", rootPath)
	}

	root, err := os.OpenRoot(resolvedRoot)
	if err != nil {
		return nil, "", fmt.Errorf("open Target Project root: %w", err)
	}
	return root, relativePath, nil
}

// writeConfigurationAtomically safely replaces a Codex configuration file.
//
//   - It creates a temporary file beside the target file.
//   - It writes and synchronizes the complete configuration.
//   - It applies the selected permissions: private for a new file or preserved for an existing file.
//   - It replaces the target only after every write operation succeeds.
//   - It removes the temporary file when an error occurs.
func writeConfigurationAtomically(
	configurationPath string,
	content []byte,
	fileMode os.FileMode,
) error {
	directory := filepath.Dir(configurationPath)

	temporaryFile, err := os.CreateTemp(directory, ".hooks-*.tmp")
	if err != nil {
		return fmt.Errorf("create temporary Codex configuration: %w", err)
	}

	temporaryPath := temporaryFile.Name()
	defer os.Remove(temporaryPath)

	if err := temporaryFile.Chmod(fileMode); err != nil {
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
		return fmt.Errorf("replace Codex configuration: %w", err)
	}
	return nil
}

func writeConfigurationAtomicallyWithinRoot(
	root *os.Root,
	relativePath string,
	content []byte,
	fileMode os.FileMode,
) error {
	directory := filepath.Dir(relativePath)
	for attempt := 0; attempt < 10; attempt++ {
		var randomBytes [12]byte
		if _, err := rand.Read(randomBytes[:]); err != nil {
			return fmt.Errorf("generate temporary Codex configuration name: %w", err)
		}
		temporaryPath := filepath.Join(directory, ".hooks-"+hex.EncodeToString(randomBytes[:])+".tmp")
		temporaryFile, err := root.OpenFile(temporaryPath, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
		if errors.Is(err, os.ErrExist) {
			continue
		}
		if err != nil {
			return fmt.Errorf("create temporary Codex configuration: %w", err)
		}
		defer root.Remove(temporaryPath)

		if err := temporaryFile.Chmod(fileMode); err != nil {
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
		if err := root.Rename(temporaryPath, relativePath); err != nil {
			return fmt.Errorf("replace Codex configuration: %w", err)
		}
		return nil
	}
	return errors.New("create temporary Codex configuration: too many name collisions")
}
