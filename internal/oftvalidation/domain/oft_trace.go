package domain

// OFTResult is the verdict that OFT reports for a trace.
type OFTResult string

const (
	// OFTSuccess reports that OFT finds no tracing defect.
	OFTSuccess OFTResult = "success"
	// OFTFailure reports that OFT finds at least one tracing defect.
	OFTFailure OFTResult = "failure"
)

// OFTTrace is what OFT reports for a Target Project: its verdict.
type OFTTrace struct {
	result OFTResult
}

func NewOFTTrace(result OFTResult) OFTTrace {
	return OFTTrace{result: result}
}

func (trace OFTTrace) Result() OFTResult {
	return trace.result
}

// Validation translates the verdict of OFT into the OFT Validation: tracing is valid when OFT finds no tracing defect.
func (trace OFTTrace) Validation() OFTValidation {
	// [impl -> req~oft-tracing-validation~2]
	// [impl -> dsn~oft-tracing-validator~1]
	return NewOFTValidation(trace.result == OFTSuccess)
}
