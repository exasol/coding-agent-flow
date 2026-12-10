// Package diagnosticswriter writes the raw cause of a tool failure to a writer, such as standard error.
package diagnosticswriter

import (
	"fmt"
	"io"
)

// A DiagnosticsSink that writes one line per recording.
type Sink struct {
	output io.Writer
}

// Creates a Sink that writes to output.
func NewSink(output io.Writer) Sink {
	return Sink{output: output}
}

// Writes the diagnostics, after the validation name when there is one.
func (sink Sink) Record(validation, diagnostics string) {
	if validation == "" {
		fmt.Fprintln(sink.output, diagnostics)
		return
	}
	fmt.Fprintf(sink.output, "%s: %s\n", validation, diagnostics)
}
