package targetprojectfinder

import (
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
