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
		Type  domain.OFTArtifactType `xml:"doctype,attr"`
		Items []struct {
			ID       string `xml:"id"`
			Revision int    `xml:"version"`
		} `xml:"specobject"`
	} `xml:"specobjects"`
}

// readASpecReport reads the specification item IDs from an aspec report. The report quotes Target Project content, so
// its errors name only the kind of problem and the line.
func readASpecReport(output []byte, valid bool) (domain.OFTValidation, error) {
	// [impl -> req~target-project-error-messages~1]
	// [impl -> dsn~openfasttrace-aspec-report~1]
	var report aspecReport
	if err := xml.Unmarshal(output, &report); err != nil {
		return domain.OFTValidation{}, reportError(err)
	}
	var ids []domain.OFTSpecificationItemID
	for _, collection := range report.Collections {
		for _, item := range collection.Items {
			id, err := domain.NewOFTSpecificationItemID(collection.Type, item.ID, item.Revision)
			if err != nil {
				return domain.OFTValidation{}, errors.New("read OFT trace: the report holds an invalid OFT Specification Item ID")
			}
			ids = append(ids, id)
		}
	}
	return domain.NewOFTValidation(valid, ids), nil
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
