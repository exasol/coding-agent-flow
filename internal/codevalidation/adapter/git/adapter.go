// Package git implements ChangedFileFinder with the git command line.
package git

import (
	"bytes"
	"context"
	"errors"
	"os/exec"
	"strings"

	exaerror "github.com/exasol/error-reporting-go"

	"github.com/exasol/coding-agent-flow/internal/codevalidation/application/port"
	"github.com/exasol/coding-agent-flow/internal/codevalidation/domain"
	"github.com/exasol/coding-agent-flow/internal/global"
)

// defaultBranches lists the references that CAF tries, in order, as the default branch: the default branch of the
// remote origin, then the local branches main and master.
var defaultBranches = []string{"origin/HEAD", "main", "master"}

// safeOptions keep the configuration of the Target Project from running commands: fsmonitor and external diff tools
// would otherwise run programs that the repository configures.
var safeOptions = []string{"-c", "core.fsmonitor=false", "-c", "diff.external="}

type Adapter struct{}

var _ port.ChangedFileFinder = Adapter{}

func NewAdapter() Adapter {
	return Adapter{}
}

// ChangedFiles returns the files below the Target Project Path that the current branch changes compared with the
// default branch, including uncommitted changes and new files, with the values of the git attributes.
func (Adapter) ChangedFiles(ctx context.Context, targetProject global.TargetProject, attributes []domain.GitAttribute) ([]domain.ChangedFile, error) {
	// [impl -> req~git-attributes-validation~1]
	// [impl -> dsn~git-attributes-checker~1]
	repository := repository{ctx: ctx, path: targetProject.Path()}
	if _, err := repository.run("rev-parse", "--is-inside-work-tree"); err != nil {
		if ctxErr := ctx.Err(); ctxErr != nil {
			return nil, ctxErr
		}
		return nil, exaerror.New("E-CAF-13").
			Message("The Target Project Path {{path}} is no git work tree: {{error|uq}}.").
			Parameter("path", targetProject.Path()).
			Parameter("error", err).
			Mitigation("Run the Git Attributes Checker in a git repository.")
	}
	base, err := repository.mergeBase()
	if err != nil {
		return nil, err
	}
	changed, err := repository.run("diff", "--name-only", "--no-ext-diff", "--no-textconv", "--relative", "-z", base)
	if err != nil {
		return nil, commandError(err)
	}
	untracked, err := repository.run("ls-files", "--others", "--exclude-standard", "-z")
	if err != nil {
		return nil, commandError(err)
	}
	paths := append(split(changed), split(untracked)...)
	if len(paths) == 0 {
		return nil, nil
	}
	return repository.changedFiles(paths, attributes)
}

// repository runs git commands in the Target Project.
type repository struct {
	ctx  context.Context
	path string
}

// mergeBase returns the commit where the current branch leaves the default branch.
func (repository repository) mergeBase() (string, error) {
	for _, branch := range defaultBranches {
		if _, err := repository.run("rev-parse", "--verify", "--quiet", branch+"^{commit}"); err != nil {
			continue
		}
		base, err := repository.run("merge-base", "HEAD", branch)
		if err != nil {
			return "", commandError(err)
		}
		return strings.TrimSpace(string(base)), nil
	}
	return "", exaerror.New("E-CAF-14").
		Message("The git repository of the Target Project has no default branch: none of {{branches}} exists.").
		Parameter("branches", strings.Join(defaultBranches, ", ")).
		Mitigation("Set origin/HEAD with 'git remote set-head origin --auto', or create the branch main.")
}

// changedFiles reads the values of the git attributes for the paths.
func (repository repository) changedFiles(paths []string, attributes []domain.GitAttribute) ([]domain.ChangedFile, error) {
	arguments := []string{"check-attr", "-z", "--stdin"}
	for _, attribute := range attributes {
		arguments = append(arguments, string(attribute))
	}
	output, err := repository.runWithInput(strings.Join(paths, "\x00")+"\x00", arguments...)
	if err != nil {
		return nil, commandError(err)
	}
	values := make(map[string]map[domain.GitAttribute]string, len(paths))
	fields := split(output)
	for index := 0; index+2 < len(fields); index += 3 {
		path, attribute, value := fields[index], domain.GitAttribute(fields[index+1]), fields[index+2]
		if values[path] == nil {
			values[path] = map[domain.GitAttribute]string{}
		}
		values[path][attribute] = value
	}
	files := make([]domain.ChangedFile, 0, len(paths))
	for _, path := range paths {
		files = append(files, domain.NewChangedFile(path, values[path]))
	}
	return files, nil
}

func (repository repository) run(arguments ...string) ([]byte, error) {
	return repository.runWithInput("", arguments...)
}

// runWithInput runs git in the Target Project and returns its output, or an error with the git diagnostics.
func (repository repository) runWithInput(input string, arguments ...string) ([]byte, error) {
	command := exec.CommandContext(repository.ctx, "git", append(append([]string{"-C", repository.path}, safeOptions...), arguments...)...)
	command.Stdin = strings.NewReader(input)
	var stdout, stderr bytes.Buffer
	command.Stdout, command.Stderr = &stdout, &stderr
	if err := command.Run(); err != nil {
		if ctxErr := repository.ctx.Err(); ctxErr != nil {
			return nil, ctxErr
		}
		if message := strings.TrimSpace(stderr.String()); message != "" {
			return nil, errors.Join(err, errors.New(message))
		}
		return nil, err
	}
	return stdout.Bytes(), nil
}

func commandError(err error) error {
	if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		return err
	}
	return exaerror.New("E-CAF-15").
		Message("Failed to read the changed files with git: {{error|uq}}.").
		Parameter("error", err).
		Mitigation("Ensure that git runs on this machine and that the current branch has a commit.")
}

// split returns the NUL-separated fields of git output.
func split(output []byte) []string {
	var fields []string
	for _, field := range strings.Split(string(output), "\x00") {
		if field != "" {
			fields = append(fields, field)
		}
	}
	return fields
}
