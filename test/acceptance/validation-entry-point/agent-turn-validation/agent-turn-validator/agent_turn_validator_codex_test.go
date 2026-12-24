package agentturnvalidator

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"

	codingagentflow "github.com/exasol/coding-agent-flow"
	"github.com/exasol/coding-agent-flow/test/acceptance"
	validationentrypoint "github.com/exasol/coding-agent-flow/test/acceptance/validation-entry-point"
)

// The stop rules of these scenarios apply in the Codex Stop Hook, so the tests run the compiled CAF command.
var cafBinary string

func TestMain(m *testing.M) {
	binary, cleanup, err := acceptance.BuildCAF()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	cafBinary = binary
	code := m.Run()
	cleanup()
	os.Exit(code)
}

// stopEvent is the Codex Stop event for the working directory.
func stopEvent(t *testing.T, workingDirectory string) string {
	t.Helper()
	input, err := json.Marshal(map[string]any{"hook_event_name": "Stop", "cwd": workingDirectory, "stop_hook_active": false})
	if err != nil {
		t.Fatal(err)
	}
	return string(input)
}

// codexStop runs caf validate --agent codex in the directory and returns the TurnDecision of the Codex Stop response
// and the standard error.
func codexStop(t *testing.T, directory, input string) (codingagentflow.TurnAction, string, string) {
	t.Helper()
	exitCode, stdout, stderr := acceptance.RunCAF(t, cafBinary, directory, input, "validate", "--agent", "codex")
	if exitCode != 0 {
		t.Fatalf("got exit %d and stderr %q, want exit 0", exitCode, stderr)
	}
	action, reason := turnDecision(t, stdout)
	return action, reason, stderr
}

// turnDecision reads the TurnDecision from a Codex Stop response: a block decision continues the turn with its reason,
// and every other response ends the turn with the systemMessage as reason.
func turnDecision(t *testing.T, stdout string) (codingagentflow.TurnAction, string) {
	t.Helper()
	var response struct {
		Decision      string `json:"decision"`
		Reason        string `json:"reason"`
		SystemMessage string `json:"systemMessage"`
	}
	if err := json.Unmarshal([]byte(stdout), &response); err != nil {
		t.Fatalf("invalid Codex Stop response %q: %v", stdout, err)
	}
	if response.Decision == "block" {
		return codingagentflow.ContinueTurn, response.Reason
	}
	return codingagentflow.EndTurn, response.SystemMessage
}

// expectDecision checks the action and that the reason contains the text, or that there is no reason when text is empty.
func expectDecision(t *testing.T, action codingagentflow.TurnAction, reason string, wantAction codingagentflow.TurnAction, text string) {
	t.Helper()
	if action != wantAction || !strings.Contains(reason, text) || (text == "" && reason != "") {
		t.Errorf("Then: decision: got %s %q, want %s with %q", action, reason, wantAction, text)
	}
}

// [at -> scn~agent-turn-validator_continue-turn-on-error~1]
// [itest -> dsn~stop-hook-call~2]
func TestAgentTurnValidator_continueTurnOnError(t *testing.T) {
	root := acceptance.WriteFiles(t, []acceptance.File{{Path: ".caf.yaml", Content: "version: invalid\nvalidators: [oft-tracing-validator]\n"}})
	action, reason, stderr := codexStop(t, root, stopEvent(t, root))
	expectDecision(t, action, reason, codingagentflow.ContinueTurn, "E-CAF-6")
	if !strings.Contains(stderr, "E-CAF-6") {
		t.Errorf("Then: stderr %q lacks E-CAF-6", stderr)
	}

	directory := t.TempDir()
	action, reason, stderr = codexStop(t, directory, stopEvent(t, filepath.Join(directory, "missing")))
	expectDecision(t, action, reason, codingagentflow.ContinueTurn, "E-CAF-14")
	if !strings.Contains(stderr, "E-CAF-14") || !strings.Contains(stderr, "E-CAF-17") {
		t.Errorf("Then: stderr %q lacks E-CAF-14 with E-CAF-17", stderr)
	}
}

// [at -> scn~agent-turn-validator_no-target-project~1]
// [itest -> dsn~stop-hook-call~2]
func TestAgentTurnValidator_noTargetProject(t *testing.T) {
	root := t.TempDir()
	validationentrypoint.ExpectNoConfigurationAbove(t, root)

	action, reason, stderr := codexStop(t, root, stopEvent(t, root))

	expectDecision(t, action, reason, codingagentflow.EndTurn, "")
	if stderr != "" {
		t.Errorf("Then: got stderr %q, want none", stderr)
	}
}

// [at -> scn~agent-turn-validator_invalid-stop-event~1]
// [itest -> dsn~invalid-stop-event~1]
func TestAgentTurnValidator_invalidStopEvent(t *testing.T) {
	action, reason, stderr := codexStop(t, t.TempDir(), `{`)

	expectDecision(t, action, reason, codingagentflow.EndTurn, "E-CAF-15")
	if !strings.Contains(stderr, "E-CAF-15") {
		t.Errorf("Then: stderr %q lacks E-CAF-15", stderr)
	}
}

// CAF reads standard input to its end, so a SIGTERM before the Stop event interrupts the validation. With invalid
// tracing, a finished validation continues the turn. A SIGTERM before CAF handles signals ends CAF, and no outside
// signal tells when CAF waits for standard input, so the test doubles its wait until CAF handles the SIGTERM.
//
// [at -> scn~agent-turn-validator_interrupted~1]
// [itest -> dsn~stop-hook-call~2]
func TestAgentTurnValidator_interrupted(t *testing.T) {
	root := acceptance.WriteFiles(t, validationentrypoint.Project(false, "oft-tracing-validator"))
	input := stopEvent(t, root)
	for wait := 10 * time.Millisecond; ; wait *= 2 {
		stdout, stderr, handled := interrupt(t, root, input, wait)
		if handled {
			action, reason := turnDecision(t, stdout)
			expectDecision(t, action, reason, codingagentflow.EndTurn, "")
			return
		}
		if wait > 5*time.Second {
			t.Fatalf("CAF ended by SIGTERM after every wait; stderr %q", stderr)
		}
	}
}

// interrupt starts CAF, sends SIGTERM after the wait, and then writes the Stop event. It reports false when the SIGTERM
// ended CAF before CAF handled signals.
func interrupt(t *testing.T, directory, input string, wait time.Duration) (string, string, bool) {
	t.Helper()
	command := exec.Command(cafBinary, "validate", "--agent", "codex")
	command.Dir = directory
	stdin, err := command.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	var stdout, stderr strings.Builder
	command.Stdout = &stdout
	command.Stderr = &stderr
	if err := command.Start(); err != nil {
		t.Fatal(err)
	}
	time.Sleep(wait)
	if err := command.Process.Signal(syscall.SIGTERM); err != nil {
		t.Fatal(err)
	}
	// CAF may have ended already, so the write can fail.
	_, _ = stdin.Write([]byte(input))
	_ = stdin.Close()
	err = command.Wait()
	var exitError *exec.ExitError
	if errors.As(err, &exitError) {
		if status, ok := exitError.Sys().(syscall.WaitStatus); ok && status.Signaled() && status.Signal() == syscall.SIGTERM {
			return stdout.String(), stderr.String(), false
		}
	}
	if err != nil {
		t.Fatalf("got %v and stderr %q, want exit 0", err, stderr.String())
	}
	return stdout.String(), stderr.String(), true
}
