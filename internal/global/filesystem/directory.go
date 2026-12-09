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
	return ResolvePath(targetProject.Path())
}

// ResolvePath applies the Target Project directory rules of ResolveDirectory to a path, such as the directory where
// the Target Project search starts.
func ResolvePath(path string) (string, error) {
	// [impl -> req~target-project-directory~1]
	// [impl -> req~target-project-path-error~1]
	// [impl -> dsn~filesystem-directory~1]
	if path == "" {
		return "", pathError(path, "is empty")
	}
	resolved, err := filepath.EvalSymlinks(path)
	if errors.Is(err, fs.ErrNotExist) {
		return "", pathError(path, "is missing")
	}
	if err != nil {
		return "", pathError(path, "is unreadable")
	}
	info, err := os.Stat(resolved)
	if err != nil {
		return "", pathError(path, "is unreadable")
	}
	if !info.IsDir() {
		return "", pathError(path, "is no directory")
	}
	return filepath.Abs(resolved)
}

func pathError(path, problem string) error {
	return exaerror.New("E-CAF-13").
		Message("The Target Project Path {{path}} {{problem|uq}}.").
		Parameter("path", path).
		Parameter("problem", problem).
		Mitigation("Pass the path of a readable Target Project directory.")
}
