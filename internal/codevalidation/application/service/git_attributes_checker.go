package service

import (
	"context"

	"github.com/exasol/coding-agent-flow/internal/codevalidation/application/port"
	"github.com/exasol/coding-agent-flow/internal/codevalidation/domain"
	"github.com/exasol/coding-agent-flow/internal/global"
)

type GitAttributesChecker struct {
	finder port.ChangedFileFinder
}

func NewGitAttributesChecker(finder port.ChangedFileFinder) GitAttributesChecker {
	return GitAttributesChecker{finder: finder}
}

// Check reports the changed files of the Target Project that have a protected git attribute.
func (checker GitAttributesChecker) Check(ctx context.Context, targetProject global.TargetProject) (domain.GitAttributesValidation, error) {
	// [impl -> req~git-attributes-validation~1]
	changedFiles, err := checker.finder.ChangedFiles(ctx, targetProject, domain.ProtectedGitAttributes())
	if err != nil {
		return domain.GitAttributesValidation{}, err
	}
	return domain.NewGitAttributesValidation(changedFiles), nil
}
