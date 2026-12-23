package domain

import (
	"slices"
	"testing"
)

func item(id, file string, line int, covers []string, coveredBy ...OFTCoveringItem) OFTSpecificationItem {
	return NewOFTSpecificationItem(id, NewOFTSourceLocation(file, line), OFTCoverage{}, covers, coveredBy)
}

func uncoveredItem(id string, uncovered ...string) OFTSpecificationItem {
	return NewOFTSpecificationItem(id, NewOFTSourceLocation("features.md", 4), NewOFTCoverage(uncovered, nil, uncovered), nil, nil)
}

// [utest -> req~oft-tracing-defect-reporting~1]
// [utest -> dsn~oft-tracing-defect-reporter~1]
func TestTracingDefects(t *testing.T) {
	for name, test := range map[string]struct {
		items []OFTSpecificationItem
		want  []OFTTracingDefect
	}{
		"covered": {
			items: []OFTSpecificationItem{item("feat~a~1", "features.md", 4, nil), item("req~b~1", "requirements.md", 4, []string{"feat~a~1"})},
		},
		"uncovered": {
			items: []OFTSpecificationItem{uncoveredItem("feat~a~1", "req", "dsn")},
			want:  []OFTTracingDefect{{kind: OFTUncovered, item: "feat~a~1", location: NewOFTSourceLocation("features.md", 4), uncoveredTypes: []string{"req", "dsn"}}},
		},
		"orphaned": {
			items: []OFTSpecificationItem{item("req~b~1", "requirements.md", 4, []string{"feat~missing~1"})},
			want:  []OFTTracingDefect{{kind: OFTOrphaned, item: "req~b~1", location: NewOFTSourceLocation("requirements.md", 4), target: "feat~missing~1"}},
		},
		"outdated": {
			items: []OFTSpecificationItem{item("feat~a~2", "features.md", 4, nil), item("req~b~1", "requirements.md", 4, []string{"feat~a~1", "feat~a~2"})},
			want: []OFTTracingDefect{
				{kind: OFTOrphaned, item: "req~b~1", location: NewOFTSourceLocation("requirements.md", 4), target: "feat~a~1"},
				{kind: OFTOutdated, item: "req~b~1", location: NewOFTSourceLocation("requirements.md", 4), target: "feat~a~2"},
			},
		},
		"predated": {
			items: []OFTSpecificationItem{item("feat~a~1", "features.md", 4, nil), item("req~b~1", "requirements.md", 4, []string{"feat~a~2"})},
			want: []OFTTracingDefect{
				{kind: OFTOrphaned, item: "req~b~1", location: NewOFTSourceLocation("requirements.md", 4), target: "feat~a~2"},
				{kind: OFTPredated, item: "req~b~1", location: NewOFTSourceLocation("requirements.md", 4), target: "feat~a~1"},
			},
		},
		"unwanted": {
			items: []OFTSpecificationItem{
				item("feat~a~1", "features.md", 4, nil, NewOFTCoveringItem("impl~a-1~0", OFTCoveringUnexpected), NewOFTCoveringItem("req~b~1", "COVERING")),
				item("impl~a-1~0", "impl.go", 1, []string{"feat~a~1"}),
				item("req~b~1", "requirements.md", 4, []string{"feat~a~1"}),
			},
			want: []OFTTracingDefect{{kind: OFTUnwanted, item: "impl~a-1~0", location: NewOFTSourceLocation("impl.go", 1), target: "feat~a~1"}},
		},
	} {
		got := NewOFTTrace(OFTFailure, test.items...).Validation().TracingDefects()

		if !slices.EqualFunc(got, test.want, equalDefects) {
			t.Errorf("%s: got %+v, want %+v", name, got, test.want)
		}
	}
}

// [utest -> dsn~oft-tracing-defect-reporter~1]
func TestTracingDefectsAreEmptyForTheOFTResultSuccess(t *testing.T) {
	trace := NewOFTTrace(OFTSuccess, item("req~rejected~1", "requirements.md", 4, []string{"feat~missing~1"}))

	if defects := trace.Validation().TracingDefects(); len(defects) != 0 {
		t.Errorf("got %+v, want none", defects)
	}
}

func equalDefects(a, b OFTTracingDefect) bool {
	return compareDefects(a, b) == 0 && slices.Equal(a.uncoveredTypes, b.uncoveredTypes)
}

func TestTracingDefectsAreOrderedBySourceLocation(t *testing.T) {
	trace := NewOFTTrace(OFTFailure, uncoveredItem("feat~b~1", "req"), item("req~a~1", "a.md", 9, []string{"feat~x~1"}), item("req~c~1", "a.md", 2, []string{"feat~y~1"}))

	var items []string
	for _, defect := range trace.Validation().TracingDefects() {
		items = append(items, defect.Item())
	}
	if want := []string{"req~c~1", "req~a~1", "feat~b~1"}; !slices.Equal(items, want) {
		t.Errorf("got %v, want %v", items, want)
	}
}
