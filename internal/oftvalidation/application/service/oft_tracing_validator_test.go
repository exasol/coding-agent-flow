package service

import (
	"context"
	"errors"
	"testing"

	"github.com/exasol/coding-agent-flow/internal/global"
	"github.com/exasol/coding-agent-flow/internal/oftvalidation/domain"
)

type oftTracerStub struct {
	trace domain.OFTTrace
	err   error
}

func (stub *oftTracerStub) Trace(context.Context, global.TargetProject) (domain.OFTTrace, error) {
	return stub.trace, stub.err
}

// [utest -> req~oft-tracing-validation~2]
// [utest -> dsn~oft-tracing-validator~1]
func TestOFTTracingValidatorReturnsTheOFTValidationOfTheTrace(t *testing.T) {
	validation, err := NewOFTTracingValidator(&oftTracerStub{trace: domain.NewOFTTrace(domain.OFTSuccess)}).Validate(context.Background(), global.NewTargetProject("target-project"))

	if err != nil || !validation.Valid() {
		t.Fatalf("got valid %t, %v, want valid true", validation.Valid(), err)
	}
}

func TestOFTTracingValidatorReturnsTheTracerError(t *testing.T) {
	cause := errors.New("OFT failed")

	_, err := NewOFTTracingValidator(&oftTracerStub{err: cause}).Validate(context.Background(), global.NewTargetProject("target-project"))

	if !errors.Is(err, cause) {
		t.Fatalf("expected %v, got %v", cause, err)
	}
}
