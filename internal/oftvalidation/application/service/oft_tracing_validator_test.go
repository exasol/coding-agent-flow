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
func TestOFTTracingValidatorTakesTheVerdictOfOFT(t *testing.T) {
	for result, valid := range map[domain.OFTResult]bool{domain.OFTSuccess: true, domain.OFTFailure: false} {
		validation, err := NewOFTTracingValidator(&oftTracerStub{trace: domain.NewOFTTrace(result)}).Validate(context.Background(), global.NewTargetProject("target-project"))

		if err != nil || validation.Valid() != valid {
			t.Errorf("%s: got valid %t, %v, want valid %t", result, validation.Valid(), err, valid)
		}
	}
}

func TestOFTTracingValidatorReturnsTheTracerError(t *testing.T) {
	cause := errors.New("OFT failed")

	_, err := NewOFTTracingValidator(&oftTracerStub{err: cause}).Validate(context.Background(), global.NewTargetProject("target-project"))

	if !errors.Is(err, cause) {
		t.Fatalf("expected %v, got %v", cause, err)
	}
}
