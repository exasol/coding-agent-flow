// Package validationentrypoint holds the shared fixture of the Validation Entry Point use cases.
package validationentrypoint

import (
	"context"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"strings"
	"testing"

	codingagentflow "github.com/exasol/coding-agent-flow"
	"github.com/exasol/coding-agent-flow/test/acceptance"
)

// Configuration creates the .caf.yaml file that selects the validations in order.
func Configuration(validations ...string) acceptance.File {
	return acceptance.File{Path: ".caf.yaml", Content: "version: 1\nvalidators:\n  - " + strings.Join(validations, "\n  - ") + "\n"}
}

// OFT Feature and OFT Requirement documents.
const (
	featureTemplate     = "\n# OFT Feature Document\n\n%s\n\nNeeds: req\n"
	requirementTemplate = "\n# OFT Requirement Document\n\n%s\n\nCovers:\n\n- %s\n"
)

// OFTTracing creates an OFT Feature that needs an OFT Requirement and, for valid tracing, the OFT Requirement that covers it.
func OFTTracing(valid bool) []acceptance.File {
	files := []acceptance.File{acceptance.NewFile("features.md", featureTemplate, "feat~fixture-feature~1")}
	if valid {
		files = append(files, acceptance.NewFile("requirements.md", requirementTemplate, "req~fixture-requirement~1", "feat~fixture-feature~1"))
	}
	return files
}

// Project creates .caf.yaml with the validations and OFT documents with valid or invalid tracing.
func Project(validTracing bool, validations ...string) []acceptance.File {
	return append([]acceptance.File{Configuration(validations...)}, OFTTracing(validTracing)...)
}

// Run runs the Validation Runner for a target-project fixture with one or more files.
func Run(t *testing.T, files []acceptance.File, then func(codingagentflow.ValidationReport) error) {
	t.Helper()
	runner, err := codingagentflow.NewValidationRunner()
	if err != nil {
		t.Fatal(err)
	}
	acceptance.Run(t, files, acceptance.TargetProject, runner.Run, then)
}

// Stop runs the Agent Turn Validator for a target-project fixture with a Stop Event that has the Continuation Active flag.
func Stop(t *testing.T, files []acceptance.File, continuationActive bool, then func(codingagentflow.TurnDecision) error) {
	t.Helper()
	validator, err := codingagentflow.NewAgentTurnValidator()
	if err != nil {
		t.Fatal(err)
	}
	stop := func(ctx context.Context, project codingagentflow.TargetProject) (codingagentflow.TurnDecision, error) {
		return validator.Validate(ctx, codingagentflow.NewStopEvent(project, continuationActive))
	}
	acceptance.Run(t, files, acceptance.TargetProject, stop, then)
}

// FoundTargetProject is the response of the Target Project Finder, with the root as a slash-separated path relative to
// the directory of the fixture.
type FoundTargetProject struct {
	Root  string
	Found bool
}

// Configurations creates a .caf.yaml file in each slash-separated directory, such as "." or "project".
func Configurations(directories ...string) []acceptance.File {
	files := make([]acceptance.File, 0, len(directories))
	for _, directory := range directories {
		files = append(files, acceptance.File{Path: path.Join(directory, ".caf.yaml"), Content: Configuration("oft-tracing-validator").Content})
	}
	return files
}

// Find runs the Target Project Finder from start, a slash-separated directory of a fixture with one or more files. The
// Target Project Finder searches up to the filesystem root, so the test fails when a directory above the fixture holds
// a .caf.yaml, such as one on the machine that runs the test.
func Find(t *testing.T, files []acceptance.File, start string, then func(FoundTargetProject) error) {
	t.Helper()
	var directory string
	given := func(t *testing.T, files []acceptance.File) codingagentflow.StartDirectory {
		t.Helper()
		resolved, err := filepath.EvalSymlinks(acceptance.WriteFiles(t, files))
		if err != nil {
			t.Fatal(err)
		}
		directory = resolved
		ExpectNoConfigurationAbove(t, directory)
		startDirectory := filepath.Join(directory, filepath.FromSlash(start))
		if err := os.MkdirAll(startDirectory, 0o755); err != nil {
			t.Fatal(err)
		}
		return codingagentflow.NewStartDirectory(startDirectory)
	}
	find := func(_ context.Context, start codingagentflow.StartDirectory) (FoundTargetProject, error) {
		targetProject, found, err := codingagentflow.NewTargetProjectFinder().Find(start)
		if err != nil || !found {
			return FoundTargetProject{}, err
		}
		root, err := filepath.Rel(directory, targetProject.Path())
		return FoundTargetProject{Root: filepath.ToSlash(root), Found: true}, err
	}
	acceptance.Run(t, files, given, find, then)
}

// ExpectNoConfigurationAbove fails the test when a directory above the fixture directory holds a .caf.yaml.
func ExpectNoConfigurationAbove(t *testing.T, directory string) {
	t.Helper()
	for parent := filepath.Dir(directory); ; parent = filepath.Dir(parent) {
		configuration := filepath.Join(parent, ".caf.yaml")
		if _, err := os.Lstat(configuration); err == nil {
			t.Fatalf("remove %s: the Target Project Finder tests need no .caf.yaml above their fixture", configuration)
		}
		if filepath.Dir(parent) == parent {
			return
		}
	}
}

// ExpectTargetProject checks that the Target Project Finder found the root, a slash-separated directory of the fixture.
func ExpectTargetProject(root string) func(FoundTargetProject) error {
	return func(response FoundTargetProject) error {
		if !response.Found || response.Root != root {
			return fmt.Errorf("target project: got %+v, want root %q", response, root)
		}
		return nil
	}
}

// ExpectNoTargetProject checks that the Target Project Finder found no Target Project.
func ExpectNoTargetProject(response FoundTargetProject) error {
	return acceptance.Expect("found", false, response.Found)
}

// The error of the Target Project Finder and the Start Directory of the search.
type FailedSearch struct {
	Start string
	Err   error
}

// Runs the Target Project Finder from a Start Directory that does not exist.
func FindFromMissingDirectory(t *testing.T, then func(FailedSearch) error) {
	t.Helper()
	given := func(t *testing.T, _ []acceptance.File) codingagentflow.StartDirectory {
		return codingagentflow.NewStartDirectory(filepath.Join(t.TempDir(), "missing"))
	}
	find := func(_ context.Context, start codingagentflow.StartDirectory) (FailedSearch, error) {
		_, _, err := codingagentflow.NewTargetProjectFinder().Find(start)
		return FailedSearch{Start: start.Path(), Err: err}, nil
	}
	acceptance.Run(t, nil, given, find, then)
}

// FindFromStartDirectory runs the Target Project Finder from the Start Directory that start returns.
func FindFromStartDirectory(t *testing.T, start func(*testing.T) string, then func(FailedSearch) error) {
	t.Helper()
	given := func(t *testing.T, _ []acceptance.File) codingagentflow.StartDirectory {
		return codingagentflow.NewStartDirectory(start(t))
	}
	find := func(_ context.Context, start codingagentflow.StartDirectory) (FailedSearch, error) {
		_, _, err := codingagentflow.NewTargetProjectFinder().Find(start)
		return FailedSearch{Start: start.Path(), Err: err}, nil
	}
	acceptance.Run(t, nil, given, find, then)
}

// FindFromUnreadableDirectory runs the Target Project Finder from a directory without access permissions.
func FindFromUnreadableDirectory(t *testing.T, then func(FailedSearch) error) {
	t.Helper()
	directory := t.TempDir()
	if err := os.Chmod(directory, 0); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(directory, 0o700) })
	if _, err := os.ReadDir(directory); err == nil {
		t.Skip("cannot create an unreadable directory for the current user")
	}
	start := codingagentflow.NewStartDirectory(directory)
	_, _, err := codingagentflow.NewTargetProjectFinder().Find(start)
	if checkErr := then(FailedSearch{Start: start.Path(), Err: err}); checkErr != nil {
		t.Fatal(checkErr)
	}
}

// ExpectStartDirectoryError checks that the Target Project Finder returned E-CAF-17 with the Start Directory and problem kind.
func ExpectStartDirectoryError(kind string) func(FailedSearch) error {
	return func(search FailedSearch) error {
		if search.Err == nil || !strings.Contains(search.Err.Error(), "E-CAF-17") ||
			!strings.Contains(search.Err.Error(), search.Start) || !strings.Contains(search.Err.Error(), kind) {
			return fmt.Errorf("error: got %v, want E-CAF-17 with %s and %q", search.Err, search.Start, kind)
		}
		return nil
	}
}

// ExpectDecision checks the action of a TurnDecision and that its reason contains the text.
func ExpectDecision(action codingagentflow.TurnAction, reason string) func(codingagentflow.TurnDecision) error {
	return func(decision codingagentflow.TurnDecision) error {
		if decision.Action() != action || !strings.Contains(decision.Reason(), reason) {
			return fmt.Errorf("decision: got %s %q, want %s with %q", decision.Action(), decision.Reason(), action, reason)
		}
		return nil
	}
}

// Summary lists the results of a report as "validation: status".
func Summary(report codingagentflow.ValidationReport) []string {
	var lines []string
	for _, result := range report.Results() {
		lines = append(lines, fmt.Sprintf("%s: %s", result.Validation(), result.Status()))
	}
	return lines
}
