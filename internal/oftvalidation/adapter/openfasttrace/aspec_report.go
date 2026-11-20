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
			ID       string                   `xml:"id"`
			Revision int                      `xml:"version"`
			Needs    []domain.OFTArtifactType `xml:"coverage>needscoverage>needsobj"`
			// For a link to another revision, OFT lists the declared target and the existing revision.
			Covers []aspecLink `xml:"covering>coveredType"`
		} `xml:"specobject"`
	} `xml:"specobjects"`
}

// aspecLink is a coverage link to an OFT Specification Item.
type aspecLink struct {
	ID       string                 `xml:"id"`
	Revision int                    `xml:"version"`
	Type     domain.OFTArtifactType `xml:"doctype"`
}

// readASpecReport reads the OFT Specification Items with their OFT Coverage from an aspec report. The report quotes Target Project content, so
// its errors name only the kind of problem and the line.
func readASpecReport(output []byte, result domain.OFTResult) (domain.OFTTrace, error) {
	// [impl -> req~target-project-content-privacy~1]
	var report aspecReport
	if err := xml.Unmarshal(output, &report); err != nil {
		return domain.OFTTrace{}, reportError(err)
	}
	var items []domain.OFTSpecificationItem
	for _, collection := range report.Collections {
		for _, item := range collection.Items {
			id, err := domain.NewOFTSpecificationItemID(collection.Type, item.ID, item.Revision)
			if err != nil {
				return domain.OFTTrace{}, errors.New("read OFT trace: the report holds an invalid OFT Specification Item ID")
			}
			covers := make([]domain.OFTSpecificationItemID, 0, len(item.Covers))
			for _, link := range item.Covers {
				covered, err := domain.NewOFTSpecificationItemID(link.Type, link.ID, link.Revision)
				if err != nil {
					return domain.OFTTrace{}, fmt.Errorf("read OFT trace: coverage link of %s: %w", id, err)
				}
				covers = append(covers, covered)
			}
			items = append(items, domain.NewOFTSpecificationItem(id, domain.NewOFTCoverage(item.Needs, covers)))
		}
	}
	return domain.NewOFTTrace(items, result), nil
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
