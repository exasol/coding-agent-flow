// Package cli implements the machine-facing CAF command contract.
package cli

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"

	"github.com/exasol/coding-agent-flow/internal/global"
	"github.com/exasol/coding-agent-flow/internal/validationentrypoint/adapter/codex"
	"github.com/exasol/coding-agent-flow/internal/validationentrypoint/domain"
)

const (
	exitSuccess                  = 0
	exitFinding                  = 1
	exitToolFailure              = 2
	agentTurnValidationErrorCode = "E-CAF-16"
)

type validationRunner interface {
	Run(context.Context, global.TargetProject) (domain.ValidationReport, error)
}

type agentTurnValidator interface {
	Validate(context.Context, domain.StopEvent) (domain.TurnDecision, error)
}

// Run executes CAF using injected use cases, streams, and working-directory discovery.
func Run(ctx context.Context, args []string, stdin io.Reader, stdout io.Writer, stderr io.Writer,
	getwd func() (string, error), runner validationRunner, turnValidator agentTurnValidator,
) int {
	// [impl -> dsn~validation-command~1]
	if len(args) == 0 || args[0] != "validate" {
		fmt.Fprintln(stderr, "Usage: caf validate [--agent codex]")
		return exitToolFailure
	}

	flags := flag.NewFlagSet("caf validate", flag.ContinueOnError)
	flags.SetOutput(stderr)
	agentName := flags.String("agent", "", "coding-agent protocol: codex")
	if err := flags.Parse(args[1:]); err != nil {
		return exitToolFailure
	}
	if flags.NArg() != 0 {
		fmt.Fprintln(stderr, "caf validate does not accept positional arguments")
		return exitToolFailure
	}

	if *agentName == "" {
		return runCI(ctx, stdout, stderr, getwd, runner)
	}
	if *agentName != "codex" {
		fmt.Fprintf(stderr, "unsupported agent %q; expected codex\n", *agentName)
		return exitToolFailure
	}
	return runCodex(ctx, stdin, stdout, stderr, turnValidator)
}

func runCodex(ctx context.Context, stdin io.Reader, stdout io.Writer, stderr io.Writer, validator agentTurnValidator) int {
	// [impl -> dsn~stop-hook-call~1]
	input, err := codex.DecodeStop(stdin)
	if err != nil {
		fmt.Fprintln(stderr, err)
		if encodeErr := codex.EncodeInvalidStop(stdout); encodeErr != nil {
			fmt.Fprintln(stderr, "CAF could not encode the Codex Stop response")
			return exitToolFailure
		}
		return exitSuccess
	}

	event := domain.NewStopEvent(global.NewTargetProject(input.WorkingDirectory), input.ContinuationActive)
	targetProject, err := findTargetProject(input.WorkingDirectory)
	if err != nil {
		if errors.Is(err, errProjectNotConfigured) {
			return writeCodexDecision(domain.NewTurnDecision(event, domain.NewValidationReport(nil), nil), stdout, stderr)
		}
		fmt.Fprintln(stderr, err)
		decision := domain.NewFailedTurnDecision(event, targetProjectErrorCode)
		return writeCodexDecision(decision, stdout, stderr)
	}
	event = domain.NewStopEvent(targetProject, input.ContinuationActive)
	decision, err := validator.Validate(ctx, event)
	if err != nil {
		fmt.Fprintln(stderr, "CAF could not validate the agent turn")
		decision = domain.NewFailedTurnDecision(event, agentTurnValidationErrorCode)
	}
	return writeCodexDecision(decision, stdout, stderr)
}

func writeCodexDecision(decision domain.TurnDecision, stdout io.Writer, stderr io.Writer) int {
	if err := codex.EncodeStop(decision, stdout); err != nil {
		fmt.Fprintln(stderr, "CAF could not encode the Codex Stop response")
		return exitToolFailure
	}
	return exitSuccess
}

func runCI(ctx context.Context, stdout io.Writer, stderr io.Writer, getwd func() (string, error), runner validationRunner) int {
	workingDirectory, err := getwd()
	if err != nil {
		fmt.Fprintln(stderr, targetProjectError(err))
		return exitToolFailure
	}
	targetProject, err := findTargetProject(workingDirectory)
	if err != nil {
		if errors.Is(err, errProjectNotConfigured) {
			err = targetProjectError(err)
		}
		fmt.Fprintln(stderr, err)
		return exitToolFailure
	}
	report, err := runner.Run(ctx, targetProject)
	if err != nil {
		// [impl -> req~target-project-problem-location~1]
		fmt.Fprintln(stderr, err)
		return exitToolFailure
	}
	return writeCIReport(report, stdout, stderr)
}

func writeCIReport(report domain.ValidationReport, stdout io.Writer, stderr io.Writer) int {
	// [impl -> dsn~validation-command-output~1]
	if err := json.NewEncoder(stdout).Encode(report); err != nil {
		fmt.Fprintln(stderr, "CAF could not encode the CI result")
		return exitToolFailure
	}
	switch report.Status() {
	case domain.Pass, domain.NotApplicable:
		return exitSuccess
	case domain.Finding:
		return exitFinding
	default:
		return exitToolFailure
	}
}
