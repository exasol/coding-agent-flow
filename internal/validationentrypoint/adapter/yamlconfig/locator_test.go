package yamlconfig

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/exasol/coding-agent-flow/internal/validationentrypoint/domain"
)

func writeConfiguration(t *testing.T, root string) {
	t.Helper()
	if err := os.MkdirAll(root, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, FileName), []byte("version: 1\nvalidators: [oft-tracing-validator]\n"), 0o600); err != nil {
		t.Fatal(err)
	}
}

func mkdir(t *testing.T, path string) string {
	t.Helper()
	if err := os.MkdirAll(path, 0o755); err != nil {
		t.Fatal(err)
	}
	return path
}

func resolved(t *testing.T, path string) string {
	t.Helper()
	result, err := filepath.EvalSymlinks(path)
	if err != nil {
		t.Fatal(err)
	}
	return result
}

// [utest -> dsn~validation-command~1]
func TestLocatorFindsTheNearestConfigurationFromANestedDirectory(t *testing.T) {
	outer := t.TempDir()
	writeConfiguration(t, outer)
	inner := filepath.Join(outer, "project")
	writeConfiguration(t, inner)
	nested := mkdir(t, filepath.Join(inner, "nested", "directory"))

	targetProject, found, err := Locator{}.Locate(domain.NewStartDirectory(nested))

	if err != nil || !found || targetProject.Path() != resolved(t, inner) {
		t.Fatalf("got %q, %t, %v, want %q", targetProject.Path(), found, err, inner)
	}
}

// [utest -> dsn~validation-command~1]
func TestLocatorFindsTheConfigurationFromASymlinkedDirectory(t *testing.T) {
	root := t.TempDir()
	writeConfiguration(t, root)
	nested := mkdir(t, filepath.Join(root, "nested"))
	link := filepath.Join(t.TempDir(), "checkout")
	if err := os.Symlink(nested, link); err != nil {
		t.Skipf("create directory symlink: %v", err)
	}

	targetProject, found, err := Locator{}.Locate(domain.NewStartDirectory(link))

	if err != nil || !found || targetProject.Path() != resolved(t, root) {
		t.Fatalf("got %q, %t, %v, want %q", targetProject.Path(), found, err, root)
	}
}

// TestLocatorReportsAMissingConfiguration stops the search at the project directory, so a .caf.yaml above the
// fixture, like the one in outer or one on the machine that runs the test, stays out of the search.
//
// [utest -> dsn~validation-command~1]
func TestLocatorReportsAMissingConfiguration(t *testing.T) {
	outer := t.TempDir()
	writeConfiguration(t, outer)
	project := resolved(t, mkdir(t, filepath.Join(outer, "project")))

	targetProject, found, err := Locator{boundary: project}.Locate(domain.NewStartDirectory(project))

	if err != nil || found || targetProject.Path() != "" {
		t.Fatalf("got %q, %t, %v, want not found", targetProject.Path(), found, err)
	}
}

// [utest -> dsn~validation-command~1]
// [utest -> req~start-directory-error~1]
func TestLocatorAppliesTheSharedTargetProjectRules(t *testing.T) {
	file := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(file, nil, 0o600); err != nil {
		t.Fatal(err)
	}

	_, found, err := Locator{}.Locate(domain.NewStartDirectory(file))

	if err == nil || found || !strings.Contains(err.Error(), "E-CAF-17") {
		t.Fatalf("got %t, %v, want E-CAF-17", found, err)
	}
}

// [utest -> req~start-directory-error~1]
func TestLocatorReportsOnlyAPermissionProblemOfTheStartDirectoryAsUnreadable(t *testing.T) {
	start := resolved(t, mkdir(t, filepath.Join(t.TempDir(), "project")))
	diskError := errors.New("disk error")
	tests := map[string]struct {
		failingPath string
		failure     error
		wantCode    bool
	}{
		"permission error in the Start Directory": {filepath.Join(start, FileName), fs.ErrPermission, true},
		"other error in the Start Directory":      {filepath.Join(start, FileName), diskError, false},
		"permission error in a parent folder":     {filepath.Join(filepath.Dir(start), FileName), fs.ErrPermission, false},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			lstat := func(path string) (fs.FileInfo, error) {
				if path == test.failingPath {
					return nil, test.failure
				}
				return nil, fs.ErrNotExist
			}

			_, found, err := (Locator{lstat: lstat}).Locate(domain.NewStartDirectory(start))

			if err == nil || found {
				t.Fatalf("got %t, %v, want an error", found, err)
			}
			if strings.Contains(err.Error(), "E-CAF-17") != test.wantCode {
				t.Fatalf("got %v, want E-CAF-17: %t", err, test.wantCode)
			}
			if !test.wantCode && !errors.Is(err, test.failure) {
				t.Fatalf("got %v, want the original error %v", err, test.failure)
			}
		})
	}
}
