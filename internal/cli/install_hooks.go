package cli

import (
	"fmt"
	"io"

	"github.com/exasol/coding-agent-flow/internal/validationentrypoint/adapter/codex"
	"github.com/exasol/coding-agent-flow/internal/validationentrypoint/domain"
)

// runInstallCodexHooks installs the Codex Stop Hook in the selected scope.
//
//   - An empty scope selects the user configuration.
//   - User scope resolves CODEX_HOME or the default .codex directory.
//   - Project scope discovers the Target Project from the working directory.
//   - Installation failures are written to standard error.
//   - Successful and idempotent installations are reported on standard output.
//
// [impl -> dsn~codex-stop-hook-installation~1]
func runInstallCodexHooks(
	scope string,
	stdout io.Writer,
	stderr io.Writer,
	getwd func() (string, error),
	finder targetProjectFinder,
) int {
	location, err := stopHookInstallationLocation(scope, getwd, finder)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return exitToolFailure
	}

	changed, err := codex.InstallStopHook(location.configurationPath, location.allowedWriteRoot)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return exitToolFailure
	}

	if changed {
		fmt.Fprintf(stdout, "CAF Codex Stop Hook installed in %q.\n", location.configurationPath)
	} else {
		fmt.Fprintf(stdout, "CAF Codex Stop Hook is already installed in %q.\n", location.configurationPath)
	}
	return exitSuccess
}

// stopHookLocation holds the selected configuration and its optional write boundary.
type stopHookLocation struct {
	configurationPath string
	allowedWriteRoot  string
}

// stopHookInstallationLocation resolves the selected configuration without modifying it.
func stopHookInstallationLocation(scope string, getwd func() (string, error), finder targetProjectFinder) (stopHookLocation, error) {
	switch scope {
	case "", "user":
		configurationPath, err := codex.UserStopHookConfigurationPath()
		return stopHookLocation{configurationPath: configurationPath}, err
	case "project":
		workingDirectory, err := getwd()
		if err != nil {
			return stopHookLocation{}, targetProjectError(fmt.Errorf("determine working directory: %w", err))
		}

		targetProject, found, err := finder.Find(domain.NewStartDirectory(workingDirectory))
		if err != nil {
			return stopHookLocation{}, targetProjectError(err)
		}
		if !found {
			return stopHookLocation{}, targetProjectError(errProjectNotConfigured)
		}
		return stopHookLocation{
			configurationPath: codex.ProjectStopHookConfigurationPath(targetProject),
			allowedWriteRoot:  targetProject.Path(),
		}, nil
	default:
		return stopHookLocation{}, fmt.Errorf("unsupported installation scope %q; expected user or project", scope)
	}
}
