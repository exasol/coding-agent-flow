package lychee

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/exasol/coding-agent-flow/internal/codevalidation/domain"
	"github.com/exasol/coding-agent-flow/internal/global"
)

func TestArgumentsRequestAJSONReportWithFragmentsForTheSupportedExtensions(t *testing.T) {
	for _, scope := range []domain.LinkScope{domain.LocalLinks, domain.LocalAndExternalLinks} {
		arguments := strings.Join(arguments("/project", "/tmp/caf-lychee.toml", scope), " ")

		for _, expected := range []string{"--config /tmp/caf-lychee.toml", "--format json", "--include-fragments", "--extensions md,rst,txt,xml", "--root-dir /project"} {
			if !strings.Contains(arguments, expected) {
				t.Errorf("expected %q in %q", expected, arguments)
			}
		}
		if !strings.HasSuffix(arguments, " .") {
			t.Errorf("expected the Target Project as last argument in %q", arguments)
		}
	}
}

// [utest -> req~external-link-validation~1]
func TestArgumentsCheckLocalLinksOffline(t *testing.T) {
	arguments := strings.Join(arguments("/project", "/tmp/caf-lychee.toml", domain.LocalLinks), " ")

	if !strings.Contains(arguments, "--offline") || strings.Contains(arguments, "--accept") {
		t.Fatalf("expected an offline check in %q", arguments)
	}
}

func TestArgumentsCheckExternalLinksWithRateLimitedURLsAsValid(t *testing.T) {
	arguments := strings.Join(arguments("/project", "/tmp/caf-lychee.toml", domain.LocalAndExternalLinks), " ")

	if strings.Contains(arguments, "--offline") {
		t.Fatalf("expected no offline check in %q", arguments)
	}
	for _, expected := range []string{"--accept 200..=299,429", "--timeout 10", "--max-retries 2"} {
		if !strings.Contains(arguments, expected) {
			t.Errorf("expected %q in %q", expected, arguments)
		}
	}
}

// [utest -> req~target-project-read-only~1]
func TestWriteConfigurationDisablesTheCacheOutsideTheTargetProject(t *testing.T) {
	configuration, err := writeConfiguration()
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(configuration)

	content, err := os.ReadFile(configuration)
	if err != nil || !strings.Contains(string(content), "cache = false") {
		t.Fatalf("got %q, %v", content, err)
	}
}

func fakeLychee(t *testing.T, stdout, stderr string, exitCode int) string {
	t.Helper()
	directory := t.TempDir()
	for name, content := range map[string]string{"stdout": stdout, "stderr": stderr} {
		if err := os.WriteFile(filepath.Join(directory, name), []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	calls := filepath.Join(directory, "calls")
	script := fmt.Sprintf(`#!/bin/sh
if [ "$1" = "--version" ]; then echo "lychee %s"; exit 0; fi
{ pwd; echo "$@"; } > '%s'
cat '%s'
cat '%s' >&2
exit %d
`, lycheeVersion, calls, filepath.Join(directory, "stdout"), filepath.Join(directory, "stderr"), exitCode)
	binary := filepath.Join(directory, "lychee")
	if err := os.WriteFile(binary, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv(binaryEnvironmentVariable, binary)
	return calls
}

func findBrokenLinks(t *testing.T, root string) (domain.LinkValidation, error) {
	t.Helper()
	return NewAdapter().FindBrokenLinks(context.Background(), targetProject(root), domain.LocalLinks)
}

func TestFindBrokenLinksRunsLycheeInTheTargetProjectAndReadsItsReport(t *testing.T) {
	root := t.TempDir()
	report := `{"errors": 1, "error_map": {"./README.md": [
  {"url": "file://` + root + `/doc/missing.md", "status": {"text": "File not found"}, "span": {"line": 3}}
]}, "timeout_map": {}}`
	calls := fakeLychee(t, report, "", exitLinkFailures)

	validation, err := findBrokenLinks(t, root)

	if err != nil {
		t.Fatal(err)
	}
	if validation.Valid() || !validation.ContainsBrokenLink("README.md", "doc/missing.md") {
		t.Fatalf("expected the Broken Link doc/missing.md in README.md, got %+v", validation.BrokenLinks())
	}
	recorded, err := os.ReadFile(calls)
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.SplitN(string(recorded), "\n", 2)
	if resolved, _ := filepath.EvalSymlinks(root); lines[0] != root && lines[0] != resolved {
		t.Errorf("expected lychee to run in %s, got %s", root, lines[0])
	}
	configuration := regexpConfiguration.FindStringSubmatch(lines[1])
	if configuration == nil || !strings.Contains(lines[1], "--offline") {
		t.Fatalf("expected --config and --offline in %q", lines[1])
	}
	if _, err := os.Stat(configuration[1]); !os.IsNotExist(err) {
		t.Errorf("expected the CAF configuration %s to be removed after the check", configuration[1])
	}
}

func TestFindBrokenLinksReportsLycheeFailures(t *testing.T) {
	for name, test := range map[string]struct {
		stdout, stderr string
		exitCode       int
		want           []string
	}{
		"unexpected runtime failure": {"", "Error: no inputs", 1, []string{"E-CAF-2", "exit status 1"}},
		"configuration error":        {"", "Error: invalid config", 3, []string{"E-CAF-2", "exit status 3"}},
		"report is no JSON":          {"Error: crashed", "", exitLinkFailures, []string{"E-CAF-3", "no lychee JSON report"}},
		"success with failed links":  {report, "", exitSuccess, []string{"E-CAF-3", "exit code does not match"}},
		"failure without failed links": {`{"errors": 0, "error_map": {}, "timeout_map": {}}`, "", exitLinkFailures,
			[]string{"E-CAF-3", "exit code does not match"}},
	} {
		fakeLychee(t, test.stdout, test.stderr, test.exitCode)

		_, err := findBrokenLinks(t, t.TempDir())

		for _, want := range test.want {
			if err == nil || !strings.Contains(err.Error(), want) {
				t.Errorf("%s: expected an error with %q, got %v", name, want, err)
			}
		}
	}
}

func TestFindBrokenLinksReportsAMissingTargetProject(t *testing.T) {
	fakeLychee(t, "", "", exitSuccess)

	_, err := findBrokenLinks(t, filepath.Join(t.TempDir(), "missing"))

	if err == nil || !strings.Contains(err.Error(), "E-CAF-13") {
		t.Fatalf("expected E-CAF-13, got %v", err)
	}
}

// [utest -> req~target-project-directory~1]
func TestFindBrokenLinksRunsLycheeInTheDirectoryBehindASymbolicLink(t *testing.T) {
	root := t.TempDir()
	link := filepath.Join(t.TempDir(), "link")
	if err := os.Symlink(root, link); err != nil {
		t.Fatal(err)
	}
	resolved, err := filepath.EvalSymlinks(root)
	if err != nil {
		t.Fatal(err)
	}
	calls := fakeLychee(t, `{"errors": 0, "error_map": {}, "timeout_map": {}}`, "", exitSuccess)

	if _, err := findBrokenLinks(t, link); err != nil {
		t.Fatal(err)
	}
	recorded, err := os.ReadFile(calls)
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.SplitN(string(recorded), "\n", 2)
	if lines[0] != resolved || !strings.Contains(lines[1], "--root-dir "+resolved+" ") {
		t.Fatalf("expected lychee to run in %s with it as root directory, got %q", resolved, recorded)
	}
}

// fakeSecret is Target Project content that the error messages keep out.
const fakeSecret = "ghp_FakeSecret0123456789"

// [utest -> req~target-project-content-out-of-errors~1]
func TestFindBrokenLinksKeepsTargetProjectContentOutOfTheError(t *testing.T) {
	unreadable := `{"errors": 1, "error_map": {".": [{"url": "error:", "status": {"text": "Error reading input '.': Cannot read input content from file './doc/a.md'", "details": "Permission denied: ` + fakeSecret + `"}}]}, "timeout_map": {}}`
	for name, test := range map[string]struct {
		stdout, stderr string
		exitCode       int
		want           string
	}{
		"failed run":      {"", "Error: [x](" + fakeSecret + ") is invalid", 1, "exit status 1"},
		"no JSON report":  {"[x](" + fakeSecret + ")", "", exitLinkFailures, "no lychee JSON report"},
		"unreadable file": {unreadable, "", exitLinkFailures, "cannot read the Target Project file doc/a.md"},
	} {
		fakeLychee(t, test.stdout, test.stderr, test.exitCode)

		validation, err := findBrokenLinks(t, t.TempDir())

		if err == nil || !strings.Contains(err.Error(), test.want) {
			t.Errorf("%s: expected an error with %q, got %v", name, test.want, err)
			continue
		}
		response, jsonErr := json.Marshal(validation)
		if jsonErr != nil {
			t.Fatal(jsonErr)
		}
		for form, text := range map[string]string{"error": err.Error(), "printed error": fmt.Sprintf("%+v", err), "JSON response": string(response), "printed response": fmt.Sprintf("%+v", validation)} {
			if strings.Contains(text, "ghp_") {
				t.Errorf("%s: %s holds Target Project content: %s", name, form, text)
			}
		}
	}
}

func TestFindBrokenLinksStopsWhenCancelled(t *testing.T) {
	binary := filepath.Join(t.TempDir(), "lychee")
	script := "#!/bin/sh\nif [ \"$1\" = \"--version\" ]; then echo \"lychee " + lycheeVersion + "\"; exit 0; fi\nexec sleep 30\n"
	if err := os.WriteFile(binary, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv(binaryEnvironmentVariable, binary)
	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()
	started := time.Now()

	_, err := NewAdapter().FindBrokenLinks(ctx, targetProject(t.TempDir()), domain.LocalLinks)

	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("expected the context error, got %v", err)
	}
	if elapsed := time.Since(started); elapsed > 5*time.Second {
		t.Fatalf("expected the check to stop at once, took %s", elapsed)
	}
}

var regexpConfiguration = regexp.MustCompile(`--config (\S+)`)

func targetProject(path string) global.TargetProject {
	return global.NewTargetProject(path)
}
