package gitattributeschecker

import (
	"fmt"
	"os/exec"
	"slices"
	"testing"

	codingagentflow "github.com/exasol/coding-agent-flow"
	"github.com/exasol/coding-agent-flow/test/acceptance"
)

// baseFiles are the files on the default branch main: ci.yml has the git attribute linguist-generated.
var baseFiles = []acceptance.File{
	{Path: ".gitattributes", Content: "ci.yml linguist-generated\n"},
	{Path: "ci.yml", Content: "name: CI\n"},
	{Path: "README.md", Content: "# Project\n"},
}

// change is a change of the current branch: a committed or an uncommitted new content of a file.
type change struct {
	file      acceptance.File
	committed bool
}

// gitIn runs git in the directory with a fixed identity.
func gitIn(t *testing.T, directory string, arguments ...string) {
	t.Helper()
	command := exec.Command("git", append([]string{"-C", directory, "-c", "user.name=CAF", "-c", "user.email=caf@example.com", "-c", "commit.gpgsign=false"}, arguments...)...)
	if output, err := command.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v: %s", arguments, err, output)
	}
}

// repositoryWith creates a git repository with the files on main and the change on the current branch feature.
func repositoryWith(changed change) func(*testing.T, []acceptance.File) codingagentflow.TargetProject {
	return func(t *testing.T, files []acceptance.File) codingagentflow.TargetProject {
		targetProject := acceptance.TargetProject(t, files)
		directory := targetProject.Path()
		gitIn(t, directory, "init", "--quiet", "--initial-branch", "main")
		gitIn(t, directory, "add", ".")
		gitIn(t, directory, "commit", "--quiet", "-m", "base")
		gitIn(t, directory, "switch", "--quiet", "-c", "feature")
		acceptance.WriteFilesTo(t, directory, []acceptance.File{changed.file})
		if changed.committed {
			gitIn(t, directory, "commit", "--quiet", "-am", "change")
		}
		return targetProject
	}
}

func check(t *testing.T, changed change, then func(codingagentflow.GitAttributesValidation) error) {
	t.Helper()
	acceptance.Run(t, baseFiles, repositoryWith(changed), codingagentflow.NewGitAttributesChecker().Check, then)
}

func expectResponse(valid bool, files ...string) func(codingagentflow.GitAttributesValidation) error {
	return func(response codingagentflow.GitAttributesValidation) error {
		if err := acceptance.Expect("valid", valid, response.Valid()); err != nil {
			return err
		}
		if !slices.Equal(response.Files(), files) {
			return fmt.Errorf("files: got %v, want %v", response.Files(), files)
		}
		return nil
	}
}

// [at -> scn~git-attributes-checker_unchanged~1]
func TestGitAttributesChecker_unchanged(t *testing.T) {
	check(t, change{acceptance.File{Path: "README.md", Content: "# Changed\n"}, true}, expectResponse(true))
}

// [at -> scn~git-attributes-checker_changed~1]
func TestGitAttributesChecker_changed(t *testing.T) {
	for _, committed := range []bool{true, false} {
		check(t, change{acceptance.File{Path: "ci.yml", Content: "name: Changed\n"}, committed}, expectResponse(false, "ci.yml"))
	}
}
