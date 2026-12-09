// Package global proves the Gherkin scenarios of the global domain classes, such as target_project.feature.
package global

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	codingagentflow "github.com/exasol/coding-agent-flow"
	"github.com/exasol/coding-agent-flow/test/acceptance"
	codevalidation "github.com/exasol/coding-agent-flow/test/acceptance/code-validation"
	validationentrypoint "github.com/exasol/coding-agent-flow/test/acceptance/validation-entry-point"
)

// fakeSecret is Target Project content that looks like a GitHub token.
const fakeSecret = "ghp_FakeSecret0123456789"

// secretPrefix is the shortest prefix of fakeSecret that the forms of a response must not contain. Parsers often quote
// a shortened value, such as yaml.v3 with `ghp_Fak...`.
const secretPrefix = "ghp_"

// oftFiles hold valid OFT tracing.
var oftFiles = validationentrypoint.OFTTracing(true)

// invalidOFTFiles hold an OFT Specification Item ID with the fake secret and a revision that OpenFastTrace fails to read.
var invalidOFTFiles = []acceptance.File{acceptance.NewFile("requirements.md", "\n# OFT Requirement Document\n\n`req~%s~99999999999999999999`\n", fakeSecret)}

// linkFiles hold a valid Local Link.
var linkFiles = []acceptance.File{
	codevalidation.Document("README.md", "doc/guide.md"),
	acceptance.NewFile("doc/guide.md", "\n# Guide\n"),
}

// runnerConfiguration selects the OFT Tracing Validator in the Validation Runner.
var runnerConfiguration = validationentrypoint.Configuration("oft-tracing-validator")

// operation is a public CAF Operation with files that give a valid result.
type operation struct {
	files []acceptance.File
	// unreadable is the file of files that the test makes unreadable. It is empty for an operation that reads no file
	// content, so the unreadable-file scenarios leave it out.
	unreadable string
	// invalidFiles make the CAF Operation return an error or a tool-failure result. They hold the fake secret.
	invalidFiles []acceptance.File
	run          func(context.Context, codingagentflow.TargetProject) (any, error)
}

// operations lists each public CAF Operation.
var operations = map[string]operation{
	"OFT Tracing Validator": {oftFiles, "requirements.md", invalidOFTFiles, runOFTTracingValidator},
	// lychee reports each problem with a document as a Broken Link, a result that names what lychee found, so no content
	// makes the Link Checkers return an error.
	"Link Checker":          {linkFiles, "README.md", nil, runLinkChecker},
	"External Link Checker": {linkFiles, "README.md", nil, runExternalLinkChecker},
	// The Validation Runner reports a failed validator as a tool-failure result and an unreadable .caf.yaml as an error.
	"Validation Runner": {append([]acceptance.File{runnerConfiguration}, oftFiles...), ".caf.yaml",
		append([]acceptance.File{runnerConfiguration}, invalidOFTFiles...), runValidationRunner},
	// The Validation Runner reports an unknown validation, here named with the fake secret, as a tool-failure result.
	"Validation Runner with an unknown validation": {append([]acceptance.File{runnerConfiguration}, oftFiles...), ".caf.yaml",
		append([]acceptance.File{validationentrypoint.Configuration("oft-tracing-validator", fakeSecret)}, oftFiles...), runValidationRunner},
	// The Target Project Finder only checks that .caf.yaml exists and reads no file content, so the unreadable-file and
	// content-privacy scenarios leave it out. The Validation Runner reads .caf.yaml.
	"Target Project Finder": {[]acceptance.File{runnerConfiguration}, "", nil, runTargetProjectFinder},
}

func runOFTTracingValidator(ctx context.Context, targetProject codingagentflow.TargetProject) (any, error) {
	return codingagentflow.NewOFTTracingValidator().Validate(ctx, targetProject)
}

func runLinkChecker(ctx context.Context, targetProject codingagentflow.TargetProject) (any, error) {
	return codingagentflow.NewLinkChecker().Check(ctx, targetProject)
}

func runExternalLinkChecker(ctx context.Context, targetProject codingagentflow.TargetProject) (any, error) {
	return codingagentflow.NewLinkChecker(codingagentflow.WithExternalLinks()).Check(ctx, targetProject)
}

func runValidationRunner(ctx context.Context, targetProject codingagentflow.TargetProject) (any, error) {
	runner, err := codingagentflow.NewValidationRunner()
	if err != nil {
		return nil, err
	}
	return runner.Run(ctx, targetProject)
}

// foundTargetProject is the response of the Target Project Finder.
type foundTargetProject struct {
	Path  string
	Found bool
}

// The Target Project Finder starts its search in the directory of the fixture.
func runTargetProjectFinder(_ context.Context, fixture codingagentflow.TargetProject) (any, error) {
	targetProject, found, err := codingagentflow.NewTargetProjectFinder().Find(codingagentflow.NewStartDirectory(fixture.Path()))
	return foundTargetProject{targetProject.Path(), found}, err
}

// isToolFailure reports whether the response is a Validation Report with the Overall Result tool_failure.
func isToolFailure(response any) bool {
	report, isReport := response.(codingagentflow.ValidationReport)
	return isReport && report.Status() == codingagentflow.ToolFailure
}

// [at -> scn~global-target-project_path-no-directory~1]
func TestTargetProject_pathNoDirectory(t *testing.T) {
	for name, operation := range operations {
		file := acceptance.WriteFiles(t, []acceptance.File{{Path: "project.md", Content: "# Not a directory\n"}})
		for path, targetProjectPath := range map[string]string{
			"missing":        filepath.Join(t.TempDir(), "missing"),
			"a regular file": filepath.Join(file, "project.md"),
		} {
			_, err := operation.run(t.Context(), codingagentflow.NewTargetProject(targetProjectPath))

			if err == nil || !strings.Contains(err.Error(), "Target Project") {
				t.Errorf("%s, path %s: expected an error containing \"Target Project\", got %v", name, path, err)
			}
		}
	}
}

// [at -> scn~global-target-project_symlinked-path~1]
func TestTargetProject_symlinkedPath(t *testing.T) {
	for name, operation := range operations {
		directory := acceptance.TargetProject(t, operation.files)
		link := filepath.Join(t.TempDir(), "link")
		if err := os.Symlink(directory.Path(), link); err != nil {
			t.Fatal(err)
		}

		want, err := operation.run(t.Context(), directory)
		if err != nil {
			t.Fatalf("%s: directory: %v", name, err)
		}
		got, err := operation.run(t.Context(), codingagentflow.NewTargetProject(link))
		if err != nil {
			t.Errorf("%s: symbolic link: %v", name, err)
			continue
		}

		if wantJSON, gotJSON := marshal(t, want), marshal(t, got); !bytes.Equal(wantJSON, gotJSON) {
			t.Errorf("%s: got %s for the symbolic link, want %s of the directory", name, gotJSON, wantJSON)
		}
	}
}

// [at -> scn~global-target-project_unreadable-file~1]
func TestTargetProject_unreadableFile(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root reads every file")
	}
	for name, operation := range operations {
		if operation.unreadable == "" {
			continue
		}
		targetProject := acceptance.TargetProject(t, operation.files)
		file := filepath.Join(targetProject.Path(), filepath.FromSlash(operation.unreadable))
		if err := os.Chmod(file, 0o000); err != nil {
			t.Fatal(err)
		}

		response, err := operation.run(t.Context(), targetProject)

		if err == nil {
			t.Errorf("%s: expected an error for the unreadable %s, got %+v", name, operation.unreadable, response)
		}
	}
}

// [at -> scn~global-target-project_problem-location~1]
func TestTargetProject_problemLocation(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root reads every file")
	}
	for name, operation := range operations {
		if operation.unreadable == "" {
			continue
		}
		targetProject := acceptance.TargetProject(t, operation.files)
		if err := os.Chmod(filepath.Join(targetProject.Path(), filepath.FromSlash(operation.unreadable)), 0o000); err != nil {
			t.Fatal(err)
		}

		_, err := operation.run(t.Context(), targetProject)

		if err == nil || !strings.Contains(err.Error(), operation.unreadable) {
			t.Errorf("%s: expected an error that names %s, got %v", name, operation.unreadable, err)
		}
	}
}

// [at -> scn~global-target-project_read-only~1]
func TestTargetProject_readOnly(t *testing.T) {
	for name, operation := range operations {
		targetProject := acceptance.TargetProject(t, operation.files)

		if _, err := operation.run(t.Context(), targetProject); err != nil {
			t.Fatalf("%s: %v", name, err)
		}

		if err := acceptance.ExpectUnchanged(targetProject, operation.files); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
}

// [at -> scn~global-target-project_content-privacy~1]
func TestTargetProject_contentPrivacy(t *testing.T) {
	for name, operation := range operations {
		if operation.invalidFiles == nil {
			continue
		}
		targetProject := acceptance.TargetProject(t, operation.invalidFiles)

		response, err := operation.run(t.Context(), targetProject)

		if err == nil && !isToolFailure(response) {
			t.Errorf("%s: expected an error or a tool-failure result, got %+v", name, response)
			continue
		}
		for form, text := range forms(t, response, err) {
			if strings.Contains(text, secretPrefix) {
				t.Errorf("%s: the %s contains %q: %s", name, form, secretPrefix, text)
			}
		}
	}
}

// forms returns the error text, the JSON response, and the printed value of the result of a CAF Operation.
func forms(t *testing.T, response any, err error) map[string]string {
	t.Helper()
	result := map[string]string{
		"JSON response": string(marshal(t, response)),
		"printed value": fmt.Sprintf("%+v", response),
	}
	if err != nil {
		result["error text"] = err.Error()
		result["printed error"] = fmt.Sprintf("%+v", err)
		for cause := errors.Unwrap(err); cause != nil; cause = errors.Unwrap(cause) {
			result["printed error"] += "\n" + fmt.Sprintf("%+v", cause)
		}
	}
	return result
}

func marshal(t *testing.T, response any) []byte {
	t.Helper()
	result, err := json.Marshal(response)
	if err != nil {
		t.Fatal(err)
	}
	return result
}
