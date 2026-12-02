// Package codex maps the Codex Stop-hook protocol to Validation Entry Point domain types.
package codex

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"

	exaerror "github.com/exasol/error-reporting-go"

	"github.com/exasol/coding-agent-flow/internal/validationentrypoint/domain"
)

const (
	maximumHookInputSize = 1 << 20
	invalidStopEventCode = "E-CAF-17"
)

// StopInput contains the provider-neutral values that the CLI needs before it can build a StopEvent.
type StopInput struct {
	WorkingDirectory   string
	ContinuationActive bool
}

type stopEventPayload struct {
	WorkingDirectory string `json:"cwd"`
	HookEventName    string `json:"hook_event_name"`
	StopHookActive   *bool  `json:"stop_hook_active"`
}

type stopResponse struct {
	Decision      string `json:"decision,omitempty"`
	Reason        string `json:"reason,omitempty"`
	SystemMessage string `json:"systemMessage,omitempty"`
}

// DecodeStop reads one bounded Codex Stop event and keeps only the values used by CAF.
func DecodeStop(input io.Reader) (StopInput, error) {
	// [impl -> dsn~codex-stop-event~1]
	data, err := io.ReadAll(io.LimitReader(input, maximumHookInputSize+1))
	if err != nil {
		return StopInput{}, invalidStopEventError()
	}
	if len(data) > maximumHookInputSize {
		return StopInput{}, invalidStopEventError()
	}

	decoder := json.NewDecoder(bytes.NewReader(data))
	var payload stopEventPayload
	if err := decoder.Decode(&payload); err != nil {
		return StopInput{}, invalidStopEventError()
	}
	var extra any
	if err := decoder.Decode(&extra); !errors.Is(err, io.EOF) {
		return StopInput{}, invalidStopEventError()
	}
	if payload.HookEventName != "Stop" || payload.WorkingDirectory == "" || payload.StopHookActive == nil {
		return StopInput{}, invalidStopEventError()
	}
	return StopInput{WorkingDirectory: payload.WorkingDirectory, ContinuationActive: *payload.StopHookActive}, nil
}

// EncodeStop writes the Codex response for a TurnDecision.
func EncodeStop(decision domain.TurnDecision, output io.Writer) error {
	// [impl -> dsn~codex-stop-response~1]
	response := stopResponse{}
	switch decision.Action() {
	case domain.ContinueTurn:
		response.Decision = "block"
		response.Reason = decision.Reason()
	case domain.EndTurn:
		response.SystemMessage = decision.Reason()
	default:
		return fmt.Errorf("unsupported turn action %q", decision.Action())
	}
	return json.NewEncoder(output).Encode(response)
}

// EncodeInvalidStop lets Codex stop and reports a safe error after an invalid Stop event.
func EncodeInvalidStop(output io.Writer) error {
	// [impl -> dsn~invalid-stop-event~1]
	return json.NewEncoder(output).Encode(stopResponse{SystemMessage: invalidStopEventCode + ": CAF could not read a valid Stop event."})
}

func invalidStopEventError() error {
	return exaerror.New(invalidStopEventCode).
		Message("CAF could not read a valid Codex Stop event.").
		Mitigation("Send one Codex Stop event JSON object with hook_event_name, cwd, and stop_hook_active.")
}
