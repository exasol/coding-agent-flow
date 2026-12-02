package openfasttrace

import (
	"path/filepath"
	"testing"
)

// [utest -> req~target-project-problem-location~1]
// [utest -> dsn~openfasttrace-diagnosis~1]
func TestDiagnosisNamesTheFileTheLineAndTheKindOfProblem(t *testing.T) {
	root := filepath.FromSlash("/project")
	for name, test := range map[string]struct{ stderr, want string }{
		"invalid revision in a tag": {`Exception in thread "main" org.itsallcode.openfasttrace.api.importer.ImporterException: Error processing line /project/a.go:7 '// ghp_x': Error parsing version number from specification item ID: "dsn~ghp_x~9999999999"`,
			"a.go line 7: invalid revision in an OFT Specification Item ID"},
		"invalid revision in Markdown": {`Exception in thread "main" java.lang.IllegalArgumentException: Error parsing version number from specification item ID: "req~ghp_x~9999999999"`,
			"invalid revision in an OFT Specification Item ID"},
		"unreadable file": {`Exception in thread "main" org.itsallcode.openfasttrace.api.importer.ImporterException: Error reading '/project/doc/requirements.md' at line 0: /project/doc/requirements.md`,
			"doc/requirements.md: unreadable file"},
		"invalid XML": {`Exception in thread "main" org.itsallcode.openfasttrace.importer.xmlparser.XmlParserException: Failed to parse file '/project/a.xml': XML document structures must start and end within the same entity.`,
			"a.xml: invalid XML"},
		"unknown exception":        {`Exception in thread "main" java.lang.IllegalStateException: ghp_x`, "IllegalStateException"},
		"file outside the project": {`Exception in thread "main" org.itsallcode.openfasttrace.api.importer.ImporterException: Error reading '/other/a.md' at line 2: /other/a.md`, "unreadable file"},
		"unknown diagnostics":      {"Error: Invalid or corrupt jarfile ghp_x", ""},
		"no diagnostics":           {"", ""},
	} {
		if got := diagnosis(test.stderr, root); got != test.want {
			t.Errorf("%s: got %q, want %q", name, got, test.want)
		}
	}
}
