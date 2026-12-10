package cli

import (
	"errors"
	"flag"
	"fmt"
	"io"

	"github.com/exasol/coding-agent-flow/internal/global"
	"github.com/exasol/coding-agent-flow/internal/validationentrypoint/adapter/codex"
)

// targetProjectFinder discovers a Target Project from a starting directory.
type targetProjectFinder func(string) (global.TargetProject, error)

// runInstallHooks parses the public Stop Hook installation command.
//
//   - The supported resource is hooks.
//   - The caller must explicitly select the Codex agent.
//   - User scope is selected by default.
//   - Additional positional arguments are rejected.
//
// [impl -> req~codex-stop-hook-installation~1]
func runInstallHooks(
	args []string,
	stdout io.Writer,
	stderr io.Writer,
	getwd func() (string, error),
) int {
	if len(args) == 0 || args[0] != "hooks" {
		fmt.Fprintln(stderr, "Usage: caf install hooks --agent codex [--scope user|project]")
		return exitToolFailure
	}

	flags := flag.NewFlagSet("caf install hooks", flag.ContinueOnError)
	flags.SetOutput(stderr)
	agent := flags.String("agent", "", "coding agent: codex")
	scope := flags.String("scope", "user", "installation scope: user or project")

	if err := flags.Parse(args[1:]); err != nil {
		return exitToolFailure
	}
	if flags.NArg() != 0 {
		fmt.Fprintln(stderr, "caf install hooks does not accept positional arguments")
		return exitToolFailure
	}
	if *agent != "codex" {
		fmt.Fprintf(stderr, "unsupported agent %q; expected codex\n", *agent)
		return exitToolFailure
	}

	return runInstallCodexHooks(*scope, stdout, stderr, getwd)
}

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
) int {
	return runInstallCodexHooksWithFinder(scope, stdout, stderr, getwd, findTargetProject)
}

// runInstallCodexHooksWithFinder runs installation with an explicit Target Project finder.
//
//   - Production passes the repository's Target Project finder.
//   - Tests pass deterministic finders for discovery failures.
//   - Every finder error stops installation before path selection or file access.
func runInstallCodexHooksWithFinder(
	scope string,
	stdout io.Writer,
	stderr io.Writer,
	getwd func() (string, error),
	finder targetProjectFinder,
) int {
	configurationPath, err := stopHookConfigurationPath(scope, getwd, finder)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return exitToolFailure
	}

	changed, err := codex.InstallStopHook(configurationPath)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return exitToolFailure
	}

	if changed {
		fmt.Fprintf(stdout, "CAF Codex Stop Hook installed in %q.\n", configurationPath)
	} else {
		fmt.Fprintf(stdout, "CAF Codex Stop Hook is already installed in %q.\n", configurationPath)
	}
	return exitSuccess
}

// stopHookConfigurationPath resolves the selected user or project configuration without modifying it.
func stopHookConfigurationPath(scope string, getwd func() (string, error), finder targetProjectFinder) (string, error) {
	switch scope {
	case "", "user":
		return codex.UserStopHookConfigurationPath()
	case "project":
		workingDirectory, err := getwd()
		if err != nil {
			return "", fmt.Errorf("determine working directory: %w", err)
		}

		targetProject, err := finder(workingDirectory)
		if err != nil {
			if errors.Is(err, errProjectNotConfigured) {
				return "", targetProjectError(err)
			}
			return "", err
		}
		return codex.ProjectStopHookConfigurationPath(targetProject), nil
	default:
		return "", fmt.Errorf("unsupported installation scope %q; expected user or project", scope)
	}
}
