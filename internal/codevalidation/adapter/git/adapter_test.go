package git

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/exasol/coding-agent-flow/internal/codevalidation/domain"
	"github.com/exasol/coding-agent-flow/internal/global"
)

// gitIn runs git in the directory with a fixed identity and fails the test on an error.
func gitIn(t *testing.T, directory string, arguments ...string) {
	t.Helper()
	command := exec.Command("git", append([]string{"-C", directory, "-c", "user.name=CAF", "-c", "user.email=caf@example.com", "-c", "commit.gpgsign=false"}, arguments...)...)
	if output, err := command.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v: %s", arguments, err, output)
	}
}

func write(t *testing.T, directory, path, content string) {
	t.Helper()
	file := filepath.Join(directory, filepath.FromSlash(path))
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

// newRepository creates a repository whose branch has one commit with .gitattributes and the files.
func newRepository(t *testing.T, branch string, files ...string) string {
	t.Helper()
	directory := t.TempDir()
	gitIn(t, directory, "init", "--quiet", "--initial-branch", branch)
	write(t, directory, ".gitattributes", "ci.yml linguist-generated\n")
	for _, file := range files {
		write(t, directory, file, "base\n")
	}
	gitIn(t, directory, "add", ".")
	gitIn(t, directory, "commit", "--quiet", "-m", "base")
	return directory
}

func changedFiles(t *testing.T, directory string) ([]domain.ChangedFile, error) {
	t.Helper()
	return NewAdapter().ChangedFiles(context.Background(), global.NewTargetProject(directory), domain.ProtectedGitAttributes())
}

// [utest -> dsn~git-attributes-checker~1]
func TestChangedFilesReportsCommittedUncommittedAndNewFilesWithTheirAttributes(t *testing.T) {
	directory := newRepository(t, "main", "ci.yml", "README.md", "doc/guide.md")
	gitIn(t, directory, "switch", "--quiet", "-c", "feature")
	write(t, directory, "README.md", "committed\n")
	gitIn(t, directory, "commit", "--quiet", "-am", "change")
	write(t, directory, "ci.yml", "uncommitted\n")
	write(t, directory, "new.md", "new\n")

	files, err := changedFiles(t, directory)

	if err != nil {
		t.Fatal(err)
	}
	want := []domain.ChangedFile{
		domain.NewChangedFile("README.md", map[domain.GitAttribute]string{domain.LinguistGenerated: "unspecified"}),
		domain.NewChangedFile("ci.yml", map[domain.GitAttribute]string{domain.LinguistGenerated: "set"}),
		domain.NewChangedFile("new.md", map[domain.GitAttribute]string{domain.LinguistGenerated: "unspecified"}),
	}
	if !reflect.DeepEqual(files, want) {
		t.Fatalf("got %+v, want %+v", files, want)
	}
}

// [utest -> dsn~git-attributes-checker~1]
func TestChangedFilesReportsPathsRelativeToATargetProjectBelowTheRepositoryRoot(t *testing.T) {
	directory := newRepository(t, "main", "project/ci.yml", "other/ci.yml")
	write(t, directory, "project/ci.yml", "changed\n")
	write(t, directory, "other/ci.yml", "changed\n")

	files, err := changedFiles(t, filepath.Join(directory, "project"))

	if err != nil || len(files) != 1 || files[0].Path() != "ci.yml" {
		t.Fatalf("got %+v, %v", files, err)
	}
}

// [utest -> dsn~git-attributes-checker~1]
func TestChangedFilesPrefersTheDefaultBranchOfOrigin(t *testing.T) {
	directory := newRepository(t, "trunk", "ci.yml")
	gitIn(t, directory, "update-ref", "refs/remotes/origin/trunk", "HEAD")
	gitIn(t, directory, "symbolic-ref", "refs/remotes/origin/HEAD", "refs/remotes/origin/trunk")
	write(t, directory, "ci.yml", "changed\n")

	files, err := changedFiles(t, directory)

	if err != nil || len(files) != 1 || files[0].Path() != "ci.yml" {
		t.Fatalf("got %+v, %v", files, err)
	}
}

func TestChangedFilesRefusesADirectoryOutsideAGitWorkTree(t *testing.T) {
	if _, err := changedFiles(t, t.TempDir()); err == nil || !strings.Contains(err.Error(), "E-CAF-13") {
		t.Fatalf("expected E-CAF-13, got %v", err)
	}
}

func TestChangedFilesRefusesARepositoryWithoutDefaultBranch(t *testing.T) {
	directory := newRepository(t, "trunk", "ci.yml")

	if _, err := changedFiles(t, directory); err == nil || !strings.Contains(err.Error(), "E-CAF-14") {
		t.Fatalf("expected E-CAF-14, got %v", err)
	}
}

// [utest -> dsn~git-attributes-checker~1]
func TestChangedFilesIgnoresTheFsmonitorOfTheTargetProject(t *testing.T) {
	directory := newRepository(t, "main", "ci.yml")
	marker := filepath.Join(t.TempDir(), "fsmonitor-ran")
	script := filepath.Join(t.TempDir(), "fsmonitor.sh")
	if err := os.WriteFile(script, []byte("#!/bin/sh\ntouch "+marker+"\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	gitIn(t, directory, "config", "core.fsmonitor", script)
	write(t, directory, "ci.yml", "changed\n")

	if _, err := changedFiles(t, directory); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(marker); err == nil {
		t.Fatal("the fsmonitor of the Target Project ran")
	}
}

func TestChangedFilesReturnsTheCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	if _, err := NewAdapter().ChangedFiles(ctx, global.NewTargetProject(t.TempDir()), domain.ProtectedGitAttributes()); err != context.Canceled {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
}
