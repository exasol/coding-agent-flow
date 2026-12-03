package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	exaerror "github.com/exasol/error-reporting-go"

	"github.com/exasol/coding-agent-flow/internal/global"
	"github.com/exasol/coding-agent-flow/internal/validationentrypoint/domain"
)

type fakeValidationRunner struct {
	report domain.ValidationReport
	err    error
	target string
}

func (runner *fakeValidationRunner) Run(_ context.Context, target global.TargetProject) (domain.ValidationReport, error) {
	runner.target = target.Path()
	return runner.report, runner.err
}

type fakeAgentTurnValidator struct {
	decision domain.TurnDecision
	err      error
	event    domain.StopEvent
}

func (validator *fakeAgentTurnValidator) Validate(_ context.Context, event domain.StopEvent) (domain.TurnDecision, error) {
	validator.event = event
	return validator.decision, validator.err
}

// [utest -> dsn~validation-command~1]
// [utest -> dsn~validation-command-output~1]
func TestRunCIWritesReportAndMapsOverallStatusToExitCode(t *testing.T) {
	for name, test := range map[string]struct {
		status domain.ValidationStatus
		exit   int
	}{
		"pass":           {domain.Pass, exitSuccess},
		"not applicable": {domain.NotApplicable, exitSuccess},
		"finding":        {domain.Finding, exitFinding},
		"tool failure":   {domain.ToolFailure, exitToolFailure},
	} {
		root := projectWithConfiguration(t)
		runner := &fakeValidationRunner{report: report(test.status)}

		exit, stdout, stderr := run(t, []string{"validate"}, "", root, runner, &fakeAgentTurnValidator{})

		if exit != test.exit || stderr != "" || !strings.Contains(stdout, `"status":"`+string(test.status)+`"`) {
			t.Errorf("%s: got exit %d, stdout %q, stderr %q", name, exit, stdout, stderr)
		}
	}
}

// [utest -> req~target-project-discovery~1]
func TestRunCIDiscoversNearestConfigurationFromNestedDirectory(t *testing.T) {
	outer := projectWithConfiguration(t)
	inner := filepath.Join(outer, "project")
	writeConfiguration(t, inner)
	nested := filepath.Join(inner, "nested", "directory")
	if err := os.MkdirAll(nested, 0o755); err != nil {
		t.Fatal(err)
	}
	runner := &fakeValidationRunner{report: report(domain.Pass)}

	exit, _, stderr := run(t, []string{"validate"}, "", nested, runner, &fakeAgentTurnValidator{})

	if exit != exitSuccess || stderr != "" || runner.target != inner {
		t.Fatalf("got exit %d, target %q, stderr %q", exit, runner.target, stderr)
	}
}

// [utest -> dsn~validation-command-output~1]
func TestRunCIReportsConfigurationAndDiscoveryErrorsOnStandardError(t *testing.T) {
	for name, test := range map[string]struct {
		root   string
		runner *fakeValidationRunner
		code   string
	}{
		"missing configuration": {t.TempDir(), &fakeValidationRunner{}, targetProjectErrorCode},
		"invalid configuration": {projectWithConfiguration(t), &fakeValidationRunner{err: exaerror.New("E-CAF-6").Message("Invalid configuration.")}, "E-CAF-6"},
	} {
		exit, stdout, stderr := run(t, []string{"validate"}, "", test.root, test.runner, &fakeAgentTurnValidator{})

		if exit != exitToolFailure || stdout != "" || !strings.Contains(stderr, test.code) {
			t.Errorf("%s: got exit %d, stdout %q, stderr %q", name, exit, stdout, stderr)
		}
	}
}

func TestRunCIReportsInvalidWorkingDirectoryUsingSharedTargetProjectRules(t *testing.T) {
	file := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(file, nil, 0o600); err != nil {
		t.Fatal(err)
	}

	exit, stdout, stderr := run(t, []string{"validate"}, "", file, &fakeValidationRunner{}, &fakeAgentTurnValidator{})

	if exit != exitToolFailure || stdout != "" || !strings.Contains(stderr, targetProjectErrorCode) || !strings.Contains(stderr, "E-CAF-13") {
		t.Fatalf("got exit %d, stdout %q, stderr %q; want the shared Target Project path error", exit, stdout, stderr)
	}
}

func TestRunCIDiscoversConfigurationFromSymlinkedDirectory(t *testing.T) {
	root := projectWithConfiguration(t)
	nested := filepath.Join(root, "nested")
	if err := os.Mkdir(nested, 0o755); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(t.TempDir(), "checkout")
	if err := os.Symlink(nested, link); err != nil {
		t.Skipf("create directory symlink: %v", err)
	}
	runner := &fakeValidationRunner{report: report(domain.Pass)}

	exit, _, stderr := run(t, []string{"validate"}, "", link, runner, &fakeAgentTurnValidator{})

	if exit != exitSuccess || stderr != "" || runner.target != root {
		t.Fatalf("got exit %d, target %q, stderr %q", exit, runner.target, stderr)
	}
}

func TestRunCodexMapsTurnDecisionAndDiscoveredTargetProject(t *testing.T) {
	// [utest -> dsn~stop-hook-call~1]
	root := projectWithConfiguration(t)
	nested := filepath.Join(root, "nested")
	if err := os.Mkdir(nested, 0o755); err != nil {
		t.Fatal(err)
	}
	finding := report(domain.Finding)
	turnValidator := &fakeAgentTurnValidator{decision: decision(finding, false)}

	exit, stdout, stderr := run(t, []string{"validate", "--agent", "codex"}, codexInput(nested, false), root, &fakeValidationRunner{}, turnValidator)

	if exit != exitSuccess || stderr != "" || turnValidator.event.TargetProject().Path() != root {
		t.Fatalf("got exit %d, target %q, stderr %q", exit, turnValidator.event.TargetProject().Path(), stderr)
	}
	assertJSON(t, `{"decision":"block","reason":"CAF validation reports problems:\n- check: finding CODE"}`, stdout)
}

func TestRunCodexLetsAgentStopAfterContinuationAndShowsRemainingProblems(t *testing.T) {
	root := projectWithConfiguration(t)
	finding := report(domain.Finding)
	turnValidator := &fakeAgentTurnValidator{decision: decision(finding, true)}

	exit, stdout, stderr := run(t, []string{"validate", "--agent", "codex"}, codexInput(root, true), root, &fakeValidationRunner{}, turnValidator)

	if exit != exitSuccess || stderr != "" {
		t.Fatalf("got exit %d, stderr %q", exit, stderr)
	}
	assertJSON(t, `{"systemMessage":"CAF validation reports problems:\n- check: finding CODE"}`, stdout)
}

func TestRunCodexLetsAgentStopForInvalidInput(t *testing.T) {
	exit, stdout, stderr := run(t, []string{"validate", "--agent", "codex"}, `{`, t.TempDir(), &fakeValidationRunner{}, &fakeAgentTurnValidator{})

	if exit != exitSuccess || !strings.Contains(stderr, "E-CAF-15") {
		t.Fatalf("got exit %d, stderr %q", exit, stderr)
	}
	assertJSON(t, `{"systemMessage":"E-CAF-15: CAF could not read a valid Stop event."}`, stdout)
}

func TestRunCodexLetsAgentStopWhenProjectIsNotConfigured(t *testing.T) {
	root := t.TempDir()
	turnValidator := &fakeAgentTurnValidator{}

	exit, stdout, stderr := run(t, []string{"validate", "--agent", "codex"}, codexInput(root, false), root, &fakeValidationRunner{}, turnValidator)

	if exit != exitSuccess || stderr != "" || turnValidator.event.TargetProject().Path() != "" {
		t.Fatalf("got exit %d, event target %q, stderr %q", exit, turnValidator.event.TargetProject().Path(), stderr)
	}
	assertJSON(t, `{}`, stdout)
}

// [utest -> dsn~validation-command~1]
func TestRunRejectsInvalidCommandInput(t *testing.T) {
	for _, test := range []struct {
		name       string
		arguments  []string
		wantStderr string
	}{
		{"missing command", nil, "Usage: caf validate"},
		{"unknown command", []string{"unknown"}, "Usage: caf validate"},
		{"unknown option", []string{"validate", "--unknown"}, "flag provided but not defined"},
		{"agent without value", []string{"validate", "--agent"}, "flag needs an argument"},
		{"positional argument", []string{"validate", "project"}, "does not accept positional arguments"},
		{"unknown agent", []string{"validate", "--agent", "unknown"}, "expected codex"},
	} {
		t.Run(test.name, func(t *testing.T) {
			exit, stdout, stderr := run(t, test.arguments, "", t.TempDir(), &fakeValidationRunner{}, &fakeAgentTurnValidator{})

			if exit != exitToolFailure || stdout != "" || !strings.Contains(stderr, test.wantStderr) {
				t.Fatalf("got exit %d, stdout %q, stderr %q; want stderr containing %q", exit, stdout, stderr, test.wantStderr)
			}
		})
	}
}

func TestRunCodexReportsTurnValidationError(t *testing.T) {
	root := projectWithConfiguration(t)
	turnValidator := &fakeAgentTurnValidator{err: errors.New("validation interrupted")}

	exit, stdout, stderr := run(t, []string{"validate", "--agent", "codex"}, codexInput(root, false), root, &fakeValidationRunner{}, turnValidator)

	if exit != exitSuccess || !strings.Contains(stderr, "could not validate") {
		t.Fatalf("got exit %d, stderr %q", exit, stderr)
	}
	assertJSON(t, `{"decision":"block","reason":"CAF could not run the validations: E-CAF-16."}`, stdout)
}

func TestRunCodexReturnsToolFailureWhenResponseCannotBeWritten(t *testing.T) {
	root := projectWithConfiguration(t)
	turnValidator := &fakeAgentTurnValidator{decision: decision(report(domain.Pass), false)}
	stderr := &bytes.Buffer{}
	exit := Run(context.Background(), []string{"validate", "--agent", "codex"}, strings.NewReader(codexInput(root, false)), failingWriter{}, stderr,
		func() (string, error) { return root, nil }, &fakeValidationRunner{}, turnValidator)

	if exit != exitToolFailure || !strings.Contains(stderr.String(), "could not encode") {
		t.Fatalf("got exit %d, stderr %q", exit, stderr.String())
	}
}

type failingWriter struct{}

func (failingWriter) Write([]byte) (int, error) { return 0, errors.New("write failed") }

func report(status domain.ValidationStatus) domain.ValidationReport {
	return domain.NewValidationReport([]domain.ValidationResult{domain.NewValidationResult("check", status, "CODE", "message")})
}

func decision(report domain.ValidationReport, continuationActive bool) domain.TurnDecision {
	event := domain.NewStopEvent(global.NewTargetProject("project"), continuationActive)
	return domain.NewTurnDecision(event, report, []string{"check"})
}

func run(t *testing.T, args []string, input, workingDirectory string, runner validationRunner, turnValidator agentTurnValidator) (int, string, string) {
	t.Helper()
	var stdout, stderr bytes.Buffer
	exit := Run(context.Background(), args, strings.NewReader(input), &stdout, &stderr,
		func() (string, error) { return workingDirectory, nil }, runner, turnValidator)
	return exit, stdout.String(), stderr.String()
}

func projectWithConfiguration(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	writeConfiguration(t, root)
	return root
}

func writeConfiguration(t *testing.T, root string) {
	t.Helper()
	if err := os.MkdirAll(root, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, ".caf.yaml"), []byte("version: 1\nvalidators: [oft-tracing-validator]\n"), 0o600); err != nil {
		t.Fatal(err)
	}
}

func codexInput(cwd string, continuation bool) string {
	payload, _ := json.Marshal(map[string]any{"cwd": cwd, "hook_event_name": "Stop", "stop_hook_active": continuation})
	return string(payload)
}

func assertJSON(t *testing.T, want, got string) {
	t.Helper()
	var wantValue, gotValue any
	if err := json.Unmarshal([]byte(want), &wantValue); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal([]byte(got), &gotValue); err != nil {
		t.Fatalf("invalid JSON %q: %v", got, err)
	}
	wantBytes, _ := json.Marshal(wantValue)
	gotBytes, _ := json.Marshal(gotValue)
	if !bytes.Equal(wantBytes, gotBytes) {
		t.Errorf("got %s, want %s", gotBytes, wantBytes)
	}
}
