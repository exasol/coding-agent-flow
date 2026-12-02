package openfasttrace

import (
	"encoding/xml"
	"errors"
	"fmt"
	"io"

	"github.com/exasol/coding-agent-flow/internal/oftvalidation/domain"
)

// aspecReport is the XML report of the OpenFastTrace output format aspec. The XMLName field requires the root element
// specdocument, so other XML fails to read.
type aspecReport struct {
	XMLName xml.Name `xml:"specdocument"`
}

// readASpecReport checks that the output is an aspec report and returns the OFT Trace with the verdict of OFT. The
// report quotes Target Project content, so its errors name only the kind of problem and the line.
func readASpecReport(output []byte, result domain.OFTResult) (domain.OFTTrace, error) {
	// [impl -> dsn~oft-tracing-validator~1]
	// [impl -> req~target-project-content-privacy~1]
	var report aspecReport
	if err := xml.Unmarshal(output, &report); err != nil {
		return domain.OFTTrace{}, reportError(err)
	}
	return domain.NewOFTTrace(result), nil
}

// reportError describes an XML error of the report without the XML parser message, which quotes the report.
func reportError(err error) error {
	var syntaxError *xml.SyntaxError
	switch {
	case errors.Is(err, io.EOF):
		return errors.New("read OFT trace: the report is empty")
	case errors.As(err, &syntaxError):
		return fmt.Errorf("read OFT trace: the report has invalid XML in line %d", syntaxError.Line)
	default:
		return errors.New("read OFT trace: the report is no ASpec report with the root element specdocument")
	}
}
