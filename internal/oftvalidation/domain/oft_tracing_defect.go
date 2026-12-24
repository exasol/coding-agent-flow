package domain

import (
	"cmp"
	"slices"
	"strconv"
	"strings"
)

// OFTTracingDefectKind is the kind of tracing problem of an OFT Specification Item.
type OFTTracingDefectKind string

const (
	// OFTUncovered marks a needed OFT Artifact Type without a covering item.
	OFTUncovered OFTTracingDefectKind = "uncovered"
	// OFTOrphaned marks a coverage link to a missing item or revision.
	OFTOrphaned OFTTracingDefectKind = "orphaned"
	// OFTOutdated marks a coverage link to an older revision of an existing item.
	OFTOutdated OFTTracingDefectKind = "outdated"
	// OFTPredated marks a coverage link to a newer revision of an existing item.
	OFTPredated OFTTracingDefectKind = "predated"
	// OFTUnwanted marks a coverage link to an item that needs another OFT Artifact Type.
	OFTUnwanted OFTTracingDefectKind = "unwanted"
)

// OFTTracingDefect is a tracing problem of one OFT Specification Item at its OFT Source Location. A coverage link
// defect names its target, and an uncovered item names its uncovered OFT Artifact Types.
type OFTTracingDefect struct {
	kind           OFTTracingDefectKind
	item           string
	location       OFTSourceLocation
	target         string
	uncoveredTypes []string
}

func (defect OFTTracingDefect) Kind() OFTTracingDefectKind {
	return defect.kind
}

// Item returns the ID of the OFT Specification Item with the defect.
func (defect OFTTracingDefect) Item() string {
	return defect.item
}

func (defect OFTTracingDefect) Location() OFTSourceLocation {
	return defect.location
}

// Target returns the ID of the coverage link target, or an empty string for an uncovered item.
func (defect OFTTracingDefect) Target() string {
	return defect.target
}

func (defect OFTTracingDefect) UncoveredArtifactTypes() []string {
	return defect.uncoveredTypes
}

// tracingDefects derives the OFT Tracing Defects of the items, ordered by source location.
func tracingDefects(items []OFTSpecificationItem) []OFTTracingDefect {
	// [impl -> req~oft-tracing-defect-reporting~1]
	// [impl -> dsn~oft-tracing-defect-reporter~1]
	byID := make(map[string]OFTSpecificationItem, len(items))
	revisions := make(map[string][]int, len(items))
	for _, item := range items {
		byID[item.id] = item
		if artifact, revision, ok := splitRevision(item.id); ok {
			revisions[artifact] = append(revisions[artifact], revision)
		}
	}
	var defects []OFTTracingDefect
	for _, item := range items {
		if uncovered := item.coverage.uncovered; len(uncovered) > 0 {
			defects = append(defects, OFTTracingDefect{kind: OFTUncovered, item: item.id, location: item.location, uncoveredTypes: uncovered})
		}
		for _, target := range item.covers {
			if _, exists := byID[target]; !exists {
				defects = append(defects, linkDefects(item, target, revisions)...)
			}
		}
		for _, covering := range item.coveredBy {
			if covering.status == OFTCoveringUnexpected {
				defects = append(defects, OFTTracingDefect{kind: OFTUnwanted, item: covering.id, location: byID[covering.id].location, target: item.id})
			}
		}
	}
	slices.SortFunc(defects, compareDefects)
	return slices.CompactFunc(defects, func(a, b OFTTracingDefect) bool { return compareDefects(a, b) == 0 })
}

// linkDefects reports a link from item to the missing target as orphaned, and each existing revision of the target as
// outdated when it is newer and as predated when it is older.
func linkDefects(item OFTSpecificationItem, target string, revisions map[string][]int) []OFTTracingDefect {
	defects := []OFTTracingDefect{{kind: OFTOrphaned, item: item.id, location: item.location, target: target}}
	artifact, linked, ok := splitRevision(target)
	if !ok {
		return defects
	}
	for _, existing := range revisions[artifact] {
		kind := OFTOutdated
		if existing < linked {
			kind = OFTPredated
		}
		defects = append(defects, OFTTracingDefect{kind: kind, item: item.id, location: item.location, target: artifact + "~" + strconv.Itoa(existing)})
	}
	return defects
}

// splitRevision splits an ID such as feat~name~2 into feat~name and the revision 2.
func splitRevision(id string) (string, int, bool) {
	separator := strings.LastIndex(id, "~")
	if separator < 0 {
		return "", 0, false
	}
	revision, err := strconv.Atoi(id[separator+1:])
	if err != nil {
		return "", 0, false
	}
	return id[:separator], revision, true
}

func compareDefects(a, b OFTTracingDefect) int {
	return cmp.Or(
		compareLocations(a.location, b.location),
		cmp.Compare(a.item, b.item),
		cmp.Compare(a.kind, b.kind),
		cmp.Compare(a.target, b.target),
	)
}

func compareLocations(a, b OFTSourceLocation) int {
	return cmp.Or(cmp.Compare(a.file, b.file), cmp.Compare(a.line, b.line))
}
