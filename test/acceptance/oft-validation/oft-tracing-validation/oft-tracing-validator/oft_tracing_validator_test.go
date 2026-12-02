package ofttracingvalidator

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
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

const implementingRequirementTemplate = `
# OFT Requirement Document

%s

Covers:

- %s

Needs: impl
`

const implementationTemplate = "// [impl->%s]\n"

func featureFile(featureID string) acceptance.File {
	return oftvalidation.File("features.md", featureTemplate, featureID)
}

func requirementFile(requirementID, featureID string) acceptance.File {
	return oftvalidation.File("requirements.md", requirementTemplate, requirementID, featureID)
}

// expectResponse checks the JSON form of the OFT Validation response.
func expectResponse(want string) func(codingagentflow.OFTValidation) error {
	return func(response codingagentflow.OFTValidation) error {
		output, err := json.Marshal(response)
		if err != nil {
			return err
		}
		if string(output) != want {
			return fmt.Errorf("response: got %s, want %s", output, want)
		}
		return nil
	}
}

// [at -> scn~oft-tracing-validator_valid~2]
func TestOFTTracingValidator_valid(t *testing.T) {
	oftvalidation.Validate(t,
		[]acceptance.File{
			featureFile("feat~valid-fixture-feature~1"),
			requirementFile("req~valid-fixture-requirement~1", "feat~valid-fixture-feature~1"),
		},
		expectResponse(`{"valid":true}`),
	)
}

// [at -> scn~oft-tracing-validator_invalid~2]
func TestOFTTracingValidator_invalid(t *testing.T) {
	oftvalidation.Validate(t,
		[]acceptance.File{featureFile("feat~invalid-fixture-feature~1")},
		expectResponse(`{"valid":false}`),
	)
}

// [at -> scn~oft-tracing-validator_implementation-coverage~1]
func TestOFTTracingValidator_implementationCoverage(t *testing.T) {
	chain := []acceptance.File{
		featureFile("feat~chain-fixture-feature~1"),
		oftvalidation.File("requirements.md", implementingRequirementTemplate, "req~chain-fixture-requirement~1", "feat~chain-fixture-feature~1"),
	}
	for _, row := range []struct {
		source []acceptance.File
		valid  bool
	}{
		{[]acceptance.File{oftvalidation.File("src/main.go", implementationTemplate, "req~chain-fixture-requirement~1")}, true},
		{nil, false},
	} {
		oftvalidation.Validate(t, append(chain[:len(chain):len(chain)], row.source...), expectResponse(fmt.Sprintf(`{"valid":%t}`, row.valid)))
	}
}

// [at -> scn~oft-tracing-validator_no-specification-items~1]
func TestOFTTracingValidator_noSpecificationItems(t *testing.T) {
	oftvalidation.Validate(t, nil, expectResponse(`{"valid":true}`))
	oftvalidation.Validate(t, []acceptance.File{oftvalidation.File("README.md", "# Project\n\nNo OFT Specification Items.\n")}, expectResponse(`{"valid":true}`))
}

// [at -> scn~oft-tracing-validator_nested-files~1]
func TestOFTTracingValidator_nestedFiles(t *testing.T) {
	oftvalidation.Validate(t,
		[]acceptance.File{
			oftvalidation.File("doc/deep/er/features.md", featureTemplate, "feat~nested-fixture-feature~1"),
			requirementFile("req~nested-fixture-requirement~1", "feat~nested-fixture-feature~1"),
		},
		expectResponse(`{"valid":true}`),
	)
}

// [at -> scn~oft-tracing-validator_target-project-path-no-directory~1]
func TestOFTTracingValidator_targetProjectPathNoDirectory(t *testing.T) {
	oftvalidation.ValidateFails(t, oftvalidation.MissingPath, nil, acceptance.ExpectError("Target Project"))
	oftvalidation.ValidateFails(t, oftvalidation.RegularFile, nil, acceptance.ExpectError("Target Project"))
}

// [at -> scn~oft-tracing-validator_symlinked-target-project~1]
func TestOFTTracingValidator_symlinkedTargetProject(t *testing.T) {
	oftvalidation.ValidateIn(t, oftvalidation.SymbolicLink,
		[]acceptance.File{featureFile("feat~linked-fixture-feature~1")},
		expectResponse(`{"valid":false}`),
	)
}

// [at -> scn~oft-tracing-validator_unreadable-file~1]
func TestOFTTracingValidator_unreadableFile(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root reads every file")
	}
	unreadable := func(t *testing.T, files []acceptance.File) codingagentflow.TargetProject {
		targetProject := acceptance.TargetProject(t, files)
		requirements := filepath.Join(targetProject.Path(), "requirements.md")
		if err := os.Chmod(requirements, 0); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = os.Chmod(requirements, 0o600) })
		return targetProject
	}
	oftvalidation.ValidateFails(t, unreadable,
		[]acceptance.File{
			featureFile("feat~unreadable-fixture-feature~1"),
			requirementFile("req~unreadable-fixture-requirement~1", "feat~unreadable-fixture-feature~1"),
		},
		acceptance.ExpectError("requirements.md: unreadable file"),
	)
}

// [at -> scn~oft-tracing-validator_read-only~1]
func TestOFTTracingValidator_readOnly(t *testing.T) {
	files := []acceptance.File{
		featureFile("feat~read-only-fixture-feature~1"),
		requirementFile("req~read-only-fixture-requirement~1", "feat~read-only-fixture-feature~1"),
	}
	oftvalidation.ValidateTargetProject(t, files, func(_ codingagentflow.OFTValidation, targetProject codingagentflow.TargetProject) error {
		return acceptance.ExpectUnchanged(targetProject, files)
	})
}
