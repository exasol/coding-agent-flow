package service

import (
	exaerror "github.com/exasol/error-reporting-go"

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
// none. A failed search returns the TargetProjectError of its cause.
func (finder TargetProjectFinder) Find(start domain.StartDirectory) (global.TargetProject, bool, error) {
	// [impl -> req~target-project-discovery~2]
	targetProject, found, err := finder.locator.Locate(start)
	if err != nil {
		return global.TargetProject{}, false, finder.TargetProjectError(err)
	}
	return targetProject, found, nil
}

// TargetProjectError returns the error with the code E-CAF-14 that names the cause of a failed Target Project search.
func (TargetProjectFinder) TargetProjectError(cause error) error {
	return exaerror.New(domain.TargetProjectErrorCode).
		Message("CAF could not find the Target Project: {{cause|uq}}.").
		Parameter("cause", cause).
		Mitigation("Run CAF inside a Target Project that contains .caf.yaml.")
}
