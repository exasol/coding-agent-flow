package codingagentflow

import (
	"github.com/exasol/coding-agent-flow/internal/validationentrypoint/adapter/yamlconfig"
	"github.com/exasol/coding-agent-flow/internal/validationentrypoint/application/service"
	"github.com/exasol/coding-agent-flow/internal/validationentrypoint/domain"
)

// StartDirectory is the directory where the CAF Caller starts CAF.
type StartDirectory = domain.StartDirectory

// Creates a StartDirectory for the path of the directory where the CAF Caller starts CAF.
func NewStartDirectory(path string) StartDirectory {
	return domain.NewStartDirectory(path)
}

// TargetProjectFinder finds the Target Project from the directory where the CAF Caller starts CAF.
type TargetProjectFinder = service.TargetProjectFinder

// NewTargetProjectFinder creates a TargetProjectFinder that finds the nearest .caf.yaml from a directory up to the
// filesystem root.
func NewTargetProjectFinder() TargetProjectFinder {
	return service.NewTargetProjectFinder(yamlconfig.Locator{})
}
