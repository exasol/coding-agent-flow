// Package codex maps the Codex Stop-hook protocol to Validation Entry Point domain types.
package codex

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"

	exaerror "github.com/exasol/error-reporting-go"

	"github.com/exasol/coding-agent-flow/internal/validationentrypoint/domain"
)

const (
	maximumHookInputSize = 1 << 20
	invalidStopEventCode = "E-CAF-15"
)

type stopEventPayload struct {
	WorkingDirectory string `json:"cwd"`
	HookEventName    string `json:"hook_event_name"`
	StopHookActive   *bool  `json:"stop_hook_active"`
}

// DecodeStop reads one Codex Stop event of at most 1 MiB and returns its working directory
// as the Start Directory. The second return value is the event's stop_hook_active flag.
// It is true when a Stop hook has already caused Codex to continue the turn.
func DecodeStop(input io.Reader) (domain.StartDirectory, bool, error) {
	// [impl -> dsn~codex-stop-event~1]
	data, err := io.ReadAll(io.LimitReader(input, maximumHookInputSize+1))
	if err != nil || len(data) > maximumHookInputSize {
		return domain.StartDirectory{}, false, invalidStopEventError()
	}

	decoder := json.NewDecoder(bytes.NewReader(data))
	var payload stopEventPayload
	if err := decoder.Decode(&payload); err != nil {
		return domain.StartDirectory{}, false, invalidStopEventError()
	}
	var extra any
	if err := decoder.Decode(&extra); !errors.Is(err, io.EOF) {
		return domain.StartDirectory{}, false, invalidStopEventError()
	}
	if payload.HookEventName != "Stop" || payload.WorkingDirectory == "" || payload.StopHookActive == nil {
		return domain.StartDirectory{}, false, invalidStopEventError()
	}
	return domain.NewStartDirectory(payload.WorkingDirectory), *payload.StopHookActive, nil
}

func invalidStopEventError() error {
	return exaerror.New(invalidStopEventCode).
		Message("CAF could not read a valid Codex Stop event.").
		Mitigation("Send one Codex Stop event JSON object with hook_event_name, cwd, and stop_hook_active.")
}
