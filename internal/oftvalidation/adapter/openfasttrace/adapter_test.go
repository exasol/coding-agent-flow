package openfasttrace

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/exasol/coding-agent-flow/internal/global"
	"github.com/exasol/coding-agent-flow/internal/oftvalidation/domain"
)

func TestWithDiagnosticsAddsStderr(t *testing.T) {
	cause := errors.New("read OFT trace: EOF")

	err := withDiagnostics(cause, "  Error: Invalid or corrupt jarfile\n")

	if !errors.Is(err, cause) || err.Error() != "read OFT trace: EOF: Error: Invalid or corrupt jarfile" {
		t.Fatalf("got %v", err)
	}
}

func TestWithDiagnosticsKeepsErrorWithoutStderr(t *testing.T) {
	cause := errors.New("read OFT trace: EOF")

	if err := withDiagnostics(cause, " \n"); err != cause {
		t.Fatalf("got %v, want %v", err, cause)
	}
}

func TestTraceReportsAnUnreadableJar(t *testing.T) {
	jar := filepath.Join(t.TempDir(), "openfasttrace.jar")
	if err := os.WriteFile(jar, []byte("no JAR content"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv(jarEnvironmentVariable, jar)

	_, err := NewAdapter().Trace(context.Background(), global.NewTargetProject(t.TempDir()))

	if err == nil || !strings.Contains(err.Error(), jarEnvironmentVariable) || !strings.Contains(err.Error(), "help: exit status 1: ") {
		t.Fatalf("expected the failed version check of the JAR with the Java diagnostics, got %v", err)
	}
}

const validReport = `<specdocument><specobjects doctype="feat"><specobject><id>f</id><version>1</version></specobject></specobjects></specdocument>`

// fakeJavaScript puts a java shell script with the body first on the PATH. The script answers "java -jar <jar> help"
// with the supported version. It also configures OPENFASTTRACE_JAR with an empty file, so the adapter finds a JAR.
func fakeJavaScript(t *testing.T, body string) {
	t.Helper()
	directory := t.TempDir()
	help := fmt.Sprintf("if [ \"$3\" = help ]; then echo 'OpenFastTrace %s'; exit 0; fi\n", openFastTraceVersion)
	if err := os.WriteFile(filepath.Join(directory, "java"), []byte("#!/bin/sh\n"+help+body+"\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	jar := filepath.Join(directory, "openfasttrace.jar")
	if err := os.WriteFile(jar, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", directory+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv(jarEnvironmentVariable, jar)
}

// fakeJava puts a java script first on the PATH that prints the report, writes diagnostics, and exits with exitCode.
func fakeJava(t *testing.T, report string, exitCode int) {
	t.Helper()
	fakeJavaScript(t, fmt.Sprintf("cat <<'REPORT'\n%s\nREPORT\necho 'diagnostics' >&2\nexit %d", report, exitCode))
}

func trace(t *testing.T, ctx context.Context) (domain.OFTValidation, error) {
	t.Helper()
	return NewAdapter().Trace(ctx, global.NewTargetProject(t.TempDir()))
}

// [utest -> dsn~openfasttrace-command~1]
func TestTraceMapsTheOFTExitCodes(t *testing.T) {
	for exitCode, valid := range map[int]bool{0: true, 1: false} {
		fakeJava(t, validReport, exitCode)

		validation, err := trace(t, context.Background())

		if err != nil || validation.Valid() != valid {
			t.Errorf("exit code %d: got valid %t, %v; want valid %t", exitCode, validation.Valid(), err, valid)
		}
	}
}

// [utest -> dsn~openfasttrace-command~1]
func TestTraceReportsACommandLineErrorAndUnexpectedExitCodes(t *testing.T) {
	for exitCode, want := range map[int]string{2: "command-line error", 3: "unexpected exit code 3", 127: "unexpected exit code 127"} {
		fakeJava(t, validReport, exitCode)

		_, err := trace(t, context.Background())

		if err == nil || !strings.Contains(err.Error(), want) || strings.Contains(err.Error(), "diagnostics") {
			t.Errorf("exit code %d: expected an error with %q without the diagnostics, got %v", exitCode, want, err)
		}
	}
}

// [utest -> dsn~openfasttrace-command~1]
func TestTraceReturnsTheCancellation(t *testing.T) {
	fakeJavaScript(t, "exec sleep 30")
	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()
	started := time.Now()

	_, err := trace(t, ctx)

	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("expected the cancellation, got %v", err)
	}
	if elapsed := time.Since(started); elapsed > 5*time.Second {
		t.Fatalf("expected the trace to stop at once, took %s", elapsed)
	}
}

// Regression: output with another root element and exit code 0 is a tool failure, not an empty valid result.
func TestTraceRefusesUnexpectedOutputWithExitCodeZero(t *testing.T) {
	fakeJava(t, "<html><body>OpenFastTrace</body></html>", 0)

	_, err := trace(t, context.Background())

	if err == nil || !strings.Contains(err.Error(), "read OFT trace") || !strings.Contains(err.Error(), "specdocument") {
		t.Fatalf("expected an unreadable ASpec report, got %v", err)
	}
}

// Exit code 1 without a readable ASpec report is a tool failure, not tracing with defects.
// [utest -> dsn~openfasttrace-command~1]
func TestTraceRefusesExitCodeOneWithoutReport(t *testing.T) {
	fakeJavaScript(t, "echo 'Error: Invalid or corrupt jarfile' >&2\nexit 1")

	_, err := trace(t, context.Background())

	if err == nil || !strings.Contains(err.Error(), "read OFT trace: the report is empty") {
		t.Fatalf("expected a tool failure for the empty report, got %v", err)
	}
}

// Regression: a report larger than maximumReportSize stops OpenFastTrace and is a tool failure.
func TestTraceStopsATooLargeReport(t *testing.T) {
	fakeJavaScript(t, fmt.Sprintf("head -c %d /dev/zero\nexit 0", maximumReportSize+1))

	_, err := trace(t, context.Background())

	if err == nil || !strings.Contains(err.Error(), fmt.Sprintf("exceeds %d bytes", maximumReportSize)) {
		t.Fatalf("expected the report limit error, got %v", err)
	}
}

// fakeSecret is Target Project content that the error messages keep out.
const fakeSecret = "ghp_FakeSecret0123456789"

// [utest -> req~target-project-error-messages~1]
// [utest -> dsn~openfasttrace-diagnosis~1]
func TestTraceKeepsTargetProjectContentOutOfTheError(t *testing.T) {
	root := t.TempDir()
	diagnostics := fmt.Sprintf(`Exception in thread "main" org.itsallcode.openfasttrace.api.importer.ImporterException: Error processing line %s:3 '// %s': Error parsing version number from specification item ID: "req~%s~99999999999999999999"`,
		filepath.Join(resolved(t, root), "doc", "a.go"), fakeSecret, fakeSecret)
	fakeJavaScript(t, fmt.Sprintf("cat >&2 <<'DIAGNOSTICS'\n%s\nDIAGNOSTICS\nexit 1", diagnostics))

	validation, err := NewAdapter().Trace(context.Background(), global.NewTargetProject(root))

	if err == nil || !strings.Contains(err.Error(), "doc/a.go line 3: invalid revision in an OFT Specification Item ID") {
		t.Fatalf("expected the file, the line, and the kind of problem, got %v", err)
	}
	response, jsonErr := json.Marshal(validation)
	if jsonErr != nil {
		t.Fatal(jsonErr)
	}
	for form, text := range map[string]string{"error": err.Error(), "printed error": fmt.Sprintf("%+v", err), "JSON response": string(response), "printed response": fmt.Sprintf("%+v", validation)} {
		if strings.Contains(text, "ghp_") {
			t.Errorf("%s holds Target Project content: %s", form, text)
		}
	}
}

func resolved(t *testing.T, path string) string {
	t.Helper()
	result, err := filepath.EvalSymlinks(path)
	if err != nil {
		t.Fatal(err)
	}
	return result
}

// [utest -> req~target-project-path~1]
func TestTraceRunsOpenFastTraceOnTheDirectoryBehindASymbolicLink(t *testing.T) {
	root := t.TempDir()
	link := filepath.Join(t.TempDir(), "link")
	if err := os.Symlink(root, link); err != nil {
		t.Fatal(err)
	}
	arguments := filepath.Join(t.TempDir(), "arguments")
	fakeJavaScript(t, fmt.Sprintf("echo \"$6\" > %s\ncat <<'REPORT'\n%s\nREPORT", arguments, validReport))

	if _, err := NewAdapter().Trace(context.Background(), global.NewTargetProject(link)); err != nil {
		t.Fatal(err)
	}
	passed, err := os.ReadFile(arguments)
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.TrimSpace(string(passed)); got != resolved(t, root) {
		t.Fatalf("expected OpenFastTrace to read %s, got %s", resolved(t, root), got)
	}
}

// OpenFastTrace exits with code 0 and an empty report for a missing input path, so a missing Target Project path or a
// regular file as Target Project path is an error, not valid tracing.
func TestTraceRefusesATargetProjectPathThatIsNoDirectory(t *testing.T) {
	file := filepath.Join(t.TempDir(), "project.md")
	if err := os.WriteFile(file, []byte("# Not a directory\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	for name, test := range map[string]struct {
		path string
		want string
	}{
		"missing path":      {filepath.Join(t.TempDir(), "missing"), "is missing"},
		"regular file path": {file, "is no directory"},
	} {
		fakeJava(t, "<specdocument></specdocument>", 0)

		validation, err := NewAdapter().Trace(context.Background(), global.NewTargetProject(test.path))

		if err == nil || !strings.Contains(err.Error(), "Target Project") || !strings.Contains(err.Error(), test.want) {
			t.Errorf("%s: expected an error with %q, got valid %t, %v", name, test.want, validation.Valid(), err)
		}
	}
}
