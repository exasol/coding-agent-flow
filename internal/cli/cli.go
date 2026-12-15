// Package cli implements the machine-facing CAF command contract.
package cli

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"

	exaerror "github.com/exasol/error-reporting-go"
	"github.com/spf13/cobra"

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
	application := commandApplication{
		ctx:           ctx,
		stdin:         stdin,
		stdout:        stdout,
		stderr:        stderr,
		getwd:         getwd,
		finder:        finder,
		runner:        runner,
		turnValidator: turnValidator,
	}
	root := application.rootCommand()
	root.SetArgs(args)
	if err := root.ExecuteContext(ctx); err != nil {
		fmt.Fprintln(stderr, err)
		fmt.Fprint(stderr, root.UsageString())
		return exitToolFailure
	}
	return application.exitCode
}

// commandApplication holds the injected dependencies and the exit status selected by a command.
type commandApplication struct {
	ctx           context.Context
	stdin         io.Reader
	stdout        io.Writer
	stderr        io.Writer
	getwd         func() (string, error)
	finder        targetProjectFinder
	runner        validationRunner
	turnValidator agentTurnValidator
	exitCode      int
}

// rootCommand builds a fresh Cobra command tree for one CAF invocation.
func (application *commandApplication) rootCommand() *cobra.Command {
	root := &cobra.Command{
		Use:           "caf",
		Short:         "Run coding-agent-flow",
		Example:       "  caf validate\n  caf validate --agent codex\n  caf install hooks --agent codex [--scope user|project]",
		SilenceErrors: true,
		SilenceUsage:  true,
		RunE: func(*cobra.Command, []string) error {
			return errors.New("a command is required")
		},
	}
	root.CompletionOptions.DisableDefaultCmd = true
	root.SetIn(application.stdin)
	root.SetOut(application.stdout)
	root.SetErr(application.stderr)
	root.AddCommand(application.validateCommand(), application.installCommand())
	return root
}

// validateCommand routes the existing CI and Codex validation modes.
//
// [impl -> dsn~validation-command~1]
func (application *commandApplication) validateCommand() *cobra.Command {
	var agent string
	command := &cobra.Command{
		Use:   "validate",
		Short: "Run the configured validations",
		Args:  rejectPositionalArguments,
		RunE: func(*cobra.Command, []string) error {
			switch agent {
			case "":
				application.exitCode = runCI(application.ctx, application.stdout, application.stderr, application.getwd, application.finder, application.runner)
			case "codex":
				application.exitCode = runCodex(application.ctx, application.stdin, application.stdout, application.stderr, application.finder, application.turnValidator)
			default:
				return fmt.Errorf("unsupported agent %q; expected codex", agent)
			}
			return nil
		},
	}
	command.Flags().StringVar(&agent, "agent", "", "coding-agent protocol: codex")
	return command
}

// installCommand groups CAF installation resources.
func (application *commandApplication) installCommand() *cobra.Command {
	command := &cobra.Command{
		Use:   "install",
		Short: "Install CAF integrations",
		Args: func(_ *cobra.Command, args []string) error {
			if len(args) != 0 {
				return fmt.Errorf("unsupported installation resource %q; expected hooks", args[0])
			}
			return nil
		},
		RunE: func(*cobra.Command, []string) error {
			return errors.New("an installation resource is required; expected hooks")
		},
	}
	command.AddCommand(application.installHooksCommand())
	return command
}

// installHooksCommand routes the existing Codex Stop Hook installation.
//
// [impl -> req~codex-stop-hook-installation~1]
func (application *commandApplication) installHooksCommand() *cobra.Command {
	var agent, scope string
	command := &cobra.Command{
		Use:   "hooks",
		Short: "Install coding-agent hooks",
		Args:  rejectPositionalArguments,
		RunE: func(*cobra.Command, []string) error {
			if agent != "codex" {
				return fmt.Errorf("unsupported agent %q; expected codex", agent)
			}
			application.exitCode = runInstallCodexHooks(scope, application.stdout, application.stderr, application.getwd, application.finder)
			return nil
		},
	}
	command.Flags().StringVar(&agent, "agent", "", "coding agent: codex")
	command.Flags().StringVar(&scope, "scope", "user", "installation scope: user or project")
	return command
}

func rejectPositionalArguments(command *cobra.Command, args []string) error {
	if len(args) != 0 {
		return fmt.Errorf("%s does not accept positional arguments", command.CommandPath())
	}
	return nil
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
