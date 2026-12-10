package diagnosticswriter

import (
	"bytes"
	"testing"
)

func TestSinkWritesOneLinePerRecording(t *testing.T) {
	var output bytes.Buffer
	sink := NewSink(&output)

	sink.Record("oft-tracing-validator", "tool output")
	sink.Record("", "broken configuration")

	if want := "oft-tracing-validator: tool output\nbroken configuration\n"; output.String() != want {
		t.Fatalf("got %q, want %q", output.String(), want)
	}
}
