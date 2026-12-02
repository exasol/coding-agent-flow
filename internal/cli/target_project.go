package cli

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	exaerror "github.com/exasol/error-reporting-go"

	"github.com/exasol/coding-agent-flow/internal/global"
	"github.com/exasol/coding-agent-flow/internal/validationentrypoint/adapter/yamlconfig"
)

const targetProjectErrorCode = "E-CAF-16"

var errProjectNotConfigured = errors.New("no .caf.yaml found from the working directory to the filesystem root")

// findTargetProject searches upward from start for the nearest .caf.yaml. The
// ConfigurationReader validates the discovered file itself.
func findTargetProject(start string) (global.TargetProject, error) {
	// [impl -> dsn~validation-command~1]
	absolute, err := filepath.Abs(start)
	if err != nil {
		return global.TargetProject{}, targetProjectError(err)
	}
	directory, err := filepath.EvalSymlinks(absolute)
	if err != nil {
		return global.TargetProject{}, targetProjectError(err)
	}
	info, err := os.Stat(directory)
	if err != nil || !info.IsDir() {
		if err == nil {
			err = fmt.Errorf("start path is not a directory")
		}
		return global.TargetProject{}, targetProjectError(err)
	}

	for {
		_, err := os.Lstat(filepath.Join(directory, yamlconfig.FileName))
		if err == nil {
			return global.NewTargetProject(directory), nil
		}
		if !os.IsNotExist(err) {
			return global.TargetProject{}, targetProjectError(err)
		}
		parent := filepath.Dir(directory)
		if parent == directory {
			return global.TargetProject{}, errProjectNotConfigured
		}
		directory = parent
	}
}

func targetProjectError(cause error) error {
	return exaerror.New(targetProjectErrorCode).
		Message("CAF could not find the Target Project: {{cause|uq}}.").
		Parameter("cause", cause).
		Mitigation("Run CAF inside a Target Project that contains .caf.yaml.")
}
