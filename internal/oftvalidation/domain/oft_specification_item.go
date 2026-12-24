package domain

// OFTSourceLocation is the project-relative source file and line of an OFT Specification Item.
type OFTSourceLocation struct {
	file string
	line int
}

func NewOFTSourceLocation(file string, line int) OFTSourceLocation {
	return OFTSourceLocation{file: file, line: line}
}

// File returns the slash-separated path relative to the Target Project.
func (location OFTSourceLocation) File() string {
	return location.file
}

func (location OFTSourceLocation) Line() int {
	return location.line
}

// OFTCoverage lists the OFT Artifact Types that an OFT Specification Item needs, and which of them are covered and
// uncovered.
type OFTCoverage struct {
	needed    []string
	covered   []string
	uncovered []string
}

func NewOFTCoverage(needed, covered, uncovered []string) OFTCoverage {
	return OFTCoverage{needed: needed, covered: covered, uncovered: uncovered}
}

func (coverage OFTCoverage) Needed() []string {
	return coverage.needed
}

func (coverage OFTCoverage) Covered() []string {
	return coverage.covered
}

func (coverage OFTCoverage) Uncovered() []string {
	return coverage.uncovered
}

// OFTCoveringStatus is how OFT rates the coverage link of a covering OFT Specification Item.
type OFTCoveringStatus string

// OFTCoveringUnexpected marks a covering item of an OFT Artifact Type that the covered item doesn't need.
const OFTCoveringUnexpected OFTCoveringStatus = "UNEXPECTED"

// OFTCoveringItem is an OFT Specification Item that covers another one, with the status of its coverage link.
type OFTCoveringItem struct {
	id     string
	status OFTCoveringStatus
}

func NewOFTCoveringItem(id string, status OFTCoveringStatus) OFTCoveringItem {
	return OFTCoveringItem{id: id, status: status}
}

// OFTSpecificationItem is an OFT Specification Item with its ID, such as feat~name~1, its OFT Source Location, its OFT
// Coverage, and its coverage links: the IDs it covers and the items that cover it.
type OFTSpecificationItem struct {
	id        string
	location  OFTSourceLocation
	coverage  OFTCoverage
	covers    []string
	coveredBy []OFTCoveringItem
}

func NewOFTSpecificationItem(id string, location OFTSourceLocation, coverage OFTCoverage, covers []string, coveredBy []OFTCoveringItem) OFTSpecificationItem {
	return OFTSpecificationItem{id: id, location: location, coverage: coverage, covers: covers, coveredBy: coveredBy}
}

func (item OFTSpecificationItem) ID() string {
	return item.id
}

func (item OFTSpecificationItem) Location() OFTSourceLocation {
	return item.location
}

func (item OFTSpecificationItem) Coverage() OFTCoverage {
	return item.coverage
}
