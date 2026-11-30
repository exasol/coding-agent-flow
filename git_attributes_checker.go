package codingagentflow

import (
	"github.com/exasol/coding-agent-flow/internal/codevalidation/adapter/git"
	"github.com/exasol/coding-agent-flow/internal/codevalidation/application/service"
	"github.com/exasol/coding-agent-flow/internal/codevalidation/domain"
)

// GitAttributesValidation is the result of the Git Attributes Checker. It lists the changed files with a protected git
// attribute, such as linguist-generated.
type GitAttributesValidation = domain.GitAttributesValidation

// GitAttributesChecker reports the files that the current branch of a Target Project changes and that have a
// protected git attribute.
type GitAttributesChecker = service.GitAttributesChecker

// NewGitAttributesChecker creates a GitAttributesChecker that uses git.
func NewGitAttributesChecker() GitAttributesChecker {
	return service.NewGitAttributesChecker(git.NewAdapter())
}
