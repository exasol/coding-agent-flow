package codex

import (
	"strings"
	"testing"
)

// [utest -> dsn~codex-stop-event~1]
func TestDecodeStopReadsRequiredFieldsAndIgnoresOtherFields(t *testing.T) {
	input := `{"cwd":"/project","hook_event_name":"Stop","stop_hook_active":true,"transcript_path":"secret"}`

	start, continuationActive, err := DecodeStop(strings.NewReader(input))

	if err != nil || start.Path() != "/project" || !continuationActive {
		t.Fatalf("got start %q, continuation active %t, error %v", start.Path(), continuationActive, err)
	}
}

// [utest -> dsn~codex-stop-event~1]
func TestDecodeStopRejectsInvalidInput(t *testing.T) {
	for name, input := range map[string]string{
		"invalid JSON":        `{`,
		"multiple values":     `{"cwd":"/project","hook_event_name":"Stop","stop_hook_active":true} {}`,
		"missing event name":  `{"cwd":"/project","stop_hook_active":true}`,
		"missing cwd":         `{"hook_event_name":"Stop","stop_hook_active":true}`,
		"missing active flag": `{"cwd":"/project","hook_event_name":"Stop"}`,
		"wrong event":         `{"cwd":"/project","hook_event_name":"Other","stop_hook_active":true}`,
		"oversized":           strings.Repeat(" ", maximumHookInputSize+1) + "true",
	} {
		_, _, err := DecodeStop(strings.NewReader(input))
		if err == nil || !strings.Contains(err.Error(), invalidStopEventCode) {
			t.Errorf("%s: got %v, want %s", name, err, invalidStopEventCode)
		}
	}
}
