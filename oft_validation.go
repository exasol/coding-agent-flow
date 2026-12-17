package codingagentflow

import (
	"github.com/exasol/coding-agent-flow/internal/oftvalidation/adapter/openfasttrace"
	"github.com/exasol/coding-agent-flow/internal/oftvalidation/application/service"
	"github.com/exasol/coding-agent-flow/internal/oftvalidation/domain"
)

type OFTValidation = domain.OFTValidation

type OFTTracingValidator = service.OFTTracingValidator

// NewOFTTracingValidator creates an OFTTracingValidator that uses OpenFastTrace.
func NewOFTTracingValidator() OFTTracingValidator {
	return service.NewOFTTracingValidator(openfasttrace.NewAdapter())
}
