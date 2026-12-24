package domain

import (
	"cmp"
	"slices"
)

// OFTResult is the verdict that OFT reports for a trace.
type OFTResult string

const (
	// OFTSuccess reports that OFT finds no tracing defect.
	OFTSuccess OFTResult = "success"
	// OFTFailure reports that OFT finds at least one tracing defect.
	OFTFailure OFTResult = "failure"
)

// OFTTrace is what OFT reports for a Target Project: its verdict and its OFT Specification Items.
type OFTTrace struct {
	result OFTResult
	items  []OFTSpecificationItem
}

// NewOFTTrace orders the items by source location.
func NewOFTTrace(result OFTResult, items ...OFTSpecificationItem) OFTTrace {
	sorted := slices.Clone(items)
	slices.SortStableFunc(sorted, func(a, b OFTSpecificationItem) int {
		return cmp.Or(compareLocations(a.location, b.location), cmp.Compare(a.id, b.id))
	})
	return OFTTrace{result: result, items: sorted}
}

func (trace OFTTrace) Result() OFTResult {
	return trace.result
}

func (trace OFTTrace) Items() []OFTSpecificationItem {
	return trace.items
}

// Validation translates the verdict of OFT into the OFT Validation: tracing is valid when OFT finds no tracing defect.
// The OFT Validation also reports the items and, for the OFT Result failure, their OFT Tracing Defects.
func (trace OFTTrace) Validation() OFTValidation {
	// [impl -> req~oft-tracing-validation~2]
	// [impl -> dsn~oft-tracing-validator~1]
	// [impl -> dsn~oft-tracing-defect-reporter~1]
	validation := OFTValidation{valid: trace.result == OFTSuccess, items: trace.items}
	if trace.result == OFTFailure {
		validation.defects = tracingDefects(trace.items)
	}
	return validation
}
