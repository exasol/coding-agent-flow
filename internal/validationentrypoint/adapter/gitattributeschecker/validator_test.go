package gitattributeschecker

import (
	"context"
	"errors"
	"strings"
	"testing"

	codedomain "github.com/exasol/coding-agent-flow/internal/codevalidation/domain"
	"github.com/exasol/coding-agent-flow/internal/global"
	"github.com/exasol/coding-agent-flow/internal/validationentrypoint/domain"
)

// fakeChecker returns a fixed GitAttributesValidation.
type fakeChecker struct {
	validation codedomain.GitAttributesValidation
	err        error
}

func (checker fakeChecker) Check(context.Context, global.TargetProject) (codedomain.GitAttributesValidation, error) {
	return checker.validation, checker.err
}

// [utest -> req~git-attributes-validation~1]
func TestValidatePassesWithoutChangedGeneratedFilesAndReportsThemOtherwise(t *testing.T) {
	generated := codedomain.NewGitAttributesValidation([]codedomain.ChangedFile{
		codedomain.NewChangedFile("ci.yml", map[codedomain.GitAttribute]string{codedomain.LinguistGenerated: "set"}),
	})
	for name, test := range map[string]struct {
		validation codedomain.GitAttributesValidation
		status     domain.ValidationStatus
		code       string
	}{
		"unchanged": {codedomain.NewGitAttributesValidation(nil), domain.Pass, ValidCode},
		"changed":   {generated, domain.Finding, InvalidCode},
	} {
		result, err := NewValidator(fakeChecker{validation: test.validation}).Validate(context.Background(), global.NewTargetProject("project"))

		if err != nil || result.Validation() != Name || result.Status() != test.status || result.Code() != test.code {
			t.Errorf("%s: got %+v, %v", name, result, err)
		}
	}
	result, _ := NewValidator(fakeChecker{validation: generated}).Validate(context.Background(), global.NewTargetProject("project"))
	if !strings.Contains(result.Message(), "ci.yml") {
		t.Errorf("the message %q lacks the file", result.Message())
	}
}

func TestValidateReturnsTheCheckerError(t *testing.T) {
	cause := errors.New("E-CAF-13: no git work tree")

	if _, err := NewValidator(fakeChecker{err: cause}).Validate(context.Background(), global.NewTargetProject("project")); !errors.Is(err, cause) {
		t.Fatalf("expected %v, got %v", cause, err)
	}
}
