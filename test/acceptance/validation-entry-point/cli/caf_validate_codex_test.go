package cli

import (
	"bytes"
	"encoding/json"
	"os/exec"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/exasol/coding-agent-flow/test/acceptance"
	validationentrypoint "github.com/exasol/coding-agent-flow/test/acceptance/validation-entry-point"
)

// [itest -> dsn~stop-hook-call~2]
// [itest -> dsn~codex-stop-event~1]
// [itest -> dsn~codex-stop-response~1]
// [itest -> dsn~continuation-limit~1]
func TestCAFValidateCodexMapsValidationToStopResponse(t *testing.T) {
	for name, test := range map[string]struct {
		validTracing       bool
		continuationActive bool
		want               string
	}{
		"pass ends turn":               {true, false, `{}`},
		"finding continues turn":       {false, false, `{"decision":"block","reason":"CAF-OFT-TRACING-INVALID"}`},
		"continuation limit ends turn": {false, true, `{"systemMessage":"CAF-OFT-TRACING-INVALID"}`},
	} {
		root := acceptance.WriteFiles(t, project(test.validTracing, "oft-tracing-validator"))
		input, err := json.Marshal(map[string]any{
			"hook_event_name":  "Stop",
			"cwd":              root,
			"stop_hook_active": test.continuationActive,
		})
		if err != nil {
			t.Fatal(err)
		}

		exitCode, stdout, stderr := runCAF(t, root, string(input), "validate", "--agent", "codex")

		if exitCode != 0 || stderr != "" {
			t.Errorf("%s: got exit %d and stderr %q", name, exitCode, stderr)
		}
		assertJSONContains(t, name, test.want, stdout)
	}
}

// [itest -> dsn~invalid-stop-event~1]
func TestCAFValidateCodexLetsAgentStopForInvalidEvent(t *testing.T) {
	exitCode, stdout, stderr := runCAF(t, t.TempDir(), `{`, "validate", "--agent", "codex")

	if exitCode != 0 || !strings.Contains(stderr, "E-CAF-15") {
		t.Fatalf("got exit %d and stderr %q", exitCode, stderr)
	}
	assertJSONContains(t, "invalid event", `{"systemMessage":"E-CAF-15"}`, stdout)
}

// [itest -> dsn~stop-hook-call~2]
func TestCAFValidateCodexReportsInvalidConfiguration(t *testing.T) {
	root := acceptance.WriteFiles(t, []acceptance.File{{
		Path:    ".caf.yaml",
		Content: "version: invalid\nvalidators: [oft-tracing-validator]\n",
	}})
	input, err := json.Marshal(map[string]any{
		"hook_event_name":  "Stop",
		"cwd":              root,
		"stop_hook_active": false,
	})
	if err != nil {
		t.Fatal(err)
	}

	exitCode, stdout, stderr := runCAF(t, root, string(input), "validate", "--agent", "codex")

	if exitCode != 0 || !strings.Contains(stderr, "E-CAF-6") {
		t.Fatalf("got exit %d and stderr %q", exitCode, stderr)
	}
	assertJSONContains(t, "invalid configuration", `{"decision":"block","reason":"E-CAF-6"}`, stdout)
}

// [itest -> dsn~stop-hook-call~2]
func TestCAFValidateCodexIsNotApplicableWithoutProjectConfiguration(t *testing.T) {
	root := t.TempDir()
	validationentrypoint.ExpectNoConfigurationAbove(t, root)
	input, err := json.Marshal(map[string]any{
		"hook_event_name":  "Stop",
		"cwd":              root,
		"stop_hook_active": false,
	})
	if err != nil {
		t.Fatal(err)
	}

	exitCode, stdout, stderr := runCAF(t, root, string(input), "validate", "--agent", "codex")

	if exitCode != 0 || stderr != "" {
		t.Fatalf("got exit %d and stderr %q", exitCode, stderr)
	}
	assertJSONContains(t, "project not configured", `{}`, stdout)
}

// CAF reads standard input to its end, so a SIGTERM before the Stop event interrupts the validation. With invalid
// tracing, a finished validation continues the turn.
//
// [itest -> dsn~stop-hook-call~2]
func TestCAFValidateCodexLetsAgentStopWhenInterrupted(t *testing.T) {
	root := acceptance.WriteFiles(t, project(false, "oft-tracing-validator"))
	input, err := json.Marshal(map[string]any{
		"hook_event_name":  "Stop",
		"cwd":              root,
		"stop_hook_active": false,
	})
	if err != nil {
		t.Fatal(err)
	}
	command := exec.Command(cafBinary, "validate", "--agent", "codex")
	command.Dir = root
	stdin, err := command.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	var stdout, stderr bytes.Buffer
	command.Stdout = &stdout
	command.Stderr = &stderr
	if err := command.Start(); err != nil {
		t.Fatal(err)
	}

	time.Sleep(500 * time.Millisecond)
	if err := command.Process.Signal(syscall.SIGTERM); err != nil {
		t.Fatal(err)
	}
	if _, err := stdin.Write(input); err != nil {
		t.Fatal(err)
	}
	if err := stdin.Close(); err != nil {
		t.Fatal(err)
	}

	if err := command.Wait(); err != nil {
		t.Fatalf("got %v and stderr %q, want exit 0", err, stderr.String())
	}
	assertJSONContains(t, "interrupted", `{}`, stdout.String())
}

func assertJSONContains(t *testing.T, name, wantSubset, got string) {
	t.Helper()
	var want, actual map[string]string
	if err := json.Unmarshal([]byte(wantSubset), &want); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal([]byte(got), &actual); err != nil {
		t.Fatalf("%s: invalid JSON %q: %v", name, got, err)
	}
	for key, value := range want {
		if !strings.Contains(actual[key], value) {
			t.Errorf("%s: field %s got %q, want it to contain %q", name, key, actual[key], value)
		}
	}
	if len(want) == 0 && len(actual) != 0 {
		t.Errorf("%s: got %v, want empty object", name, actual)
	}
}
