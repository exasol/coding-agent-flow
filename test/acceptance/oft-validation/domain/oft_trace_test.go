// Package domain proves the Gherkin scenarios of each domain class, such as oft_trace.feature, without the services.
package domain

import (
	"testing"

	"github.com/exasol/coding-agent-flow/internal/oftvalidation/domain"
)

// item creates an OFT Specification Item that needs the OFT Artifact Types and covers the OFT Specification Items.
func item(t *testing.T, id string, needs []domain.OFTArtifactType, covers ...string) domain.OFTSpecificationItem {
	t.Helper()
	var covered []domain.OFTSpecificationItemID
	for _, text := range covers {
		covered = append(covered, parse(t, text))
	}
	return domain.NewOFTSpecificationItem(parse(t, id), domain.NewOFTCoverage(needs, covered))
}

func parse(t *testing.T, text string) domain.OFTSpecificationItemID {
	t.Helper()
	id, err := domain.ParseOFTSpecificationItemID(text)
	if err != nil {
		t.Fatal(err)
	}
	return id
}

func needs(types ...domain.OFTArtifactType) []domain.OFTArtifactType {
	return types
}

// oftTraceCase derives the OFT Validation from the items.
type oftTraceCase struct {
	name  string
	items func(*testing.T) []domain.OFTSpecificationItem
	valid bool
}

// Each row checks one example of a scenario.
var oftTraceCases = []oftTraceCase{
	// [at -> scn~domain-oft-trace_valid-when-each-need-is-covered~1]
	{name: "item without needs", valid: true, items: func(t *testing.T) []domain.OFTSpecificationItem {
		return []domain.OFTSpecificationItem{item(t, "feat~f~1", nil)}
	}},
	// [at -> scn~domain-oft-trace_valid-when-each-need-is-covered~1]
	{name: "covered feature", valid: true, items: func(t *testing.T) []domain.OFTSpecificationItem {
		return []domain.OFTSpecificationItem{item(t, "feat~f~1", needs("req")), item(t, "req~r~1", nil, "feat~f~1")}
	}},
	// [at -> scn~domain-oft-trace_valid-when-each-need-is-covered~1]
	{name: "covered chain", valid: true, items: func(t *testing.T) []domain.OFTSpecificationItem {
		return []domain.OFTSpecificationItem{
			item(t, "feat~f~1", needs("req")), item(t, "req~r~1", needs("impl"), "feat~f~1"), item(t, "impl~i~1", nil, "req~r~1"),
		}
	}},
	// [at -> scn~domain-oft-trace_invalid-when-a-need-is-uncovered~1]
	{name: "uncovered feature", items: func(t *testing.T) []domain.OFTSpecificationItem {
		return []domain.OFTSpecificationItem{item(t, "feat~f~1", needs("req"))}
	}},
	// [at -> scn~domain-oft-trace_invalid-when-a-need-is-uncovered~1]
	{name: "uncovered requirement", items: func(t *testing.T) []domain.OFTSpecificationItem {
		return []domain.OFTSpecificationItem{item(t, "feat~f~1", needs("req")), item(t, "req~r~1", needs("impl"), "feat~f~1")}
	}},
	// [at -> scn~domain-oft-trace_invalid-when-a-link-misses-its-target~1]
	{name: "missing target", items: func(t *testing.T) []domain.OFTSpecificationItem {
		return []domain.OFTSpecificationItem{item(t, "req~r~1", nil, "feat~missing~1")}
	}},
	// [at -> scn~domain-oft-trace_invalid-when-a-link-misses-its-target~1]
	{name: "older revision", items: func(t *testing.T) []domain.OFTSpecificationItem {
		return []domain.OFTSpecificationItem{item(t, "feat~f~2", needs("req")), item(t, "req~r~1", nil, "feat~f~1")}
	}},
	// [at -> scn~domain-oft-trace_invalid-when-a-link-misses-its-target~1]
	{name: "newer revision", items: func(t *testing.T) []domain.OFTSpecificationItem {
		return []domain.OFTSpecificationItem{item(t, "feat~f~1", needs("req")), item(t, "req~r~1", nil, "feat~f~2")}
	}},
	// [at -> scn~domain-oft-trace_invalid-on-unwanted-coverage~1]
	{name: "unwanted coverage", items: func(t *testing.T) []domain.OFTSpecificationItem {
		return []domain.OFTSpecificationItem{
			item(t, "feat~f~1", needs("req")), item(t, "req~r~1", nil, "feat~f~1"), item(t, "impl~i~1", nil, "feat~f~1"),
		}
	}},
	// [at -> scn~domain-oft-trace_invalid-on-duplicate-id~1]
	{name: "duplicate ID", items: func(t *testing.T) []domain.OFTSpecificationItem {
		return []domain.OFTSpecificationItem{
			item(t, "feat~f~1", needs("req")), item(t, "feat~f~1", needs("req")), item(t, "req~r~1", nil, "feat~f~1"),
		}
	}},
}

func TestOFTTrace(t *testing.T) {
	for _, test := range oftTraceCases {
		t.Run(test.name, func(t *testing.T) {
			validation := domain.NewOFTTrace(test.items(t), domain.OFTSuccess).Validation()

			if validation.Valid() != test.valid {
				t.Errorf("valid: got %t, want %t", validation.Valid(), test.valid)
			}
		})
	}
}
