// Package gitattributeschecker implements the Validator git-attributes-checker with the Git Attributes Checker use case of the Code Validation domain.
package gitattributeschecker

import (
	"context"
	"strings"

	codedomain "github.com/exasol/coding-agent-flow/internal/codevalidation/domain"
	"github.com/exasol/coding-agent-flow/internal/global"
	"github.com/exasol/coding-agent-flow/internal/validationentrypoint/application/port"
	"github.com/exasol/coding-agent-flow/internal/validationentrypoint/domain"
)

// Name is the Validation Name of this Validator.
const Name = "git-attributes-checker"

// Codes of the results of this Validator.
const (
	ValidCode   = "CAF-GIT-ATTRIBUTES-VALID"
	InvalidCode = "CAF-GIT-ATTRIBUTES-INVALID"
)

// gitAttributesChecker is the Git Attributes Checker use case of the Code Validation domain.
type gitAttributesChecker interface {
	Check(ctx context.Context, targetProject global.TargetProject) (codedomain.GitAttributesValidation, error)
}

// Validator translates the GitAttributesValidation of the Git Attributes Checker into a Validation Result.
type Validator struct {
	checker gitAttributesChecker
}

var _ port.Validator = Validator{}

// NewValidator creates a Validator that runs the given Git Attributes Checker.
func NewValidator(checker gitAttributesChecker) Validator {
	return Validator{checker: checker}
}

func (Validator) Name() string {
	return Name
}

// Validate passes when the current branch changes no file with a protected git attribute, and reports a finding with
// the files otherwise. A checker error keeps its error code, which the Validation Runner reports.
func (validator Validator) Validate(ctx context.Context, targetProject global.TargetProject) (domain.ValidationResult, error) {
	// [impl -> req~git-attributes-validation~1]
	validation, err := validator.checker.Check(ctx, targetProject)
	if err != nil {
		return domain.ValidationResult{}, err
	}
	if !validation.Valid() {
		return domain.NewValidationResult(Name, domain.Finding, InvalidCode,
			"The branch changes generated files: "+strings.Join(validation.Files(), ", ")+". Change their source, such as the PK or PTB configuration, and regenerate them."), nil
	}
	return domain.NewValidationResult(Name, domain.Pass, ValidCode, "The branch leaves the generated files unchanged."), nil
}
