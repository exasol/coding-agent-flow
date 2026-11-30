package openfasttrace

import (
	"encoding/xml"
	"fmt"

	"github.com/exasol/coding-agent-flow/internal/oftvalidation/domain"
)

// aspecReport is the XML report of the OpenFastTrace output format aspec. The XMLName field requires the root element
// specdocument, so other XML fails to read.
type aspecReport struct {
	XMLName xml.Name `xml:"specdocument"`
}

// readASpecReport checks that the output is an aspec report and returns the OFT Trace with the verdict of OFT.
func readASpecReport(output []byte, result domain.OFTResult) (domain.OFTTrace, error) {
	var report aspecReport
	if err := xml.Unmarshal(output, &report); err != nil {
		return domain.OFTTrace{}, fmt.Errorf("read OFT trace: %w", err)
	}
	return domain.NewOFTTrace(result), nil
}
