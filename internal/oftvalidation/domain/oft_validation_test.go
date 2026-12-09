package domain

import (
	"encoding/json"
	"testing"
)

func TestOFTValidationReadsTheResponseItWrites(t *testing.T) {
	for _, valid := range []bool{true, false} {
		response, err := json.Marshal(NewOFTValidation(valid))
		if err != nil {
			t.Fatal(err)
		}
		var read OFTValidation
		if err := json.Unmarshal(response, &read); err != nil || read.Valid() != valid {
			t.Errorf("%s: got valid %t, %v, want %t", response, read.Valid(), err, valid)
		}
	}
}
