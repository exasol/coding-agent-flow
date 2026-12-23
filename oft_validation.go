package codingagentflow

import (
	"github.com/exasol/coding-agent-flow/internal/oftvalidation/adapter/openfasttrace"
	"github.com/exasol/coding-agent-flow/internal/oftvalidation/application/service"
	"github.com/exasol/coding-agent-flow/internal/oftvalidation/domain"
)

type OFTValidation = domain.OFTValidation

type OFTSpecificationItem = domain.OFTSpecificationItem

type OFTSourceLocation = domain.OFTSourceLocation

type OFTCoverage = domain.OFTCoverage

type OFTTracingDefect = domain.OFTTracingDefect

type OFTTracingDefectKind = domain.OFTTracingDefectKind

type OFTTracingValidator = service.OFTTracingValidator

// NewOFTTracingValidator creates an OFTTracingValidator that uses OpenFastTrace.
func NewOFTTracingValidator() OFTTracingValidator {
	return service.NewOFTTracingValidator(openfasttrace.NewAdapter())
}
