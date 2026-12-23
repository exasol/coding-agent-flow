package openfasttrace

import (
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"path/filepath"
	"strings"

	"github.com/exasol/coding-agent-flow/internal/oftvalidation/domain"
)

// aspecReport is the XML report of the OpenFastTrace output format aspec. The XMLName field requires the root element
// specdocument, so other XML fails to read.
type aspecReport struct {
	XMLName     xml.Name `xml:"specdocument"`
	Collections []struct {
		DocType string      `xml:"doctype,attr"`
		Items   []aspecItem `xml:"specobject"`
	} `xml:"specobjects"`
}

// aspecItem is an OFT Specification Item of the report with its source location, coverage, and coverage links.
type aspecItem struct {
	ID         string `xml:"id"`
	Version    string `xml:"version"`
	SourceFile string `xml:"sourcefile"`
	SourceLine int    `xml:"sourceline"`
	Coverage   struct {
		Needed    []string `xml:"needscoverage>needsobj"`
		Covered   []string `xml:"coveredTypes>coveredType"`
		Uncovered []string `xml:"uncoveredTypes>uncoveredType"`
		CoveredBy []struct {
			aspecLink
			Status string `xml:"coveringStatus"`
		} `xml:"coveringSpecObjects>coveringSpecObject"`
	} `xml:"coverage"`
	Covers []aspecLink `xml:"covering>coveredType"`
}

// aspecLink names an OFT Specification Item by its ID, version, and document type.
type aspecLink struct {
	ID      string `xml:"id"`
	Version string `xml:"version"`
	DocType string `xml:"doctype"`
}

// itemID joins the document type, ID, and version to an OFT Specification Item ID such as feat~name~1.
func itemID(docType, id, version string) string {
	return docType + "~" + id + "~" + version
}

// items converts the items of the report. Each source file becomes slash-separated and relative to the Target Project
// root.
func (report aspecReport) items(root string) []domain.OFTSpecificationItem {
	// [impl -> req~oft-tracing-defect-reporting~1]
	// [impl -> dsn~oft-tracing-defect-reporter~1]
	var items []domain.OFTSpecificationItem
	for _, collection := range report.Collections {
		for _, item := range collection.Items {
			if item.ID == "" {
				continue
			}
			var covers []string
			for _, link := range item.Covers {
				covers = append(covers, itemID(link.DocType, link.ID, link.Version))
			}
			var coveredBy []domain.OFTCoveringItem
			for _, covering := range item.Coverage.CoveredBy {
				coveredBy = append(coveredBy, domain.NewOFTCoveringItem(itemID(covering.DocType, covering.ID, covering.Version), domain.OFTCoveringStatus(covering.Status)))
			}
			items = append(items, domain.NewOFTSpecificationItem(
				itemID(collection.DocType, item.ID, item.Version),
				domain.NewOFTSourceLocation(projectRelative(root, item.SourceFile), item.SourceLine),
				domain.NewOFTCoverage(item.Coverage.Needed, item.Coverage.Covered, item.Coverage.Uncovered),
				covers,
				coveredBy,
			))
		}
	}
	return items
}

// projectRelative returns the slash-separated path of file relative to root, or file itself when it lies outside root.
func projectRelative(root, file string) string {
	relative, err := filepath.Rel(root, file)
	if err != nil || relative == ".." || strings.HasPrefix(relative, ".."+string(filepath.Separator)) {
		return filepath.ToSlash(file)
	}
	return filepath.ToSlash(relative)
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

// readASpecReport checks that the output is a complete aspec report and returns the OFT Trace with the verdict of OFT
// and the OFT Specification Items, whose source files are relative to root.
// Each tracing defect belongs to an OFT Specification Item, so a complete report of the OFT Result failure lists at
// least one. The report can quote Target Project content, so errors name only the kind of problem and the line.
func readASpecReport(output []byte, result domain.OFTResult, root string) (domain.OFTTrace, error) {
	// [impl -> dsn~oft-tracing-validator~1]
	// [impl -> req~target-project-content-privacy~1]
	var report aspecReport
	if err := xml.Unmarshal(output, &report); err != nil {
		return domain.OFTTrace{}, reportError(err)
	}
	if result == domain.OFTFailure && !report.hasItem() {
		return domain.OFTTrace{}, errors.New("read OFT trace: the report of the tracing defects lists no specification item")
	}
	return domain.NewOFTTrace(result, report.items(root)...), nil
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
