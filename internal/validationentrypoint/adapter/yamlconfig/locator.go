package yamlconfig

import (
	"os"
	"path/filepath"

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
}

var _ port.TargetProjectLocator = Locator{}

// Creates a Locator that searches up to boundary, an absolute directory without symbolic links. Tests use it to keep
// .caf.yaml files outside their fixture out of the search.
func NewBoundedLocator(boundary string) Locator {
	return Locator{boundary: boundary}
}

// Locate resolves start with the shared Target Project filesystem rules and returns the nearest directory from there
// up to the filesystem root that holds .caf.yaml.
func (locator Locator) Locate(start domain.StartDirectory) (global.TargetProject, bool, error) {
	// [impl -> dsn~validation-command~1]
	directory, err := filesystem.ResolvePath(start.Path())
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
		if parent == directory || directory == locator.boundary {
			return global.TargetProject{}, false, nil
		}
		directory = parent
	}
}
