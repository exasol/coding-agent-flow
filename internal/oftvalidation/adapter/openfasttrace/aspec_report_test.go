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

// [utest -> dsn~oft-tracing-validator~1]
func TestReadASpecReportAcceptsAReportWithoutItemsForSuccess(t *testing.T) {
	trace, err := readASpecReport([]byte(`<specdocument></specdocument>`), domain.OFTSuccess)

	if err != nil || trace.Result() != domain.OFTSuccess {
		t.Errorf("got %s, %v", trace.Result(), err)
	}
}

// [utest -> dsn~oft-tracing-validator~1]
func TestReadASpecReportRefusesAFailureReportWithoutItems(t *testing.T) {
	for _, output := range []string{
		`<specdocument></specdocument>`,
		`<specdocument><specobjects doctype="feat"></specobjects></specdocument>`,
		`<specdocument><specobjects doctype="feat"><specobject><version>1</version></specobject></specobjects></specdocument>`,
	} {
		if _, err := readASpecReport([]byte(output), domain.OFTFailure); err == nil || !strings.Contains(err.Error(), "no specification item") {
			t.Errorf("expected an error naming the missing specification item for %q, got %v", output, err)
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
func TestReadASpecReportReportsAnUnreadableReport(t *testing.T) {
	if _, err := readASpecReport([]byte("Exception in thread main"), domain.OFTFailure); err == nil {
		t.Fatal("expected an error for output that is no ASpec report")
	}
}

// [utest -> req~target-project-content-privacy~1]
func TestReadASpecReportKeepsTheReportOutOfTheError(t *testing.T) {
	for name, output := range map[string]string{
		"invalid XML":  "<specdocument>\n<ghp_FakeSecret></other></specdocument>",
		"another root": `<ghp_FakeSecret></ghp_FakeSecret>`,
	} {
		_, err := readASpecReport([]byte(output), domain.OFTFailure)

		if err == nil || !strings.HasPrefix(err.Error(), "read OFT trace: ") || strings.Contains(err.Error(), "ghp_") {
			t.Errorf("%s: expected an error without report content, got %v", name, err)
		}
	}
}
