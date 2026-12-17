package codex

import (
	"bytes"
	"encoding/json"
	"testing"

	"github.com/exasol/coding-agent-flow/internal/global"
	"github.com/exasol/coding-agent-flow/internal/validationentrypoint/domain"
)

// [utest -> dsn~codex-stop-response~1]
func TestEncodeStopMapsEveryTurnDecision(t *testing.T) {
	for name, test := range map[string]struct {
		decision domain.TurnDecision
		want     string
	}{
		"end without reason": {turnDecision(domain.Pass, false), `{}`},
		"continue":           {turnDecision(domain.Finding, false), `{"decision":"block","reason":"CAF validation reports problems:\n- check: finding CODE"}`},
		"end with reason":    {turnDecision(domain.Finding, true), `{"systemMessage":"CAF validation reports problems:\n- check: finding CODE"}`},
	} {
		var output bytes.Buffer
		if err := EncodeStop(test.decision, &output); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		assertJSONEqual(t, name, test.want, output.String())
	}
}

// [utest -> dsn~invalid-stop-event~1]
func TestEncodeInvalidStopLetsTheAgentStopWithSafeMessage(t *testing.T) {
	var output bytes.Buffer
	if err := EncodeInvalidStop(&output); err != nil {
		t.Fatal(err)
	}
	assertJSONEqual(t, "invalid stop", `{"systemMessage":"E-CAF-15: CAF could not read a valid Stop event."}`, output.String())
}

func turnDecision(status domain.ValidationStatus, continuationActive bool) domain.TurnDecision {
	event := domain.NewStopEvent(global.NewTargetProject("project"), continuationActive)
	report := domain.NewValidationReport([]domain.ValidationResult{domain.NewValidationResult("check", status, "CODE", "message")})
	return domain.NewTurnDecision(event, report, []string{"check"})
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
