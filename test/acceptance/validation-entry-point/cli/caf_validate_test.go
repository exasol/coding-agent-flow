package cli

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/exasol/coding-agent-flow/test/acceptance"
	validationentrypoint "github.com/exasol/coding-agent-flow/test/acceptance/validation-entry-point"
)

var cafBinary string

func TestMain(m *testing.M) {
	directory, err := os.MkdirTemp("", "caf-cli-test-")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	cafBinary = filepath.Join(directory, "caf")
	build := exec.Command("go", "build", "-o", cafBinary, "github.com/exasol/coding-agent-flow/cmd/caf")
	if output, err := build.CombinedOutput(); err != nil {
		fmt.Fprintf(os.Stderr, "build caf: %v\n%s", err, output)
		_ = os.RemoveAll(directory)
		os.Exit(1)
	}
	code := m.Run()
	_ = os.RemoveAll(directory)
	os.Exit(code)
}

type reportJSON struct {
	Status  string `json:"status"`
	Results []struct {
		Code string `json:"code"`
	} `json:"results"`
}

// [itest -> dsn~validation-command~1]
// [itest -> dsn~validation-command-output~1]
func TestCAFValidateReportsSelectedValidations(t *testing.T) {
	for name, test := range map[string]struct {
		files    []acceptance.File
		exitCode int
		status   string
		code     string
	}{
		"valid OFT tracing":   {project(true, "oft-tracing-validator"), 0, "pass", "CAF-OFT-TRACING-VALID"},
		"invalid OFT tracing": {project(false, "oft-tracing-validator"), 1, "finding", "CAF-OFT-TRACING-INVALID"},
		"unknown validation":  {project(true, "unknown-check"), 2, "tool_failure", "CAF-UNKNOWN-VALIDATOR"},
	} {
		root := acceptance.WriteFiles(t, test.files)

		exitCode, stdout, stderr := runCAF(t, root, "", "validate")

		if exitCode != test.exitCode || stderr != "" {
			t.Errorf("%s: got exit %d and stderr %q, want exit %d", name, exitCode, stderr, test.exitCode)
		}
		var report reportJSON
		if err := json.Unmarshal([]byte(stdout), &report); err != nil {
			t.Fatalf("%s: invalid report JSON %q: %v", name, stdout, err)
		}
		if report.Status != test.status || len(report.Results) != 1 || report.Results[0].Code != test.code {
			t.Errorf("%s: got report %+v, want status %s and code %s", name, report, test.status, test.code)
		}
	}
}

// [itest -> dsn~validation-command-output~1]
func TestCAFValidateReportsMissingConfiguration(t *testing.T) {
	root := t.TempDir()
	validationentrypoint.ExpectNoConfigurationAbove(t, root)
	exitCode, stdout, stderr := runCAF(t, root, "", "validate")

	if exitCode != 2 || stdout != "" || !strings.Contains(stderr, "E-CAF-14") {
		t.Fatalf("got exit %d, stdout %q, stderr %q", exitCode, stdout, stderr)
	}
}

// [itest -> dsn~validation-command-output~1]
func TestCAFValidateReportsInvalidConfiguration(t *testing.T) {
	root := acceptance.WriteFiles(t, []acceptance.File{{
		Path:    ".caf.yaml",
		Content: "version: invalid\nvalidators: [oft-tracing-validator]\n",
	}})

	exitCode, stdout, stderr := runCAF(t, root, "", "validate")

	if exitCode != 2 || stdout != "" ||
		!strings.Contains(stderr, "E-CAF-6") ||
		!strings.Contains(stderr, "line 1") ||
		!strings.Contains(stderr, "Use configuration version 1") {
		t.Fatalf("got exit %d, stdout %q, stderr %q", exitCode, stdout, stderr)
	}
}

// [itest -> dsn~validation-command~1]
func TestCAFValidateDiscoversTargetProjectFromNestedDirectory(t *testing.T) {
	root := acceptance.WriteFiles(t, project(true, "oft-tracing-validator"))
	nested := filepath.Join(root, "nested", "directory")
	if err := os.MkdirAll(nested, 0o755); err != nil {
		t.Fatal(err)
	}

	exitCode, stdout, stderr := runCAF(t, nested, "", "validate")

	if exitCode != 0 || stderr != "" {
		t.Fatalf("got exit %d and stderr %q, want success", exitCode, stderr)
	}
	var report reportJSON
	if err := json.Unmarshal([]byte(stdout), &report); err != nil {
		t.Fatalf("invalid report JSON %q: %v", stdout, err)
	}
	if report.Status != "pass" || len(report.Results) != 1 || report.Results[0].Code != "CAF-OFT-TRACING-VALID" {
		t.Fatalf("got report %+v, want one passing OFT tracing result", report)
	}
}

func project(validTracing bool, validations ...string) []acceptance.File {
	return append([]acceptance.File{validationentrypoint.Configuration(validations...)}, validationentrypoint.OFTTracing(validTracing)...)
}

func runCAF(t *testing.T, directory, input string, arguments ...string) (int, string, string) {
	t.Helper()
	command := exec.Command(cafBinary, arguments...)
	command.Dir = directory
	command.Stdin = strings.NewReader(input)
	var stdout, stderr bytes.Buffer
	command.Stdout = &stdout
	command.Stderr = &stderr
	err := command.Run()
	exitCode := 0
	if err != nil {
		var exitError *exec.ExitError
		if !errors.As(err, &exitError) {
			t.Fatalf("run caf: %v", err)
		}
		exitCode = exitError.ExitCode()
	}
	return exitCode, stdout.String(), stderr.String()
}
