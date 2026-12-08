package codingagentflow

import (
	"github.com/exasol/coding-agent-flow/internal/validationentrypoint/adapter/yamlconfig"
	"github.com/exasol/coding-agent-flow/internal/validationentrypoint/application/service"
)

// TargetProjectFinder finds the Target Project from the directory where the CAF Caller starts CAF.
type TargetProjectFinder = service.TargetProjectFinder

// NewTargetProjectFinder creates a TargetProjectFinder that finds the nearest .caf.yaml from a directory up to the
// filesystem root.
func NewTargetProjectFinder() TargetProjectFinder {
	return service.NewTargetProjectFinder(yamlconfig.Locator{})
}
