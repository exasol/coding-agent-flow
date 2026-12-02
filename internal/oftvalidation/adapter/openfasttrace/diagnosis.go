package openfasttrace

import (
	"fmt"
	"path/filepath"
	"regexp"
	"strings"
)

// problemKinds maps a part of an OpenFastTrace message to the kind of problem that CAF reports. The first match wins.
var problemKinds = []struct{ marker, kind string }{
	{"Error parsing version number from specification item ID", "invalid revision in an OFT Specification Item ID"},
	{"Error reading '", "unreadable file"},
	{"XmlParserException", "invalid XML"},
	{"Error processing line ", "invalid line"},
}

// exceptionClass finds the Java exception class of an uncaught exception, such as java.lang.IllegalArgumentException.
var exceptionClass = regexp.MustCompile(`Exception in thread "[^"\n]*" (?:[\w$]+\.)*([\w$]+)`)

// problemLocations find the file and, if present, the line in OpenFastTrace messages.
var problemLocations = []*regexp.Regexp{
	regexp.MustCompile(`Error processing line (.+?):(\d+) '`),
	regexp.MustCompile(`Error reading '(.+?)' at line (\d+)`),
	regexp.MustCompile(`Failed to parse file '(.+?)'`),
}

// withDiagnosis adds the file, the line, and the kind of problem that the OpenFastTrace diagnostics name to err. The
// diagnostics quote Target Project content, so err gets no other part of them.
func withDiagnosis(err error, stderr, root string) error {
	// [impl -> req~target-project-problem-location~1]
	// [impl -> req~target-project-content-out-of-errors~1]
	// [impl -> dsn~openfasttrace-diagnosis~1]
	if problem := diagnosis(stderr, root); problem != "" {
		return fmt.Errorf("%w: %s", err, problem)
	}
	return err
}

// diagnosis describes the problem in the OpenFastTrace diagnostics as "file line n: kind", or returns an empty string
// for unknown diagnostics.
func diagnosis(stderr, root string) string {
	kind := problemKind(stderr)
	if kind == "" {
		return ""
	}
	if location := problemLocation(stderr, root); location != "" {
		return location + ": " + kind
	}
	return kind
}

func problemKind(stderr string) string {
	for _, problem := range problemKinds {
		if strings.Contains(stderr, problem.marker) {
			return problem.kind
		}
	}
	if match := exceptionClass.FindStringSubmatch(stderr); match != nil {
		return match[1]
	}
	return ""
}

// problemLocation returns the project-relative file and the line of the problem, or an empty string when the
// diagnostics name no file in the Target Project.
func problemLocation(stderr, root string) string {
	for _, pattern := range problemLocations {
		match := pattern.FindStringSubmatch(stderr)
		if match == nil {
			continue
		}
		file, inRoot := projectFile(root, match[1])
		if !inRoot {
			return ""
		}
		if len(match) > 2 && match[2] != "0" {
			return file + " line " + match[2]
		}
		return file
	}
	return ""
}

// projectFile converts a file of the diagnostics to a slash-separated, project-relative path.
func projectFile(root, file string) (string, bool) {
	if !filepath.IsAbs(file) {
		file = filepath.Join(root, file)
	}
	relative, err := filepath.Rel(root, file)
	if err != nil || relative == ".." || strings.HasPrefix(relative, ".."+string(filepath.Separator)) {
		return "", false
	}
	return filepath.ToSlash(relative), true
}
