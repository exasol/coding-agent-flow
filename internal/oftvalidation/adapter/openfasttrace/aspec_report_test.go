package openfasttrace

import (
	"strings"
	"testing"

	"github.com/exasol/coding-agent-flow/internal/oftvalidation/domain"
)

// [utest -> dsn~oft-tracing-validator~1]
func TestReadASpecReportReturnsTheVerdictOfOFT(t *testing.T) {
	for _, result := range []domain.OFTResult{domain.OFTSuccess, domain.OFTFailure} {
		trace, err := readASpecReport([]byte(validReport), result)

		if err != nil || trace.Result() != result {
			t.Errorf("%s: got %s, %v", result, trace.Result(), err)
		}
	}
}

func TestReadASpecReportRefusesAnotherRootElement(t *testing.T) {
	for _, output := range []string{
		`<html><body>OpenFastTrace</body></html>`,
		`<specobjects doctype="feat"><specobject><id>f</id><version>1</version></specobject></specobjects>`,
	} {
		if _, err := readASpecReport([]byte(output), domain.OFTSuccess); err == nil || !strings.Contains(err.Error(), "specdocument") {
			t.Errorf("expected an error naming specdocument for %q, got %v", output, err)
		}
	}
}
