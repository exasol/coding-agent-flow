// Package cli implements the machine-facing CAF command contract.
package cli

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"

	exaerror "github.com/exasol/error-reporting-go"

	"github.com/exasol/coding-agent-flow/internal/global"
	"github.com/exasol/coding-agent-flow/internal/validationentrypoint/adapter/codex"
	"github.com/exasol/coding-agent-flow/internal/validationentrypoint/domain"
)

const (
	exitSuccess                  = 0
	exitFinding                  = 1
	exitToolFailure              = 2
	agentTurnValidationErrorCode = "E-CAF-16"
	targetProjectErrorCode       = "E-CAF-14"
)

var errProjectNotConfigured = errors.New("no .caf.yaml found from the working directory to the filesystem root")

type validationRunner interface {
	Run(context.Context, global.TargetProject) (domain.ValidationReport, error)
}

type targetProjectFinder interface {
	Find(start domain.StartDirectory) (global.TargetProject, bool, error)
}

type agentTurnValidator interface {
	Validate(context.Context, domain.StopEvent) (domain.TurnDecision, error)
}

// Run executes CAF using injected use cases, streams, and working directory.
func Run(ctx context.Context, args []string, stdin io.Reader, stdout io.Writer, stderr io.Writer,
	getwd func() (string, error), finder targetProjectFinder, runner validationRunner, turnValidator agentTurnValidator,
) int {
	if len(args) > 0 && args[0] == "install" {
		// [impl -> dsn~codex-stop-hook-installation~1]
		return runInstallHooks(args[1:], stdout, stderr, getwd, finder)
	}
	// [impl -> dsn~validation-command~1]
	if len(args) == 0 || args[0] != "validate" {
		writeUsage(stderr)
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
		return runCI(ctx, stdout, stderr, getwd, finder, runner)
	}
	if *agentName != "codex" {
		fmt.Fprintf(stderr, "unsupported agent %q; expected codex\n", *agentName)
		return exitToolFailure
	}
	return runCodex(ctx, stdin, stdout, stderr, finder, turnValidator)
}

// writeUsage prints every supported top-level CAF command.
func writeUsage(output io.Writer) {
	fmt.Fprintln(output, "Usage: caf validate [--agent codex]")
	fmt.Fprintln(output, "       caf install hooks --agent codex [--scope user|project]")
}

func runCodex(ctx context.Context, stdin io.Reader, stdout io.Writer, stderr io.Writer, finder targetProjectFinder,
	validator agentTurnValidator,
) int {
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

	targetProject, found, err := finder.Find(domain.NewStartDirectory(input.WorkingDirectory))
	if err != nil {
		fmt.Fprintln(stderr, targetProjectError(err))
		decision := domain.NewTargetProjectFailedTurnDecision(input.ContinuationActive, targetProjectErrorCode)
		return writeCodexDecision(decision, stdout, stderr)
	}
	if !found {
		return writeCodexDecision(domain.NewNoTargetProjectTurnDecision(), stdout, stderr)
	}
	event := domain.NewStopEvent(targetProject, input.ContinuationActive)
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

func runCI(ctx context.Context, stdout io.Writer, stderr io.Writer, getwd func() (string, error), finder targetProjectFinder,
	runner validationRunner,
) int {
	workingDirectory, err := getwd()
	if err != nil {
		fmt.Fprintln(stderr, targetProjectError(err))
		return exitToolFailure
	}
	targetProject, found, err := finder.Find(domain.NewStartDirectory(workingDirectory))
	if err != nil {
		fmt.Fprintln(stderr, targetProjectError(err))
		return exitToolFailure
	}
	if !found {
		fmt.Fprintln(stderr, targetProjectError(errProjectNotConfigured))
		return exitToolFailure
	}
	report, err := runner.Run(ctx, targetProject)
	if err != nil {
		// [impl -> dsn~validation-command-output~1]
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

func targetProjectError(cause error) error {
	return exaerror.New(targetProjectErrorCode).
		Message("CAF could not find the Target Project: {{cause|uq}}.").
		Parameter("cause", cause).
		Mitigation("Run CAF inside a Target Project that contains .caf.yaml.")
}
