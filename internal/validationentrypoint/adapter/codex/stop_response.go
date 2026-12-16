package codex

import (
	"encoding/json"
	"fmt"
	"io"

	"github.com/exasol/coding-agent-flow/internal/validationentrypoint/domain"
)

type stopResponse struct {
	Decision      string `json:"decision,omitempty"`
	Reason        string `json:"reason,omitempty"`
	SystemMessage string `json:"systemMessage,omitempty"`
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
		// Omitting decision lets Codex finish the turn and surface any reason as a message.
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
