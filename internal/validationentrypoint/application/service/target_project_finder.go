package service

import (
	"github.com/exasol/coding-agent-flow/internal/global"
	"github.com/exasol/coding-agent-flow/internal/validationentrypoint/application/port"
	"github.com/exasol/coding-agent-flow/internal/validationentrypoint/domain"
)

// TargetProjectFinder finds the Target Project from the directory where the CAF Caller starts CAF.
type TargetProjectFinder struct {
	locator port.TargetProjectLocator
}

// NewTargetProjectFinder creates a TargetProjectFinder that searches with the locator.
func NewTargetProjectFinder(locator port.TargetProjectLocator) TargetProjectFinder {
	return TargetProjectFinder{locator: locator}
}

// Find returns the nearest directory from start up to the filesystem root that holds .caf.yaml, and false when there is
// none.
func (finder TargetProjectFinder) Find(start domain.StartDirectory) (global.TargetProject, bool, error) {
	// [impl -> req~target-project-discovery~1]
	return finder.locator.Locate(start)
}
