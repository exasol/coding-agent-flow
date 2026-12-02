package codex

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"github.com/exasol/coding-agent-flow/internal/global"
	"github.com/exasol/coding-agent-flow/internal/validationentrypoint/domain"
)

// [utest -> dsn~codex-stop-event~1]
func TestDecodeStopReadsRequiredFieldsAndIgnoresOtherFields(t *testing.T) {
	input := `{"cwd":"/project","hook_event_name":"Stop","stop_hook_active":true,"transcript_path":"secret"}`

	result, err := DecodeStop(strings.NewReader(input))

	if err != nil || result.WorkingDirectory != "/project" || !result.ContinuationActive {
		t.Fatalf("got %+v, %v", result, err)
	}
}

func TestDecodeStopRejectsInvalidInput(t *testing.T) {
	active := "true"
	for name, input := range map[string]string{
		"invalid JSON":        `{`,
		"multiple values":     `{"cwd":"/project","hook_event_name":"Stop","stop_hook_active":true} {}`,
		"missing cwd":         `{"hook_event_name":"Stop","stop_hook_active":true}`,
		"missing active flag": `{"cwd":"/project","hook_event_name":"Stop"}`,
		"wrong event":         `{"cwd":"/project","hook_event_name":"Other","stop_hook_active":true}`,
		"oversized":           strings.Repeat(" ", maximumHookInputSize+1) + active,
	} {
		_, err := DecodeStop(strings.NewReader(input))
		if err == nil || !strings.Contains(err.Error(), invalidStopEventCode) {
			t.Errorf("%s: got %v, want %s", name, err, invalidStopEventCode)
		}
	}
}

// [utest -> dsn~codex-stop-response~1]
func TestEncodeStopMapsEveryTurnDecision(t *testing.T) {
	passing := domain.NewValidationReport([]domain.ValidationResult{domain.NewValidationResult("check", domain.Pass, "PASS", "Passed.")})
	finding := domain.NewValidationReport([]domain.ValidationResult{domain.NewValidationResult("check", domain.Finding, "FINDING", "Fix it.")})
	for name, test := range map[string]struct {
		decision domain.TurnDecision
		want     string
	}{
		"end without reason": {turnDecision(passing, false), `{}`},
		"continue":           {turnDecision(finding, false), `{"decision":"block","reason":"CAF validation reports problems:\n- check: finding FINDING"}`},
		"end with reason":    {turnDecision(finding, true), `{"systemMessage":"CAF validation reports problems:\n- check: finding FINDING"}`},
	} {
		var output bytes.Buffer
		if err := EncodeStop(test.decision, &output); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		assertJSONEqual(t, name, test.want, output.String())
	}
}

func turnDecision(report domain.ValidationReport, continuationActive bool) domain.TurnDecision {
	event := domain.NewStopEvent(global.NewTargetProject("project"), continuationActive)
	return domain.NewTurnDecision(event, report, []string{"check"})
}

func TestEncodeInvalidStopLetsTheAgentStopWithSafeMessage(t *testing.T) {
	// [utest -> dsn~invalid-stop-event~1]
	var output bytes.Buffer
	if err := EncodeInvalidStop(&output); err != nil {
		t.Fatal(err)
	}
	assertJSONEqual(t, "invalid stop", `{"systemMessage":"E-CAF-17: CAF could not read a valid Stop event."}`, output.String())
}

func assertJSONEqual(t *testing.T, name, want, got string) {
	t.Helper()
	var wantValue, gotValue any
	if err := json.Unmarshal([]byte(want), &wantValue); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal([]byte(got), &gotValue); err != nil {
		t.Fatalf("%s: invalid JSON %q: %v", name, got, err)
	}
	wantBytes, _ := json.Marshal(wantValue)
	gotBytes, _ := json.Marshal(gotValue)
	if !bytes.Equal(wantBytes, gotBytes) {
		t.Errorf("%s: got %s, want %s", name, gotBytes, wantBytes)
	}
}
