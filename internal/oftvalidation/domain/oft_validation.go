package domain

import "encoding/json"

// OFTValidation is the result of validating a Target Project. It reports whether tracing is valid, the OFT
// Specification Items, and the OFT Tracing Defects.
type OFTValidation struct {
	valid   bool
	items   []OFTSpecificationItem
	defects []OFTTracingDefect
}

func NewOFTValidation(valid bool) OFTValidation {
	return OFTValidation{valid: valid}
}

func (validation OFTValidation) Valid() bool {
	return validation.valid
}

func (validation OFTValidation) SpecificationItems() []OFTSpecificationItem {
	return validation.items
}

func (validation OFTValidation) TracingDefects() []OFTTracingDefect {
	return validation.defects
}

// oftValidationResponse is the JSON form of OFTValidation.
type oftValidationResponse struct {
	Valid              bool                        `json:"valid"`
	SpecificationItems []oftSpecificationItemEntry `json:"oftSpecificationItems,omitempty"`
	TracingDefects     []oftTracingDefectEntry     `json:"oftTracingDefects,omitempty"`
}

type oftSpecificationItemEntry struct {
	ID         string           `json:"id"`
	SourceFile string           `json:"sourceFile"`
	SourceLine int              `json:"sourceLine"`
	Coverage   oftCoverageEntry `json:"coverage"`
}

type oftCoverageEntry struct {
	Needed    []string `json:"needed"`
	Covered   []string `json:"covered"`
	Uncovered []string `json:"uncovered"`
}

type oftTracingDefectEntry struct {
	Kind                   OFTTracingDefectKind `json:"kind"`
	SpecificationItem      string               `json:"oftSpecificationItem"`
	SourceFile             string               `json:"sourceFile"`
	SourceLine             int                  `json:"sourceLine"`
	Target                 string               `json:"target,omitempty"`
	UncoveredArtifactTypes []string             `json:"uncoveredArtifactTypes,omitempty"`
}

// MarshalJSON writes the field valid and, when present, the OFT Specification Items and the OFT Tracing Defects.
func (validation OFTValidation) MarshalJSON() ([]byte, error) {
	// [impl -> req~oft-tracing-validation~2]
	// [impl -> req~oft-tracing-defect-reporting~1]
	response := oftValidationResponse{Valid: validation.valid}
	for _, item := range validation.items {
		response.SpecificationItems = append(response.SpecificationItems, oftSpecificationItemEntry{
			ID:         item.id,
			SourceFile: item.location.file,
			SourceLine: item.location.line,
			Coverage: oftCoverageEntry{
				Needed:    nonNil(item.coverage.needed),
				Covered:   nonNil(item.coverage.covered),
				Uncovered: nonNil(item.coverage.uncovered),
			},
		})
	}
	for _, defect := range validation.defects {
		response.TracingDefects = append(response.TracingDefects, oftTracingDefectEntry{
			Kind:                   defect.kind,
			SpecificationItem:      defect.item,
			SourceFile:             defect.location.file,
			SourceLine:             defect.location.line,
			Target:                 defect.target,
			UncoveredArtifactTypes: defect.uncoveredTypes,
		})
	}
	return json.Marshal(response)
}

// UnmarshalJSON reads the fields that MarshalJSON writes.
func (validation *OFTValidation) UnmarshalJSON(data []byte) error {
	var response oftValidationResponse
	if err := json.Unmarshal(data, &response); err != nil {
		return err
	}
	read := NewOFTValidation(response.Valid)
	for _, entry := range response.SpecificationItems {
		coverage := NewOFTCoverage(entry.Coverage.Needed, entry.Coverage.Covered, entry.Coverage.Uncovered)
		read.items = append(read.items, NewOFTSpecificationItem(entry.ID, NewOFTSourceLocation(entry.SourceFile, entry.SourceLine), coverage, nil, nil))
	}
	for _, entry := range response.TracingDefects {
		read.defects = append(read.defects, OFTTracingDefect{
			kind:           entry.Kind,
			item:           entry.SpecificationItem,
			location:       NewOFTSourceLocation(entry.SourceFile, entry.SourceLine),
			target:         entry.Target,
			uncoveredTypes: entry.UncoveredArtifactTypes,
		})
	}
	*validation = read
	return nil
}

// nonNil writes an empty list as [] instead of null.
func nonNil(values []string) []string {
	if values == nil {
		return []string{}
	}
	return values
}
