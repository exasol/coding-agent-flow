package diagnosticswriter

import (
	"bytes"
	"testing"
)

func TestSinkPrefixesDiagnosticWithValidatorName(t *testing.T) {
	var output bytes.Buffer
	sink := NewSink(&output)

	sink.Record("oft-tracing-validator", "tool output")

	if want := "oft-tracing-validator: tool output\n"; output.String() != want {
		t.Fatalf("got %q, want %q", output.String(), want)
	}
}

func TestSinkWritesDiagnosticWithoutPrefixWhenValidatorNameIsEmpty(t *testing.T) {
	var output bytes.Buffer
	sink := NewSink(&output)

	sink.Record("", "broken configuration")

	if want := "broken configuration\n"; output.String() != want {
		t.Fatalf("got %q, want %q", output.String(), want)
	}
}
