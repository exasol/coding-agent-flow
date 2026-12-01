// Package openfasttrace implements OFTTracer with the OpenFastTrace command line.
package openfasttrace

import (
	"context"
	"errors"
	"fmt"
	"os/exec"

	"github.com/exasol/coding-agent-flow/internal/global"
	"github.com/exasol/coding-agent-flow/internal/global/filesystem"
	"github.com/exasol/coding-agent-flow/internal/oftvalidation/application/port"
	"github.com/exasol/coding-agent-flow/internal/oftvalidation/domain"
)

// OpenFastTrace exit codes, see "oft help".
const (
	exitTracingDefects  = 1
	exitCommandLineFail = 2
)

type Adapter struct{}

var _ port.OFTTracer = Adapter{}

func NewAdapter() Adapter {
	return Adapter{}
}

// Trace runs OpenFastTrace on the Target Project and reads its ASpec report. Exit code 0 is valid tracing, exit code 1 is tracing with defects, and a cancellation or any other result is an error. It keeps the ASpec report and the diagnostics within the limits of runBounded.
func (Adapter) Trace(ctx context.Context, targetProject global.TargetProject) (domain.OFTValidation, error) {
	// [impl -> req~oft-requirements-detection~1]
	// [impl -> req~target-project-path~1]
	// [impl -> req~target-project-read-only~1]
	root, err := filesystem.ResolveDirectory(targetProject)
	if err != nil {
		return domain.OFTValidation{}, err
	}
	jar, err := locateJar(ctx)
	if err != nil {
		return domain.OFTValidation{}, err
	}
	output, stderr, err := runBounded(ctx, maximumReportSize, "java", "-jar", jar, "trace", "--output-format", "aspec", root)
	if ctxErr := ctx.Err(); ctxErr != nil {
		return domain.OFTValidation{}, ctxErr
	}
	traceSucceeded, err := traceResult(err)
	if err != nil {
		return domain.OFTValidation{}, withDiagnosis(err, stderr, root)
	}
	validation, err := readASpecReport(output, traceSucceeded)
	if err != nil {
		return domain.OFTValidation{}, withDiagnosis(err, stderr, root)
	}
	return validation, nil
}

// traceResult maps the result of the OpenFastTrace run: exit code 0 is valid tracing, exit code 1 is tracing with
// defects, and every other result is a tool failure. Exit code 1 also needs a readable ASpec report.
func traceResult(runError error) (bool, error) {
	// [impl -> dsn~openfasttrace-command~1]
	if runError == nil {
		return true, nil
	}
	var exitError *exec.ExitError
	if !errors.As(runError, &exitError) {
		return false, fmt.Errorf("run OpenFastTrace: %w", runError)
	}
	switch exitError.ExitCode() {
	case exitTracingDefects:
		return false, nil
	case exitCommandLineFail:
		return false, fmt.Errorf("run OpenFastTrace: command-line error (exit code %d)", exitCommandLineFail)
	default:
		return false, fmt.Errorf("run OpenFastTrace: unexpected exit code %d", exitError.ExitCode())
	}
}
