package codex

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

type fakeFinder struct {
	root  string
	found bool
	err   error
	start string
}

func (finder *fakeFinder) Find(start domain.StartDirectory) (global.TargetProject, bool, error) {
	finder.start = start.Path()
	return global.NewTargetProject(finder.root), finder.found, finder.err
}

// projectFinder finds the Target Project /project from every directory.
func projectFinder() *fakeFinder {
	return &fakeFinder{root: "/project", found: true}
}

type fakeValidator struct {
	decision domain.TurnDecision
	err      error
	event    domain.StopEvent
	called   bool
}

func (validator *fakeValidator) Validate(_ context.Context, event domain.StopEvent) (domain.TurnDecision, error) {
	validator.event = event
	validator.called = true
	return validator.decision, validator.err
}

// [utest -> dsn~stop-hook-call~2]
// [utest -> dsn~codex-stop-event~1]
func TestHandleValidatesTheTargetProjectFoundFromTheStopEvent(t *testing.T) {
	finder := projectFinder()
	validator := &fakeValidator{decision: turnDecision(domain.Finding, false)}

	stdout, stderr, err := handle(t, finder, validator, stopEvent("/project/nested", false))

	if err != nil || stderr != "" || finder.start != "/project/nested" {
		t.Fatalf("got error %v, start %q, stderr %q", err, finder.start, stderr)
	}
	if validator.event.TargetProject().Path() != "/project" || validator.event.ContinuationActive() {
		t.Errorf("got event with target %q and continuation active %t", validator.event.TargetProject().Path(), validator.event.ContinuationActive())
	}
	assertJSONEqual(t, "finding", `{"decision":"block","reason":"CAF validation reports problems:\n- check: finding CODE"}`, stdout)
}

// [utest -> dsn~continuation-limit~1]
func TestHandlePassesContinuationActiveAndShowsRemainingProblems(t *testing.T) {
	validator := &fakeValidator{decision: turnDecision(domain.Finding, true)}

	stdout, stderr, err := handle(t, projectFinder(), validator, stopEvent("/project", true))

	if err != nil || stderr != "" || !validator.event.ContinuationActive() {
		t.Fatalf("got error %v, continuation active %t, stderr %q", err, validator.event.ContinuationActive(), stderr)
	}
	assertJSONEqual(t, "continuation active", `{"systemMessage":"CAF validation reports problems:\n- check: finding CODE"}`, stdout)
}

// [utest -> dsn~stop-hook-call~2]
func TestHandleLetsTheAgentStopWithoutTargetProject(t *testing.T) {
	validator := &fakeValidator{}

	stdout, stderr, err := handle(t, &fakeFinder{}, validator, stopEvent("/directory", false))

	if err != nil || stderr != "" || validator.called {
		t.Fatalf("got error %v, validator called %t, stderr %q", err, validator.called, stderr)
	}
	assertJSONEqual(t, "no target project", `{}`, stdout)
}

// [utest -> dsn~stop-hook-call~2]
func TestHandleLetsTheAgentStopWhenTheValidationEndsEarly(t *testing.T) {
	validator := &fakeValidator{err: context.Canceled}

	stdout, stderr, err := handle(t, projectFinder(), validator, stopEvent("/project", false))

	if err != nil || !strings.Contains(stderr, "stopped before the validation ended") {
		t.Fatalf("got error %v, stderr %q", err, stderr)
	}
	assertJSONEqual(t, "interrupted", `{}`, stdout)
}

// [utest -> dsn~stop-hook-call~2]
func TestHandleReportsTheTargetProjectFinderError(t *testing.T) {
	for continuationActive, want := range map[bool]string{
		false: `{"decision":"block","reason":"CAF could not run the validations: E-CAF-14."}`,
		true:  `{"systemMessage":"CAF could not run the validations: E-CAF-14."}`,
	} {
		finder := &fakeFinder{err: exaerror.New("E-CAF-14").Message("CAF could not find the Target Project: E-CAF-17: The Start Directory is missing.")}
		validator := &fakeValidator{}

		stdout, stderr, err := handle(t, finder, validator, stopEvent("/missing", continuationActive))

		if err != nil || !strings.Contains(stderr, "E-CAF-14") || !strings.Contains(stderr, "E-CAF-17") || validator.called {
			t.Fatalf("continuation active %t: got error %v, validator called %t, stderr %q", continuationActive, err, validator.called, stderr)
		}
		assertJSONEqual(t, "finder error", want, stdout)
	}
}

// [utest -> dsn~invalid-stop-event~1]
func TestHandleLetsTheAgentStopForEveryInvalidStopEvent(t *testing.T) {
	for name, input := range map[string]string{
		"invalid JSON":        `{`,
		"oversized":           strings.Repeat(" ", maximumHookInputSize+1) + "{}",
		"multiple values":     stopEvent("/project", false) + " {}",
		"missing active flag": `{"cwd":"/project","hook_event_name":"Stop"}`,
		"wrong event":         `{"cwd":"/project","hook_event_name":"Other","stop_hook_active":false}`,
	} {
		finder := projectFinder()
		validator := &fakeValidator{}

		stdout, stderr, err := handle(t, finder, validator, input)

		if err != nil || !strings.Contains(stderr, invalidStopEventCode) || finder.start != "" || validator.called {
			t.Errorf("%s: got error %v, start %q, validator called %t, stderr %q", name, err, finder.start, validator.called, stderr)
		}
		assertJSONEqual(t, name, `{"systemMessage":"E-CAF-15: CAF could not read a valid Stop event."}`, stdout)
	}
}

func TestHandleReturnsTheErrorOfAnUnwritableResponse(t *testing.T) {
	validator := &fakeValidator{decision: turnDecision(domain.Pass, false)}

	err := NewStopHook(projectFinder(), validator).Handle(context.Background(), strings.NewReader(stopEvent("/project", false)), failingWriter{}, &bytes.Buffer{})

	if err == nil {
		t.Fatal("got no error, want the write error")
	}
}

type failingWriter struct{}

func (failingWriter) Write([]byte) (int, error) { return 0, errors.New("write failed") }

func handle(t *testing.T, finder targetProjectFinder, validator turnValidator, input string) (string, string, error) {
	t.Helper()
	var stdout, stderr bytes.Buffer
	err := NewStopHook(finder, validator).Handle(context.Background(), strings.NewReader(input), &stdout, &stderr)
	return stdout.String(), stderr.String(), err
}

func stopEvent(cwd string, continuationActive bool) string {
	payload, _ := json.Marshal(map[string]any{"cwd": cwd, "hook_event_name": "Stop", "stop_hook_active": continuationActive})
	return string(payload)
}
