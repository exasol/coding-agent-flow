// Package domain proves the Gherkin scenarios of each domain class, such as oft_trace.feature, without the services.
package domain

import (
	"testing"

	"github.com/exasol/coding-agent-flow/internal/oftvalidation/domain"
)

// Each row checks one example of a scenario.
var oftTraceCases = []struct {
	result domain.OFTResult
	valid  bool
}{
	// [at -> scn~domain-oft-trace_validation-from-oft-result~1]
	{result: domain.OFTSuccess, valid: true},
	// [at -> scn~domain-oft-trace_validation-from-oft-result~1]
	{result: domain.OFTFailure, valid: false},
}

func TestOFTTrace(t *testing.T) {
	for _, test := range oftTraceCases {
		t.Run(string(test.result), func(t *testing.T) {
			validation := domain.NewOFTTrace(test.result).Validation()

			if validation.Valid() != test.valid {
				t.Errorf("valid: got %t, want %t", validation.Valid(), test.valid)
			}
		})
	}
}
