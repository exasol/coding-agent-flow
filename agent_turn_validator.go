package codingagentflow

import (
	"github.com/exasol/coding-agent-flow/internal/validationentrypoint/application/service"
	"github.com/exasol/coding-agent-flow/internal/validationentrypoint/domain"
)

// StopEvent is what CAF receives from a Stop Hook: the Target Project and the Continuation Active flag.
type StopEvent = domain.StopEvent

// TurnDecision is the result of the Agent Turn Validator: the action and the reason.
type TurnDecision = domain.TurnDecision

// TurnAction is end_turn or continue_turn.
type TurnAction = domain.TurnAction

const (
	EndTurn      = domain.EndTurn
	ContinueTurn = domain.ContinueTurn
)

// AgentTurnValidator validates the Target Project of a StopEvent and returns a TurnDecision.
type AgentTurnValidator = service.AgentTurnValidator

// AgentTurnValidatorOption configures an AgentTurnValidator created for an existing ValidationRunner.
type AgentTurnValidatorOption func(AgentTurnValidator) AgentTurnValidator

// NewStopEvent creates a StopEvent. continuationActive reports that the Agent Turn already continued because of a Stop Hook.
func NewStopEvent(targetProject TargetProject, continuationActive bool) StopEvent {
	return domain.NewStopEvent(targetProject, continuationActive)
}

// NewAgentTurnValidator creates an AgentTurnValidator that validates with the ValidationRunner of NewValidationRunner.
func NewAgentTurnValidator() (AgentTurnValidator, error) {
	runner, err := NewValidationRunner()
	if err != nil {
		return AgentTurnValidator{}, err
	}
	return service.NewAgentTurnValidator(runner), nil
}

// NewAgentTurnValidatorWithRunner creates an AgentTurnValidator that shares an existing ValidationRunner.
func NewAgentTurnValidatorWithRunner(runner ValidationRunner, options ...AgentTurnValidatorOption) AgentTurnValidator {
	validator := service.NewAgentTurnValidator(runner)
	for _, option := range options {
		validator = option(validator)
	}
	return validator
}

// WithErrorReporter reports Validation Runner errors before the AgentTurnValidator converts them to a TurnDecision.
func WithErrorReporter(reporter func(error)) AgentTurnValidatorOption {
	return func(validator AgentTurnValidator) AgentTurnValidator {
		return validator.WithErrorReporter(reporter)
	}
}
