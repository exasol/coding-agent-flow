package ofttracingdefectreporter

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	codingagentflow "github.com/exasol/coding-agent-flow"
	"github.com/exasol/coding-agent-flow/test/acceptance"
	oftvalidation "github.com/exasol/coding-agent-flow/test/acceptance/oft-validation"
)

const featureTemplate = `
# OFT Feature Document

%s

Needs: req
`

const requirementTemplate = `
# OFT Requirement Document

%s

Covers:

- %s
`

const implementationTemplate = "// [impl->%s]\n"

func featureFile(featureID string) acceptance.File {
	return oftvalidation.File("features.md", featureTemplate, featureID)
}

func requirementFile(requirementID, featureID string) acceptance.File {
	return oftvalidation.File("requirements.md", requirementTemplate, requirementID, featureID)
}

// expectItem checks that the response reports the OFT Specification Item at its source location and, when covered is
// not nil, with these covered OFT Artifact Types.
func expectItem(id, file string, line int, covered []string) func(codingagentflow.OFTValidation) error {
	return func(response codingagentflow.OFTValidation) error {
		for _, item := range response.SpecificationItems() {
			if item.ID() != id {
				continue
			}
			if item.Location().File() != file || item.Location().Line() != line {
				return fmt.Errorf("%s: got %s line %d, want %s line %d", id, item.Location().File(), item.Location().Line(), file, line)
			}
			if covered != nil && !slices.Equal(item.Coverage().Covered(), covered) {
				return fmt.Errorf("%s: got covered %v, want %v", id, item.Coverage().Covered(), covered)
			}
			return nil
		}
		return fmt.Errorf("%s: missing in %v", id, response.SpecificationItems())
	}
}

// expectDefect checks that the response has valid false and reports the OFT Tracing Defect of the kind at the source
// location, with the target or the uncovered OFT Artifact Types. The ID of the item starts with item, because OFT gives
// a coverage tag a generated ID.
func expectDefect(kind, item, file string, line int, target string, uncovered []string) func(codingagentflow.OFTValidation) error {
	return func(response codingagentflow.OFTValidation) error {
		if err := acceptance.Expect("valid", false, response.Valid()); err != nil {
			return err
		}
		for _, defect := range response.TracingDefects() {
			if string(defect.Kind()) == kind && strings.HasPrefix(defect.Item(), item) && defect.Location().File() == file &&
				defect.Location().Line() == line && defect.Target() == target && slices.Equal(defect.UncoveredArtifactTypes(), uncovered) {
				return nil
			}
		}
		return fmt.Errorf("defect %s of %s in %s line %d with target %q and uncovered %v: missing in %+v", kind, item, file, line, target, uncovered, response.TracingDefects())
	}
}

func all(checks ...func(codingagentflow.OFTValidation) error) func(codingagentflow.OFTValidation) error {
	return func(response codingagentflow.OFTValidation) error {
		for _, check := range checks {
			if err := check(response); err != nil {
				return err
			}
		}
		return nil
	}
}

// [at -> scn~oft-tracing-defect-reporter_source-location~1]
func TestOFTTracingDefectReporter_sourceLocation(t *testing.T) {
	oftvalidation.Validate(t,
		[]acceptance.File{
			featureFile("feat~located-fixture-feature~1"),
			requirementFile("req~located-fixture-requirement~1", "feat~located-fixture-feature~1"),
		},
		all(
			expectItem("feat~located-fixture-feature~1", "features.md", 4, []string{"req"}),
			expectItem("req~located-fixture-requirement~1", "requirements.md", 4, nil),
		),
	)
}

// [at -> scn~oft-tracing-defect-reporter_uncovered-item~1]
func TestOFTTracingDefectReporter_uncoveredItem(t *testing.T) {
	oftvalidation.Validate(t,
		[]acceptance.File{featureFile("feat~uncovered-fixture-feature~1")},
		expectDefect("uncovered", "feat~uncovered-fixture-feature~1", "features.md", 4, "", []string{"req"}),
	)
}

// [at -> scn~oft-tracing-defect-reporter_link-defect~1]
func TestOFTTracingDefectReporter_linkDefect(t *testing.T) {
	for _, row := range []struct {
		feature  string
		covering acceptance.File
		item     string
		kind     string
		target   string
		line     int
	}{
		{"feat~needed-fixture-feature~1", requirementFile("req~orphaned-fixture-requirement~1", "feat~other-fixture-feature~1"), "req~orphaned-fixture-requirement~1", "orphaned", "feat~other-fixture-feature~1", 4},
		{"feat~revised-fixture-feature~2", requirementFile("req~outdated-fixture-requirement~1", "feat~revised-fixture-feature~1"), "req~outdated-fixture-requirement~1", "outdated", "feat~revised-fixture-feature~2", 4},
		{"feat~revised-fixture-feature~1", requirementFile("req~predated-fixture-requirement~1", "feat~revised-fixture-feature~2"), "req~predated-fixture-requirement~1", "predated", "feat~revised-fixture-feature~1", 4},
		{"feat~unwanted-fixture-feature~1", oftvalidation.File("impl.go", implementationTemplate, "feat~unwanted-fixture-feature~1"), "impl~unwanted-fixture-feature-", "unwanted", "feat~unwanted-fixture-feature~1", 1},
	} {
		t.Run(row.kind, func(t *testing.T) {
			oftvalidation.Validate(t,
				[]acceptance.File{featureFile(row.feature), row.covering},
				expectDefect(row.kind, row.item, row.covering.Path, row.line, row.target, nil),
			)
		})
	}
}
