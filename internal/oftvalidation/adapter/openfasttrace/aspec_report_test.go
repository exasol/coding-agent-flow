package openfasttrace

import (
	"slices"
	"strings"
	"testing"

	"github.com/exasol/coding-agent-flow/internal/oftvalidation/domain"
)

// root is the Target Project root of the reports in these tests.
const root = "/project"

// [utest -> dsn~oft-tracing-validator~1]
func TestReadASpecReportReturnsTheVerdictOfOFT(t *testing.T) {
	for _, result := range []domain.OFTResult{domain.OFTSuccess, domain.OFTFailure} {
		trace, err := readASpecReport([]byte(validReport), result, root)

		if err != nil || trace.Result() != result {
			t.Errorf("%s: got %s, %v", result, trace.Result(), err)
		}
	}
}

// [utest -> dsn~oft-tracing-validator~1]
func TestReadASpecReportAcceptsAReportWithoutItemsForSuccess(t *testing.T) {
	trace, err := readASpecReport([]byte(`<specdocument></specdocument>`), domain.OFTSuccess, root)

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
		if _, err := readASpecReport([]byte(output), domain.OFTFailure, root); err == nil || !strings.Contains(err.Error(), "no specification item") {
			t.Errorf("expected an error naming the missing specification item for %q, got %v", output, err)
		}
	}
}

func TestReadASpecReportRefusesAnotherRootElement(t *testing.T) {
	for _, output := range []string{
		`<html><body>OpenFastTrace</body></html>`,
		`<specobjects doctype="feat"><specobject><id>f</id><version>1</version></specobject></specobjects>`,
	} {
		if _, err := readASpecReport([]byte(output), domain.OFTSuccess, root); err == nil || !strings.Contains(err.Error(), "specdocument") {
			t.Errorf("expected an error naming specdocument for %q, got %v", output, err)
		}
	}
}
func TestReadASpecReportReportsAnUnreadableReport(t *testing.T) {
	if _, err := readASpecReport([]byte("Exception in thread main"), domain.OFTFailure, root); err == nil {
		t.Fatal("expected an error for output that is no ASpec report")
	}
}

// [utest -> req~target-project-content-privacy~1]
func TestReadASpecReportKeepsTheReportOutOfTheError(t *testing.T) {
	for name, output := range map[string]string{
		"invalid XML":  "<specdocument>\n<ghp_FakeSecret></other></specdocument>",
		"another root": `<ghp_FakeSecret></ghp_FakeSecret>`,
	} {
		_, err := readASpecReport([]byte(output), domain.OFTFailure, root)

		if err == nil || !strings.HasPrefix(err.Error(), "read OFT trace: ") || strings.Contains(err.Error(), "ghp_") {
			t.Errorf("%s: expected an error without report content, got %v", name, err)
		}
	}
}

const locatedReport = `<specdocument>
  <specobjects doctype="req">
    <specobject>
      <id>located-requirement</id>
      <version>1</version>
      <sourcefile>/project/doc/requirements.md</sourcefile>
      <sourceline>4</sourceline>
      <covering>
        <coveredType><id>located-feature</id><version>1</version><doctype>feat</doctype></coveredType>
      </covering>
    </specobject>
  </specobjects>
  <specobjects doctype="feat">
    <specobject>
      <id>located-feature</id>
      <version>1</version>
      <sourcefile>/project/features.md</sourcefile>
      <sourceline>7</sourceline>
      <coverage>
        <needscoverage><needsobj>req</needsobj><needsobj>dsn</needsobj></needscoverage>
        <coveringSpecObjects>
          <coveringSpecObject>
            <id>located-requirement</id><version>1</version><doctype>req</doctype><coveringStatus>UNEXPECTED</coveringStatus>
          </coveringSpecObject>
        </coveringSpecObjects>
        <coveredTypes><coveredType>req</coveredType></coveredTypes>
        <uncoveredTypes><uncoveredType>dsn</uncoveredType></uncoveredTypes>
      </coverage>
    </specobject>
  </specobjects>
</specdocument>`

// [utest -> req~oft-tracing-defect-reporting~1]
// [utest -> dsn~oft-tracing-defect-reporter~1]
func TestReadASpecReportReadsTheSourceLocationAndCoverage(t *testing.T) {
	trace, err := readASpecReport([]byte(locatedReport), domain.OFTFailure, root)
	if err != nil {
		t.Fatal(err)
	}

	items := trace.Items()
	if len(items) != 2 {
		t.Fatalf("got %d items, want 2", len(items))
	}
	requirement, feature := items[0], items[1]
	if requirement.ID() != "req~located-requirement~1" || requirement.Location() != domain.NewOFTSourceLocation("doc/requirements.md", 4) {
		t.Errorf("requirement: got %s in %v", requirement.ID(), requirement.Location())
	}
	coverage := feature.Coverage()
	if feature.ID() != "feat~located-feature~1" || feature.Location() != domain.NewOFTSourceLocation("features.md", 7) ||
		!slices.Equal(coverage.Needed(), []string{"req", "dsn"}) || !slices.Equal(coverage.Covered(), []string{"req"}) || !slices.Equal(coverage.Uncovered(), []string{"dsn"}) {
		t.Errorf("feature: got %s in %v with %v", feature.ID(), feature.Location(), coverage)
	}
}

// [utest -> req~oft-tracing-defect-reporting~1]
func TestReadASpecReportReadsTheCoverageLinks(t *testing.T) {
	trace, err := readASpecReport([]byte(locatedReport), domain.OFTFailure, root)
	if err != nil {
		t.Fatal(err)
	}

	var kinds []domain.OFTTracingDefectKind
	for _, defect := range trace.Validation().TracingDefects() {
		kinds = append(kinds, defect.Kind())
	}
	if want := []domain.OFTTracingDefectKind{domain.OFTUnwanted, domain.OFTUncovered}; !slices.Equal(kinds, want) {
		t.Errorf("got %v, want %v", kinds, want)
	}
}

func TestProjectRelativeKeepsAFileOutsideTheRoot(t *testing.T) {
	for file, want := range map[string]string{
		"/project/a/b.md": "a/b.md",
		"/other/b.md":     "/other/b.md",
		"/project-b/c.md": "/project-b/c.md",
	} {
		if got := projectRelative(root, file); got != want {
			t.Errorf("%s: got %s, want %s", file, got, want)
		}
	}
}
