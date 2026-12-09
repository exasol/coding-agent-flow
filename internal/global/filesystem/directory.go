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
	return resolve(targetProject.Path(), targetProjectPathError)
}

// ResolveStartDirectory applies the rules of ResolveDirectory to the Start Directory.
func ResolveStartDirectory(path string) (string, error) {
	return resolve(path, startDirectoryError)
}

func resolve(path string, problemError func(path, problem string) error) (string, error) {
	if path == "" {
		return "", problemError(path, "is empty")
	}
	resolved, err := filepath.EvalSymlinks(path)
	if errors.Is(err, fs.ErrNotExist) {
		return "", problemError(path, "is missing")
	}
	if err != nil {
		return "", problemError(path, "is unreadable")
	}
	info, err := os.Stat(resolved)
	if err != nil {
		return "", problemError(path, "is unreadable")
	}
	if !info.IsDir() {
		return "", problemError(path, "is no directory")
	}
	return filepath.Abs(resolved)
}

func targetProjectPathError(path, problem string) error {
	return exaerror.New("E-CAF-13").
		Message("The Target Project Path {{path}} {{problem|uq}}.").
		Parameter("path", path).
		Parameter("problem", problem).
		Mitigation("Pass the path of a readable Target Project directory.")
}

func startDirectoryError(path, problem string) error {
	return exaerror.New("E-CAF-17").
		Message("The Start Directory {{path}} {{problem|uq}}.").
		Parameter("path", path).
		Parameter("problem", problem).
		Mitigation("Start CAF in a readable directory.")
}
