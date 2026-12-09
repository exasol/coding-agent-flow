package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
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

type fakeTargetProjectFinder struct {
	root  string
	found bool
	err   error
	start string
}

func (finder *fakeTargetProjectFinder) Find(start domain.StartDirectory) (global.TargetProject, bool, error) {
	finder.start = start.Path()
	return global.NewTargetProject(finder.root), finder.found, finder.err
}

// projectFinder finds the Target Project root from every directory.
func projectFinder() *fakeTargetProjectFinder {
	return &fakeTargetProjectFinder{root: "/project", found: true}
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
		runner := &fakeValidationRunner{report: report(test.status)}

		exit, stdout, stderr := run(t, []string{"validate"}, "", "/project", projectFinder(), runner, &fakeAgentTurnValidator{})

		if exit != test.exit || stderr != "" || !strings.Contains(stdout, `"status":"`+string(test.status)+`"`) {
			t.Errorf("%s: got exit %d, stdout %q, stderr %q", name, exit, stdout, stderr)
		}
	}
}

// [utest -> dsn~validation-command~1]
func TestRunCIValidatesTheTargetProjectFoundFromTheWorkingDirectory(t *testing.T) {
	finder := projectFinder()
	runner := &fakeValidationRunner{report: report(domain.Pass)}

	exit, _, stderr := run(t, []string{"validate"}, "", "/project/nested", finder, runner, &fakeAgentTurnValidator{})

	if exit != exitSuccess || stderr != "" || finder.start != "/project/nested" || runner.target != "/project" {
		t.Fatalf("got exit %d, start %q, target %q, stderr %q", exit, finder.start, runner.target, stderr)
	}
}

// [utest -> dsn~validation-command-output~1]
func TestRunCIReportsConfigurationAndDiscoveryErrorsOnStandardError(t *testing.T) {
	for name, test := range map[string]struct {
		finder *fakeTargetProjectFinder
		runner *fakeValidationRunner
		code   string
	}{
		"missing configuration": {&fakeTargetProjectFinder{}, &fakeValidationRunner{}, targetProjectErrorCode},
		"invalid configuration": {projectFinder(), &fakeValidationRunner{err: exaerror.New("E-CAF-6").Message("Invalid configuration.")}, "E-CAF-6"},
	} {
		exit, stdout, stderr := run(t, []string{"validate"}, "", "/project", test.finder, test.runner, &fakeAgentTurnValidator{})

		if exit != exitToolFailure || stdout != "" || !strings.Contains(stderr, test.code) {
			t.Errorf("%s: got exit %d, stdout %q, stderr %q", name, exit, stdout, stderr)
		}
	}
}

func TestRunCIReportsTheTargetProjectFinderError(t *testing.T) {
	finder := &fakeTargetProjectFinder{err: exaerror.New("E-CAF-13").Message("The Target Project Path is no directory.")}

	exit, stdout, stderr := run(t, []string{"validate"}, "", "/file", finder, &fakeValidationRunner{}, &fakeAgentTurnValidator{})

	if exit != exitToolFailure || stdout != "" || !strings.Contains(stderr, targetProjectErrorCode) || !strings.Contains(stderr, "E-CAF-13") {
		t.Fatalf("got exit %d, stdout %q, stderr %q; want the Target Project Finder error", exit, stdout, stderr)
	}
}

func TestRunCodexMapsTurnDecisionAndDiscoveredTargetProject(t *testing.T) {
	// [utest -> dsn~stop-hook-call~1]
	finder := projectFinder()
	finding := report(domain.Finding)
	turnValidator := &fakeAgentTurnValidator{decision: decision(finding, false)}

	exit, stdout, stderr := run(t, []string{"validate", "--agent", "codex"}, codexInput("/project/nested", false), "/other", finder, &fakeValidationRunner{}, turnValidator)

	if exit != exitSuccess || stderr != "" || finder.start != "/project/nested" || turnValidator.event.TargetProject().Path() != "/project" {
		t.Fatalf("got exit %d, start %q, target %q, stderr %q", exit, finder.start, turnValidator.event.TargetProject().Path(), stderr)
	}
	assertJSON(t, `{"decision":"block","reason":"CAF validation reports problems:\n- check: finding CODE"}`, stdout)
}

func TestRunCodexLetsAgentStopAfterContinuationAndShowsRemainingProblems(t *testing.T) {
	finding := report(domain.Finding)
	turnValidator := &fakeAgentTurnValidator{decision: decision(finding, true)}

	exit, stdout, stderr := run(t, []string{"validate", "--agent", "codex"}, codexInput("/project", true), "/project", projectFinder(), &fakeValidationRunner{}, turnValidator)

	if exit != exitSuccess || stderr != "" {
		t.Fatalf("got exit %d, stderr %q", exit, stderr)
	}
	assertJSON(t, `{"systemMessage":"CAF validation reports problems:\n- check: finding CODE"}`, stdout)
}

func TestRunCodexLetsAgentStopForInvalidInput(t *testing.T) {
	exit, stdout, stderr := run(t, []string{"validate", "--agent", "codex"}, `{`, "/project", projectFinder(), &fakeValidationRunner{}, &fakeAgentTurnValidator{})

	if exit != exitSuccess || !strings.Contains(stderr, "E-CAF-15") {
		t.Fatalf("got exit %d, stderr %q", exit, stderr)
	}
	assertJSON(t, `{"systemMessage":"E-CAF-15: CAF could not read a valid Stop event."}`, stdout)
}

func TestRunCodexLetsAgentStopWhenProjectIsNotConfigured(t *testing.T) {
	turnValidator := &fakeAgentTurnValidator{}

	exit, stdout, stderr := run(t, []string{"validate", "--agent", "codex"}, codexInput("/directory", false), "/directory", &fakeTargetProjectFinder{}, &fakeValidationRunner{}, turnValidator)

	if exit != exitSuccess || stderr != "" || turnValidator.event.TargetProject().Path() != "" {
		t.Fatalf("got exit %d, event target %q, stderr %q", exit, turnValidator.event.TargetProject().Path(), stderr)
	}
	assertJSON(t, `{}`, stdout)
}

func TestRunCodexReportsTheTargetProjectFinderError(t *testing.T) {
	finder := &fakeTargetProjectFinder{err: exaerror.New("E-CAF-13").Message("The Target Project Path is missing.")}
	turnValidator := &fakeAgentTurnValidator{}

	exit, stdout, stderr := run(t, []string{"validate", "--agent", "codex"}, codexInput("/missing", false), "/missing", finder, &fakeValidationRunner{}, turnValidator)

	if exit != exitSuccess || !strings.Contains(stderr, targetProjectErrorCode) || !strings.Contains(stderr, "E-CAF-13") || turnValidator.event.TargetProject().Path() != "" {
		t.Fatalf("got exit %d, event target %q, stderr %q", exit, turnValidator.event.TargetProject().Path(), stderr)
	}
	assertJSON(t, `{"decision":"block","reason":"CAF could not run the validations: E-CAF-14."}`, stdout)
}

func TestRunCodexLetsAgentStopOnTheTargetProjectFinderErrorWhenContinuationIsActive(t *testing.T) {
	finder := &fakeTargetProjectFinder{err: exaerror.New("E-CAF-13").Message("The Target Project Path is missing.")}

	exit, stdout, stderr := run(t, []string{"validate", "--agent", "codex"}, codexInput("/missing", true), "/missing", finder, &fakeValidationRunner{}, &fakeAgentTurnValidator{})

	if exit != exitSuccess || !strings.Contains(stderr, targetProjectErrorCode) {
		t.Fatalf("got exit %d, stderr %q", exit, stderr)
	}
	assertJSON(t, `{"systemMessage":"CAF could not run the validations: E-CAF-14."}`, stdout)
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
			exit, stdout, stderr := run(t, test.arguments, "", "/project", projectFinder(), &fakeValidationRunner{}, &fakeAgentTurnValidator{})

			if exit != exitToolFailure || stdout != "" || !strings.Contains(stderr, test.wantStderr) {
				t.Fatalf("got exit %d, stdout %q, stderr %q; want stderr containing %q", exit, stdout, stderr, test.wantStderr)
			}
		})
	}
}

func TestRunCodexReportsTurnValidationError(t *testing.T) {
	turnValidator := &fakeAgentTurnValidator{err: errors.New("validation interrupted")}

	exit, stdout, stderr := run(t, []string{"validate", "--agent", "codex"}, codexInput("/project", false), "/project", projectFinder(), &fakeValidationRunner{}, turnValidator)

	if exit != exitSuccess || !strings.Contains(stderr, "could not validate") {
		t.Fatalf("got exit %d, stderr %q", exit, stderr)
	}
	assertJSON(t, `{"decision":"block","reason":"CAF could not run the validations: E-CAF-16."}`, stdout)
}

func TestRunCodexReturnsToolFailureWhenResponseCannotBeWritten(t *testing.T) {
	turnValidator := &fakeAgentTurnValidator{decision: decision(report(domain.Pass), false)}
	stderr := &bytes.Buffer{}
	exit := Run(context.Background(), []string{"validate", "--agent", "codex"}, strings.NewReader(codexInput("/project", false)), failingWriter{}, stderr,
		func() (string, error) { return "/project", nil }, projectFinder(), &fakeValidationRunner{}, turnValidator)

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

func run(t *testing.T, args []string, input, workingDirectory string, finder targetProjectFinder, runner validationRunner,
	turnValidator agentTurnValidator,
) (int, string, string) {
	t.Helper()
	var stdout, stderr bytes.Buffer
	exit := Run(context.Background(), args, strings.NewReader(input), &stdout, &stderr,
		func() (string, error) { return workingDirectory, nil }, finder, runner, turnValidator)
	return exit, stdout.String(), stderr.String()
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
