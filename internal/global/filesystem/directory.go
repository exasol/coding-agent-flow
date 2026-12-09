// Package filesystem gives the adapters of all domains access to the Target Project in the file system.
package filesystem

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"

	exaerror "github.com/exasol/error-reporting-go"

	"github.com/exasol/coding-agent-flow/internal/global"
)

// ResolveDirectory returns the Target Project Path as an absolute path with symbolic links resolved. The path must lead to
// a directory. Tools read a missing path or a symbolic link as an empty project, so adapters pass them the resolved directory.
func ResolveDirectory(targetProject global.TargetProject) (string, error) {
	// [impl -> req~target-project-directory~1]
	// [impl -> req~target-project-path-error~1]
	// [impl -> dsn~filesystem-directory~1]
	directory, err := ResolvePath(targetProject.Path())
	var problem *PathProblem
	if errors.As(err, &problem) {
		return "", exaerror.New("E-CAF-13").
			Message("The Target Project Path {{path}} {{problem|uq}}.").
			Parameter("path", problem.Path).
			Parameter("problem", problem.Kind).
			Mitigation("Pass the path of a readable Target Project directory.")
	}
	return directory, err
}

// Tells why a path leads to no readable directory. Each caller reports it with its own error code.
type PathProblem struct {
	Path string
	// The problem, such as "is missing".
	Kind string
}

func (problem *PathProblem) Error() string {
	return "the path " + problem.Path + " " + problem.Kind
}

// Applies the directory rules of ResolveDirectory to any path. A path to no readable directory gives a *PathProblem.
func ResolvePath(path string) (string, error) {
	if path == "" {
		return "", &PathProblem{path, "is empty"}
	}
	resolved, err := filepath.EvalSymlinks(path)
	if errors.Is(err, fs.ErrNotExist) {
		return "", &PathProblem{path, "is missing"}
	}
	if err != nil {
		return "", &PathProblem{path, "is unreadable"}
	}
	info, err := os.Stat(resolved)
	if err != nil {
		return "", &PathProblem{path, "is unreadable"}
	}
	if !info.IsDir() {
		return "", &PathProblem{path, "is no directory"}
	}
	return filepath.Abs(resolved)
}
