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
	XMLName     xml.Name `xml:"specdocument"`
	Collections []struct {
		Items []struct {
			ID string `xml:"id"`
		} `xml:"specobject"`
	} `xml:"specobjects"`
}

// hasItem reports whether the report lists an OFT Specification Item with an ID.
func (report aspecReport) hasItem() bool {
	for _, collection := range report.Collections {
		for _, item := range collection.Items {
			if item.ID != "" {
				return true
			}
		}
	}
	return false
}

// readASpecReport checks that the output is a complete aspec report and returns the OFT Trace with the verdict of OFT.
// Each tracing defect belongs to an OFT Specification Item, so a complete report of the OFT Result failure lists at
// least one. The report can quote Target Project content, so errors name only the kind of problem and the line.
func readASpecReport(output []byte, result domain.OFTResult) (domain.OFTTrace, error) {
	// [impl -> dsn~oft-tracing-validator~1]
	// [impl -> req~target-project-content-privacy~1]
	var report aspecReport
	if err := xml.Unmarshal(output, &report); err != nil {
		return domain.OFTTrace{}, reportError(err)
	}
	if result == domain.OFTFailure && !report.hasItem() {
		return domain.OFTTrace{}, errors.New("read OFT trace: the report of the tracing defects lists no specification item")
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
