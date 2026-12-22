// Package service holds one application service per use case.
package service

import (
	"context"

	"github.com/exasol/coding-agent-flow/internal/global"
	"github.com/exasol/coding-agent-flow/internal/oftvalidation/application/port"
	"github.com/exasol/coding-agent-flow/internal/oftvalidation/domain"
)

type OFTTracingValidator struct {
	tracer port.OFTTracer
}

func NewOFTTracingValidator(tracer port.OFTTracer) OFTTracingValidator {
	return OFTTracingValidator{tracer: tracer}
}

// Validate traces the Target Project with OFT and translates the verdict of OFT into the OFT Validation.
func (validator OFTTracingValidator) Validate(ctx context.Context, targetProject global.TargetProject) (domain.OFTValidation, error) {
	// [impl -> req~oft-tracing-validation~2]
	// [impl -> dsn~oft-tracing-validator~1]
	trace, err := validator.tracer.Trace(ctx, targetProject)
	if err != nil {
		return domain.OFTValidation{}, err
	}
	return trace.Validation(), nil
}
