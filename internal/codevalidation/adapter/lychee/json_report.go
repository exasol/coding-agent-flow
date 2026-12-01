package lychee

import (
	"encoding/json"
	"errors"
	"net/url"
	"path/filepath"
	"regexp"
	"strings"

	exaerror "github.com/exasol/error-reporting-go"

	"github.com/exasol/coding-agent-flow/internal/codevalidation/domain"
)

// jsonReport is the part of the lychee JSON report that lists the failed links per input file.
type jsonReport struct {
	ErrorMap   map[string][]jsonResponse `json:"error_map"`
	TimeoutMap map[string][]jsonResponse `json:"timeout_map"`
}

type jsonResponse struct {
	URL    string `json:"url"`
	Status struct {
		Text string `json:"text"`
	} `json:"status"`
	Span struct {
		Line int `json:"line"`
	} `json:"span"`
}

// inputErrorURL is the URL of a lychee report entry for an input that lychee cannot read.
const inputErrorURL = "error:"

// unreadableFile finds the file in the status of an input that lychee cannot read.
var unreadableFile = regexp.MustCompile(`Cannot read input content from file '(.+)'`)

// readJSONReport reads the Broken Links from a lychee JSON report. linkFailures is true for lychee exit code 2. The
// report must list failed links exactly when linkFailures is true. An input that lychee cannot read is an error.
func readJSONReport(output []byte, root string, linkFailures bool) (domain.LinkValidation, error) {
	// [impl -> req~target-project-error-messages~1]
	// [impl -> dsn~lychee-json-report~1]
	var report jsonReport
	if err := json.Unmarshal(output, &report); err != nil {
		return domain.LinkValidation{}, reportError("the report is no lychee JSON report")
	}
	var brokenLinks []domain.BrokenLink
	for _, responsesByInput := range []map[string][]jsonResponse{report.ErrorMap, report.TimeoutMap} {
		for input, responses := range responsesByInput {
			source := projectPath(root, input)
			for _, response := range responses {
				if response.URL == inputErrorURL {
					return domain.LinkValidation{}, inputError(root, response.Status.Text)
				}
				link := domain.NewLink(source, response.Span.Line, linkTarget(root, response.URL))
				brokenLinks = append(brokenLinks, domain.NewBrokenLink(link, response.Status.Text))
			}
		}
	}
	if linkFailures != (len(brokenLinks) > 0) {
		return domain.LinkValidation{}, reportError("the exit code does not match the failed links in the report")
	}
	return domain.NewLinkValidation(brokenLinks), nil
}

// projectPath converts an input file of the report, such as ./doc/a.md, to a slash-separated, project-relative path.
func projectPath(root, input string) string {
	if filepath.IsAbs(input) {
		if relative, inRoot := relativeTo(root, input); inRoot {
			return relative
		}
		return filepath.ToSlash(input)
	}
	return filepath.ToSlash(filepath.Clean(input))
}

// linkTarget converts a file URL in the Target Project to a project-relative path with an optional #anchor.
// It keeps other URLs.
func linkTarget(root, target string) string {
	parsed, err := url.Parse(target)
	if err != nil || parsed.Scheme != "file" {
		return target
	}
	relative, inRoot := relativeTo(root, filepath.FromSlash(parsed.Path))
	if !inRoot {
		return target
	}
	if parsed.Fragment != "" {
		return relative + "#" + parsed.Fragment
	}
	return relative
}

func relativeTo(root, path string) (string, bool) {
	for _, base := range candidateRoots(root) {
		relative, err := filepath.Rel(base, path)
		if err == nil && relative != ".." && !strings.HasPrefix(relative, ".."+string(filepath.Separator)) {
			return filepath.ToSlash(relative), true
		}
	}
	return "", false
}

// candidateRoots returns the root as given and with symbolic links resolved, since lychee may report either.
func candidateRoots(root string) []string {
	if resolved, err := filepath.EvalSymlinks(root); err == nil && resolved != root {
		return []string{root, resolved}
	}
	return []string{root}
}

// inputError names the unreadable Target Project file from the status of the lychee report entry.
func inputError(root, status string) error {
	// [impl -> req~target-project-path~1]
	// [impl -> dsn~lychee-json-report~1]
	reason := "lychee cannot read a Target Project file"
	if match := unreadableFile.FindStringSubmatch(status); match != nil {
		reason = "lychee cannot read the Target Project file " + projectPath(root, match[1])
	}
	return runError(errors.New(reason))
}

func reportError(reason string) error {
	return exaerror.New("E-CAF-3").
		Message("Failed to read the lychee report: {{reason|uq}}.").
		Parameter("reason", reason).
		Mitigation("Use lychee " + lycheeVersion + ", the version CAF supports.")
}
