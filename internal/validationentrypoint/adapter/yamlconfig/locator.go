package yamlconfig

import (
	"os"
	"path/filepath"

	"github.com/exasol/coding-agent-flow/internal/global"
	"github.com/exasol/coding-agent-flow/internal/global/filesystem"
	"github.com/exasol/coding-agent-flow/internal/validationentrypoint/application/port"
)

// Locator finds .caf.yaml from a directory up to the filesystem root. The Reader checks the found file itself.
type Locator struct{}

var _ port.TargetProjectLocator = Locator{}

// Locate resolves start with the shared Target Project filesystem rules and returns the nearest directory from there
// up to the filesystem root that holds .caf.yaml.
func (Locator) Locate(start global.TargetProject) (global.TargetProject, bool, error) {
	// [impl -> dsn~validation-command~1]
	directory, err := filesystem.ResolveDirectory(start)
	if err != nil {
		return global.TargetProject{}, false, err
	}
	for {
		_, err := os.Lstat(filepath.Join(directory, FileName))
		if err == nil {
			return global.NewTargetProject(directory), true, nil
		}
		if !os.IsNotExist(err) {
			return global.TargetProject{}, false, err
		}
		parent := filepath.Dir(directory)
		if parent == directory {
			return global.TargetProject{}, false, nil
		}
		directory = parent
	}
}
