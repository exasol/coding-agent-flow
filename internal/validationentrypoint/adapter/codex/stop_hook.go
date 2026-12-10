package codex

import (
	"context"
	"fmt"
	"io"

	exaerror "github.com/exasol/error-reporting-go"

	"github.com/exasol/coding-agent-flow/internal/global"
	"github.com/exasol/coding-agent-flow/internal/validationentrypoint/domain"
)

const targetProjectErrorCode = "E-CAF-14"

type turnValidator interface {
	Validate(context.Context, domain.StopEvent) (domain.TurnDecision, error)
}

type targetProjectFinder interface {
	Find(start domain.StartDirectory) (global.TargetProject, bool, error)
}

// Answers Codex Stop events with the Agent Turn Validator. It keeps no state between calls.
type StopHook struct {
	finder    targetProjectFinder
	validator turnValidator
}

// Creates a StopHook that finds the Target Project with finder and validates it with validator.
func NewStopHook(finder targetProjectFinder, validator turnValidator) StopHook {
	return StopHook{finder: finder, validator: validator}
}

// Reads one Stop event from input and writes one Stop response to output. Raw causes go to diagnostics. Returns an
// error only when the response cannot be written.
func (hook StopHook) Handle(ctx context.Context, input io.Reader, output io.Writer, diagnostics io.Writer) error {
	// [impl -> dsn~stop-hook-call~2]
	start, continuationActive, err := DecodeStop(input)
	if err != nil {
		fmt.Fprintln(diagnostics, err)
		return EncodeInvalidStop(output)
	}
	targetProject, found, err := hook.finder.Find(start)
	if err != nil {
		fmt.Fprintln(diagnostics, targetProjectError(err))
		return EncodeStop(domain.NewTargetProjectFailedTurnDecision(continuationActive, targetProjectErrorCode), output)
	}
	if !found {
		return EncodeStop(domain.NewNoTargetProjectTurnDecision(), output)
	}
	decision, err := hook.validator.Validate(ctx, domain.NewStopEvent(targetProject, continuationActive))
	if err != nil {
		// The Agent Turn Validator returns an error only when ctx ends, so there is no Validation Report to act on.
		fmt.Fprintln(diagnostics, "CAF stopped before the validation ended")
		return EncodeStop(domain.TurnDecision{}, output)
	}
	return EncodeStop(decision, output)
}

func targetProjectError(cause error) error {
	return exaerror.New(targetProjectErrorCode).
		Message("CAF could not find the Target Project: {{cause|uq}}.").
		Parameter("cause", cause).
		Mitigation("Run CAF inside a Target Project that contains .caf.yaml.")
}
