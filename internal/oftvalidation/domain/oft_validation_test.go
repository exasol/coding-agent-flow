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

func TestOFTValidationReadsTheItemsAndDefectsItWrites(t *testing.T) {
	trace := NewOFTTrace(OFTFailure, uncoveredItem("feat~a~1", "req"))
	response, err := json.Marshal(trace.Validation())
	if err != nil {
		t.Fatal(err)
	}
	var read OFTValidation
	if err := json.Unmarshal(response, &read); err != nil {
		t.Fatal(err)
	}
	if written, err := json.Marshal(read); err != nil || string(written) != string(response) {
		t.Errorf("got %s, %v, want %s", written, err, response)
	}
}

func TestOFTValidationWritesTheItemsAndDefects(t *testing.T) {
	response, err := json.Marshal(NewOFTTrace(OFTFailure, uncoveredItem("feat~a~1", "req")).Validation())

	want := `{"valid":false,` +
		`"oftSpecificationItems":[{"id":"feat~a~1","sourceFile":"features.md","sourceLine":4,"coverage":{"needed":["req"],"covered":[],"uncovered":["req"]}}],` +
		`"oftTracingDefects":[{"kind":"uncovered","oftSpecificationItem":"feat~a~1","sourceFile":"features.md","sourceLine":4,"uncoveredArtifactTypes":["req"]}]}`
	if err != nil || string(response) != want {
		t.Errorf("got %s, %v, want %s", response, err, want)
	}
}
