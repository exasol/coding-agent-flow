package cli

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/exasol/coding-agent-flow/internal/validationentrypoint/adapter/codex"
)

// TestRunInstallCodexHooksUsesUserScopeByDefault checks the default installation scope.
//
//   - The caf executable is available on PATH.
//   - CODEX_HOME points to a temporary directory.
//   - An empty scope selects the user configuration.
//   - Installation writes the Stop Hook and a success message.
//
// [utest -> dsn~codex-stop-hook-installation~1]
func TestRunInstallCodexHooksUsesUserScopeByDefault(t *testing.T) {
	codexHome := t.TempDir()
	t.Setenv("CODEX_HOME", codexHome)
	addTestCAFToPath(t)

	var stdout, stderr bytes.Buffer
	exit := runInstallCodexHooks("", &stdout, &stderr, func() (string, error) {
		return t.TempDir(), nil
	}, projectFinder())

	if exit != exitSuccess || stderr.String() != "" {
		t.Fatalf("got exit %d and stderr %q", exit, stderr.String())
	}
	if !strings.Contains(stdout.String(), "installed") {
		t.Fatalf("unexpected stdout: %q", stdout.String())
	}

	content, err := os.ReadFile(filepath.Join(codexHome, "hooks.json"))
	if err != nil {
		t.Fatal(err)
	}
	assertJSON(t, string(codex.StopHookDefinition()), string(content))
}

// TestRunInstallCodexHooksUsesDiscoveredProjectScope checks project installation.
//
//   - The working directory is nested inside a Target Project.
//   - The Target Project Finder returns the project root.
//   - The Stop Hook is installed in the Target Project's .codex directory.
//   - No user configuration is accessed.
//
// [utest -> dsn~codex-stop-hook-installation~1]
func TestRunInstallCodexHooksUsesDiscoveredProjectScope(t *testing.T) {
	projectRoot := t.TempDir()
	workingDirectory := filepath.Join(projectRoot, "nested")
	if err := os.Mkdir(workingDirectory, 0o700); err != nil {
		t.Fatal(err)
	}
	addTestCAFToPath(t)

	var stdout, stderr bytes.Buffer
	exit := runInstallCodexHooks("project", &stdout, &stderr, func() (string, error) {
		return workingDirectory, nil
	}, &fakeTargetProjectFinder{root: projectRoot, found: true})

	if exit != exitSuccess || stderr.String() != "" {
		t.Fatalf("got exit %d and stderr %q", exit, stderr.String())
	}
	if !strings.Contains(stdout.String(), "installed") {
		t.Fatalf("unexpected stdout: %q", stdout.String())
	}

	configurationPath := filepath.Join(projectRoot, ".codex", "hooks.json")
	content, err := os.ReadFile(configurationPath)
	if err != nil {
		t.Fatal(err)
	}
	assertJSON(t, string(codex.StopHookDefinition()), string(content))
}

// TestRunInstallCodexHooksReportsAlreadyInstalled checks repeated installation.
//
//   - The first call installs the Stop Hook.
//   - The second call succeeds without changing the file.
//   - The second call reports that the hook is already installed.
//
// [utest -> dsn~codex-stop-hook-installation~1]
func TestRunInstallCodexHooksReportsAlreadyInstalled(t *testing.T) {
	codexHome := t.TempDir()
	t.Setenv("CODEX_HOME", codexHome)
	addTestCAFToPath(t)

	var firstStdout, firstStderr bytes.Buffer
	firstExit := runInstallCodexHooks("", &firstStdout, &firstStderr, func() (string, error) {
		return t.TempDir(), nil
	}, projectFinder())
	if firstExit != exitSuccess || firstStderr.String() != "" {
		t.Fatalf("first installation: exit %d, stderr %q", firstExit, firstStderr.String())
	}

	configurationPath := filepath.Join(codexHome, "hooks.json")
	before, err := os.ReadFile(configurationPath)
	if err != nil {
		t.Fatal(err)
	}

	var secondStdout, secondStderr bytes.Buffer
	secondExit := runInstallCodexHooks("", &secondStdout, &secondStderr, func() (string, error) {
		return t.TempDir(), nil
	}, projectFinder())

	if secondExit != exitSuccess || secondStderr.String() != "" {
		t.Fatalf("second installation: exit %d, stderr %q", secondExit, secondStderr.String())
	}
	if !strings.Contains(secondStdout.String(), "already installed") {
		t.Fatalf("unexpected stdout: %q", secondStdout.String())
	}

	after, err := os.ReadFile(configurationPath)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(after, before) {
		t.Fatal("expected the configuration to remain unchanged")
	}
}

// TestRunInstallCodexHooksReportsUnavailableCAF checks the command failure contract.
//
//   - PATH contains no caf executable.
//   - The existing user configuration contains unrelated settings.
//   - Installation returns the tool-failure exit status.
//   - The error is written to standard error.
//   - The configuration remains byte-for-byte unchanged.
//
// [utest -> dsn~codex-stop-hook-installation~1]
func TestRunInstallCodexHooksReportsUnavailableCAF(t *testing.T) {
	codexHome := t.TempDir()
	configurationPath := filepath.Join(codexHome, "hooks.json")
	existing := []byte(`{"theme":"dark"}`)

	if err := os.WriteFile(configurationPath, existing, 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("CODEX_HOME", codexHome)
	t.Setenv("PATH", t.TempDir())

	var stdout, stderr bytes.Buffer
	exit := runInstallCodexHooks("", &stdout, &stderr, func() (string, error) {
		return t.TempDir(), nil
	}, projectFinder())

	if exit != exitToolFailure || stdout.String() != "" {
		t.Fatalf("got exit %d and stdout %q", exit, stdout.String())
	}
	if !strings.Contains(stderr.String(), "caf command is not available on PATH") {
		t.Fatalf("unexpected stderr: %q", stderr.String())
	}
	if !strings.Contains(stderr.String(), "E-CAF-18") {
		t.Fatalf("stderr has no stable error code: %q", stderr.String())
	}

	content, err := os.ReadFile(configurationPath)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(content, existing) {
		t.Fatal("expected the configuration to remain unchanged")
	}
}

// TestRunInstallCodexHooksReportsInvalidConfigurationSafely checks public configuration diagnostics.
//
//   - The existing hooks.json contains invalid JSON and a synthetic secret.
//   - Installation returns the tool-failure exit status and E-CAF-19.
//   - The diagnostic does not quote the configuration content.
//   - The configuration remains byte-for-byte unchanged.
//
// [utest -> dsn~codex-stop-hook-installation~1]
func TestRunInstallCodexHooksReportsInvalidConfigurationSafely(t *testing.T) {
	codexHome := t.TempDir()
	configurationPath := filepath.Join(codexHome, "hooks.json")
	secret := "SYNTHETIC-SECRET"
	existing := []byte(`{"token":"` + secret)
	if err := os.WriteFile(configurationPath, existing, 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("CODEX_HOME", codexHome)
	addTestCAFToPath(t)

	var stdout, stderr bytes.Buffer
	exit := runInstallCodexHooks("", &stdout, &stderr, func() (string, error) {
		return t.TempDir(), nil
	}, projectFinder())

	if exit != exitToolFailure || stdout.String() != "" {
		t.Fatalf("got exit %d and stdout %q", exit, stdout.String())
	}
	if !strings.Contains(stderr.String(), "E-CAF-19") {
		t.Fatalf("stderr has no stable error code: %q", stderr.String())
	}
	if strings.Contains(stderr.String(), secret) {
		t.Fatalf("stderr quotes configuration content: %q", stderr.String())
	}
	content, err := os.ReadFile(configurationPath)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(content, existing) {
		t.Fatal("expected the configuration to remain unchanged")
	}
}

// TestRunInstallCodexHooksRejectsUnsupportedScope checks scope validation.
//
//   - The caller provides an unsupported scope.
//   - Installation returns the tool-failure exit status.
//   - The supported scopes are named in the error.
//   - No configuration file is created.
//
// [utest -> dsn~codex-stop-hook-installation~1]
func TestRunInstallCodexHooksRejectsUnsupportedScope(t *testing.T) {
	codexHome := t.TempDir()
	t.Setenv("CODEX_HOME", codexHome)

	var stdout, stderr bytes.Buffer
	exit := runInstallCodexHooks("repository", &stdout, &stderr, func() (string, error) {
		return t.TempDir(), nil
	}, projectFinder())

	if exit != exitToolFailure || stdout.String() != "" {
		t.Fatalf("got exit %d and stdout %q", exit, stdout.String())
	}
	if !strings.Contains(stderr.String(), "expected user or project") {
		t.Fatalf("unexpected stderr: %q", stderr.String())
	}

	configurationPath := filepath.Join(codexHome, "hooks.json")
	if _, err := os.Stat(configurationPath); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("expected no configuration file, got error %v", err)
	}
}

// TestRunInstallCodexHooksReportsMissingTargetProject checks project discovery failure.
//
//   - The finder deterministically reports a missing Target Project.
//   - Installation returns the tool-failure exit status.
//   - The standard Target Project error code is reported.
//   - No configuration path is selected or written.
//
// [utest -> dsn~codex-stop-hook-installation~1]
func TestRunInstallCodexHooksReportsMissingTargetProject(t *testing.T) {
	finder := &fakeTargetProjectFinder{}

	var stdout, stderr bytes.Buffer
	exit := runInstallCodexHooks("project", &stdout, &stderr, func() (string, error) {
		return t.TempDir(), nil
	}, finder)

	if exit != exitToolFailure || stdout.String() != "" {
		t.Fatalf("got exit %d and stdout %q", exit, stdout.String())
	}
	if !strings.Contains(stderr.String(), targetProjectErrorCode) {
		t.Fatalf("unexpected stderr: %q", stderr.String())
	}
}

// TestRunInstallCodexHooksReportsTargetProjectDiscoveryError checks fail-closed discovery.
//
//   - The finder returns a non-missing Target Project error.
//   - Installation returns the tool-failure exit status.
//   - The original discovery error is reported.
//   - Installation does not continue with an empty Target Project path.
//
// [utest -> dsn~codex-stop-hook-installation~1]
func TestRunInstallCodexHooksReportsTargetProjectDiscoveryError(t *testing.T) {
	discoveryError := errors.New("Target Project discovery failed")
	finder := &fakeTargetProjectFinder{err: discoveryError}

	var stdout, stderr bytes.Buffer
	exit := runInstallCodexHooks("project", &stdout, &stderr, func() (string, error) {
		return t.TempDir(), nil
	}, finder)

	if exit != exitToolFailure || stdout.String() != "" {
		t.Fatalf("got exit %d and stdout %q", exit, stdout.String())
	}
	if !strings.Contains(stderr.String(), discoveryError.Error()) {
		t.Fatalf("unexpected stderr: %q", stderr.String())
	}
}

// TestRunInstallCodexHooksReportsWorkingDirectoryError checks project discovery setup failure.
//
//   - The operating-system working-directory lookup fails.
//   - Installation returns the tool-failure exit status.
//   - The standard Target Project error code and the original cause are reported.
//
// [utest -> dsn~codex-stop-hook-installation~1]
func TestRunInstallCodexHooksReportsWorkingDirectoryError(t *testing.T) {
	workingDirectoryError := errors.New("working directory is unavailable")

	var stdout, stderr bytes.Buffer
	exit := runInstallCodexHooks("project", &stdout, &stderr, func() (string, error) {
		return "", workingDirectoryError
	}, projectFinder())

	if exit != exitToolFailure || stdout.String() != "" {
		t.Fatalf("got exit %d and stdout %q", exit, stdout.String())
	}
	if !strings.Contains(stderr.String(), targetProjectErrorCode) || !strings.Contains(stderr.String(), workingDirectoryError.Error()) {
		t.Fatalf("unexpected stderr: %q", stderr.String())
	}
}

// TestRunRoutesCodexStopHookInstallation checks the public CLI command.
//
//   - The caller explicitly selects the Codex agent.
//   - No scope is provided, so user scope is selected.
//   - Run routes the command to the Stop Hook installer.
//   - The user configuration receives the versioned Stop Hook.
//
// [utest -> req~codex-stop-hook-installation~1]
// [utest -> dsn~codex-stop-hook-installation~1]
func TestRunRoutesCodexStopHookInstallation(t *testing.T) {
	codexHome := t.TempDir()
	t.Setenv("CODEX_HOME", codexHome)
	addTestCAFToPath(t)

	exit, stdout, stderr := run(
		t,
		[]string{"install", "hooks", "--agent", "codex"},
		"",
		t.TempDir(),
		projectFinder(),
		&fakeValidationRunner{},
		&fakeAgentTurnValidator{},
	)

	if exit != exitSuccess || stderr != "" {
		t.Fatalf("got exit %d and stderr %q", exit, stderr)
	}
	if !strings.Contains(stdout, "installed") {
		t.Fatalf("unexpected stdout: %q", stdout)
	}

	content, err := os.ReadFile(filepath.Join(codexHome, "hooks.json"))
	if err != nil {
		t.Fatal(err)
	}
	assertJSON(t, string(codex.StopHookDefinition()), string(content))
}

// TestRunRejectsInvalidInstallHooksInput checks the installation command contract.
//
//   - The hooks resource and Codex agent are required.
//   - Unknown flags, agents, scopes, and positional arguments are rejected.
//   - Invalid input returns a tool failure without writing standard output.
//
// [utest -> dsn~codex-stop-hook-installation~1]
func TestRunRejectsInvalidInstallHooksInput(t *testing.T) {
	tests := []struct {
		name       string
		arguments  []string
		wantStderr string
	}{
		{"missing resource", []string{"install"}, "Usage: caf install hooks"},
		{"unknown resource", []string{"install", "skills"}, "Usage: caf install hooks"},
		{"missing agent", []string{"install", "hooks"}, "expected codex"},
		{"unknown agent", []string{"install", "hooks", "--agent", "unknown"}, "expected codex"},
		{"unknown option", []string{"install", "hooks", "--unknown"}, "flag provided but not defined"},
		{"positional argument", []string{"install", "hooks", "--agent", "codex", "extra"}, "does not accept positional arguments"},
		{"unsupported scope", []string{"install", "hooks", "--agent", "codex", "--scope", "repository"}, "expected user or project"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			exit, stdout, stderr := run(
				t,
				test.arguments,
				"",
				t.TempDir(),
				projectFinder(),
				&fakeValidationRunner{},
				&fakeAgentTurnValidator{},
			)

			if exit != exitToolFailure || stdout != "" || !strings.Contains(stderr, test.wantStderr) {
				t.Fatalf(
					"got exit %d, stdout %q, stderr %q; want stderr containing %q",
					exit,
					stdout,
					stderr,
					test.wantStderr,
				)
			}
		})
	}
}

// TestRunUsageListsInstallHooks checks command discovery.
//
//   - Calling CAF without a command returns a tool failure.
//   - The usage output lists both validation and hook installation.
//
// [utest -> req~codex-stop-hook-installation~1]
func TestRunUsageListsInstallHooks(t *testing.T) {
	exit, stdout, stderr := run(t, nil, "", t.TempDir(), projectFinder(), &fakeValidationRunner{}, &fakeAgentTurnValidator{})

	if exit != exitToolFailure || stdout != "" {
		t.Fatalf("got exit %d and stdout %q", exit, stdout)
	}
	for _, command := range []string{"caf validate", "caf install hooks"} {
		if !strings.Contains(stderr, command) {
			t.Fatalf("usage %q does not contain %q", stderr, command)
		}
	}
}

func addTestCAFToPath(t *testing.T) {
	t.Helper()
	binaryDirectory := t.TempDir()
	if err := os.WriteFile(filepath.Join(binaryDirectory, "caf"), []byte("test executable"), 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", binaryDirectory)
}
