package port

import (
	"context"

	"github.com/exasol/coding-agent-flow/internal/codevalidation/domain"
	"github.com/exasol/coding-agent-flow/internal/global"
)

// ChangedFileFinder returns the files that the current branch of a Target Project changes, with the values of the
// given git attributes.
type ChangedFileFinder interface {
	ChangedFiles(ctx context.Context, targetProject global.TargetProject, attributes []domain.GitAttribute) ([]domain.ChangedFile, error)
}
