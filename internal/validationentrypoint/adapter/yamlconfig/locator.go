package yamlconfig

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"

	exaerror "github.com/exasol/error-reporting-go"

	"github.com/exasol/coding-agent-flow/internal/global"
	"github.com/exasol/coding-agent-flow/internal/global/filesystem"
	"github.com/exasol/coding-agent-flow/internal/validationentrypoint/application/port"
	"github.com/exasol/coding-agent-flow/internal/validationentrypoint/domain"
)

// Locator finds .caf.yaml from a directory up to the filesystem root. The Reader checks the found file itself.
type Locator struct {
	// boundary is the last directory that Locate searches. It is empty in production, so Locate searches up to the
	// filesystem root. Tests set it to keep .caf.yaml files in ancestor directories of their fixture out of the search.
	boundary string
	lstat    func(string) (fs.FileInfo, error)
}

var _ port.TargetProjectLocator = Locator{}

// Locate resolves start with the shared Target Project filesystem rules and returns the nearest directory from there
// up to the filesystem root that holds .caf.yaml.
func (locator Locator) Locate(start domain.StartDirectory) (global.TargetProject, bool, error) {
	// [impl -> dsn~validation-command~1]
	directory, err := filesystem.ResolvePath(start.Path())
	if err != nil {
		return global.TargetProject{}, false, startDirectoryError(err)
	}
	resolvedStart := directory
	lstat := locator.lstat
	if lstat == nil {
		lstat = os.Lstat
	}
	for {
		_, err := lstat(filepath.Join(directory, FileName))
		if err == nil {
			return global.NewTargetProject(directory), true, nil
		}
		if errors.Is(err, fs.ErrPermission) && directory == resolvedStart {
			return global.TargetProject{}, false, startDirectoryError(&filesystem.PathProblem{Path: start.Path(), Kind: "is unreadable"})
		}
		if !errors.Is(err, fs.ErrNotExist) {
			return global.TargetProject{}, false, err
		}
		parent := filepath.Dir(directory)
		if parent == directory || directory == locator.boundary {
			return global.TargetProject{}, false, nil
		}
		directory = parent
	}
}

// Gives a problem of the Start Directory its own error code.
func startDirectoryError(err error) error {
	// [impl -> req~start-directory-error~1]
	var problem *filesystem.PathProblem
	if !errors.As(err, &problem) {
		return err
	}
	return exaerror.New("E-CAF-17").
		Message("The Start Directory {{path}} {{problem|uq}}.").
		Parameter("path", problem.Path).
		Parameter("problem", problem.Kind).
		Mitigation("Start CAF in a readable directory.")
}
