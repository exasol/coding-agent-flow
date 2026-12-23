package targetprojectfinder

import (
	"os"
	"path/filepath"
	"testing"

	validationentrypoint "github.com/exasol/coding-agent-flow/test/acceptance/validation-entry-point"
)

// [at -> scn~target-project-finder_discovers-target-project~1]
func TestTargetProjectFinder_discoversTargetProject(t *testing.T) {
	validationentrypoint.Find(t, validationentrypoint.Configurations("."), "nested/directory",
		validationentrypoint.ExpectTargetProject("."))
}

// [at -> scn~target-project-finder_nearest-target-project~1]
func TestTargetProjectFinder_nearestTargetProject(t *testing.T) {
	validationentrypoint.Find(t, validationentrypoint.Configurations(".", "project"), "project/nested",
		validationentrypoint.ExpectTargetProject("project"))
}

// [at -> scn~target-project-finder_no-target-project~1]
func TestTargetProjectFinder_noTargetProject(t *testing.T) {
	validationentrypoint.Find(t, validationentrypoint.Configurations(), "nested",
		validationentrypoint.ExpectNoTargetProject)
}

// [at -> scn~target-project-finder_missing-start-directory~1]
func TestTargetProjectFinder_missingStartDirectory(t *testing.T) {
	validationentrypoint.FindFromMissingDirectory(t, validationentrypoint.ExpectStartDirectoryError("is missing"))
}

// [at -> scn~target-project-finder_unreadable-start-directory~1]
func TestTargetProjectFinder_unreadableStartDirectory(t *testing.T) {
	validationentrypoint.FindFromUnreadableDirectory(t, validationentrypoint.ExpectStartDirectoryError("is unreadable"))
}

// [at -> scn~target-project-finder_empty-start-directory~1]
func TestTargetProjectFinder_emptyStartDirectory(t *testing.T) {
	validationentrypoint.FindFromStartDirectory(t, func(*testing.T) string { return "" },
		validationentrypoint.ExpectStartDirectoryError("is empty"))
}

// [at -> scn~target-project-finder_start-directory-no-directory~1]
func TestTargetProjectFinder_startDirectoryNoDirectory(t *testing.T) {
	regularFile := func(t *testing.T) string {
		path := filepath.Join(t.TempDir(), "file.txt")
		if err := os.WriteFile(path, []byte("text\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		return path
	}
	validationentrypoint.FindFromStartDirectory(t, regularFile, validationentrypoint.ExpectStartDirectoryError("is no directory"))
}
