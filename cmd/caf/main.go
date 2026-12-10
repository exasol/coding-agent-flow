package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	codingagentflow "github.com/exasol/coding-agent-flow"
	"github.com/exasol/coding-agent-flow/internal/cli"
	"github.com/exasol/coding-agent-flow/internal/validationentrypoint/application/service"
)

func main() {
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	runner, err := codingagentflow.NewValidationRunner()
	if err != nil {
		fmt.Fprintln(os.Stderr, "CAF could not create the Validation Runner")
		os.Exit(2)
	}
	turnValidator := service.NewAgentTurnValidator(runner).WithErrorReporter(func(err error) {
		fmt.Fprintln(os.Stderr, err)
	})
	os.Exit(cli.Run(ctx, os.Args[1:], os.Stdin, os.Stdout, os.Stderr, os.Getwd, codingagentflow.NewTargetProjectFinder(), runner, turnValidator))
}
