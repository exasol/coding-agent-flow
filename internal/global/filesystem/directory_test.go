package filesystem

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/exasol/coding-agent-flow/internal/global"
)

// [utest -> req~target-project-directory~1]
// [utest -> dsn~filesystem-directory~1]
func TestResolveDirectoryReturnsTheDirectoryBehindASymbolicLink(t *testing.T) {
	directory := t.TempDir()
	link := filepath.Join(t.TempDir(), "link")
	if err := os.Symlink(directory, link); err != nil {
		t.Fatal(err)
	}
	want, err := filepath.EvalSymlinks(directory)
	if err != nil {
		t.Fatal(err)
	}

	resolved, err := ResolveDirectory(global.NewTargetProject(link))

	if err != nil || resolved != want {
		t.Fatalf("got %q, %v; want %q", resolved, err, want)
	}
}

func TestResolveDirectoryReturnsAnAbsolutePath(t *testing.T) {
	t.Chdir(t.TempDir())
	if err := os.Mkdir("project", 0o755); err != nil {
		t.Fatal(err)
	}

	resolved, err := ResolveDirectory(global.NewTargetProject("project"))

	if err != nil || !filepath.IsAbs(resolved) {
		t.Fatalf("expected an absolute path, got %q, %v", resolved, err)
	}
}

// [utest -> req~target-project-path-error~1]
// [utest -> dsn~filesystem-directory~1]
func TestResolveDirectoryRefusesAPathThatIsNoDirectory(t *testing.T) {
	file := filepath.Join(t.TempDir(), "project.md")
	if err := os.WriteFile(file, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	linkToFile := filepath.Join(t.TempDir(), "link")
	if err := os.Symlink(file, linkToFile); err != nil {
		t.Fatal(err)
	}
	for name, test := range map[string]struct{ path, want string }{
		"missing path":      {filepath.Join(t.TempDir(), "missing"), "is missing"},
		"regular file":      {file, "is no directory"},
		"link to a file":    {linkToFile, "is no directory"},
		"path below a file": {filepath.Join(file, "project"), "is unreadable"},
		"empty path":        {"", "is empty"},
	} {
		_, err := ResolveDirectory(global.NewTargetProject(test.path))

		if err == nil || !strings.Contains(err.Error(), "E-CAF-13") || !strings.Contains(err.Error(), "Target Project Path") || !strings.Contains(err.Error(), test.want) {
			t.Errorf("%s: expected E-CAF-13 with %q, got %v", name, test.want, err)
		}
	}
}
