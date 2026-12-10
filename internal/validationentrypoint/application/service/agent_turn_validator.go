package service

import (
	"context"

	"github.com/exasol/coding-agent-flow/internal/validationentrypoint/application/port"
	"github.com/exasol/coding-agent-flow/internal/validationentrypoint/domain"
)

// runnerErrorValidation is the validation name of a recorded Validation Runner error, which belongs to no Validation.
const runnerErrorValidation = ""

// AgentTurnValidator validates the Target Project of a Stop Event and returns a Turn Decision. It keeps no state between
// calls.
type AgentTurnValidator struct {
	runner      ValidationRunner
	diagnostics port.DiagnosticsSink
}

// NewAgentTurnValidator creates an AgentTurnValidator that validates with the runner.
func NewAgentTurnValidator(runner ValidationRunner) AgentTurnValidator {
	return AgentTurnValidator{runner: runner, diagnostics: discardedDiagnostics{}}
}

// Returns the validator with the sink that receives the raw cause of each Validation Runner error. The raw cause of a
// tool failure goes to the DiagnosticsSink of the runner.
func (validator AgentTurnValidator) WithDiagnosticsSink(sink port.DiagnosticsSink) AgentTurnValidator {
	validator.diagnostics = sink
	return validator
}

// Validate runs the Validation Runner on the Target Project of the event and decides from the Validation Report, or from
// the error code of a Validation Runner error. It returns an error only when ctx ends.
func (validator AgentTurnValidator) Validate(ctx context.Context, event domain.StopEvent) (domain.TurnDecision, error) {
	// [impl -> req~agent-turn-validation~1]
	report, err := validator.runner.Run(ctx, event.TargetProject())
	if ctxErr := ctx.Err(); ctxErr != nil {
		return domain.TurnDecision{}, ctxErr
	}
	if err != nil {
		record(validator.diagnostics, runnerErrorValidation, err.Error())
		return domain.NewFailedTurnDecision(event, errorCode(err)), nil
	}
	return domain.NewTurnDecision(event, report, validator.runner.validationNames()), nil
}
