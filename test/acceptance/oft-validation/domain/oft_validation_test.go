package domain

import (
	"encoding/json"
	"testing"

	"github.com/exasol/coding-agent-flow/internal/oftvalidation/domain"
)

// Each row checks one example of a scenario.
var oftValidationCases = []struct {
	valid    bool
	response string
}{
	// [at -> scn~domain-oft-validation_response~1]
	{valid: true, response: `{"valid":true}`},
	// [at -> scn~domain-oft-validation_response~1]
	{valid: false, response: `{"valid":false}`},
}

func TestOFTValidation(t *testing.T) {
	for _, test := range oftValidationCases {
		t.Run(test.response, func(t *testing.T) {
			response, err := json.Marshal(domain.NewOFTValidation(test.valid))

			if err != nil || string(response) != test.response {
				t.Errorf("response: got %s, %v, want %s", response, err, test.response)
			}
		})
	}
}
