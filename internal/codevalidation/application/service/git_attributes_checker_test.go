package service

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"github.com/exasol/coding-agent-flow/internal/codevalidation/domain"
	"github.com/exasol/coding-agent-flow/internal/global"
)

// fakeChangedFileFinder returns fixed changed files and records the requested git attributes.
type fakeChangedFileFinder struct {
	files      []domain.ChangedFile
	err        error
	attributes *[]domain.GitAttribute
}

func (finder fakeChangedFileFinder) ChangedFiles(_ context.Context, _ global.TargetProject, attributes []domain.GitAttribute) ([]domain.ChangedFile, error) {
	*finder.attributes = attributes
	return finder.files, finder.err
}

// [utest -> req~git-attributes-validation~1]
func TestGitAttributesCheckerReadsTheProtectedGitAttributes(t *testing.T) {
	var attributes []domain.GitAttribute
	finder := fakeChangedFileFinder{files: []domain.ChangedFile{domain.NewChangedFile("ci.yml", map[domain.GitAttribute]string{domain.LinguistGenerated: "set"})}, attributes: &attributes}

	validation, err := NewGitAttributesChecker(finder).Check(context.Background(), global.NewTargetProject("project"))

	if err != nil || validation.Valid() || !reflect.DeepEqual(validation.Files(), []string{"ci.yml"}) {
		t.Fatalf("got %+v, %v", validation, err)
	}
	if !reflect.DeepEqual(attributes, domain.ProtectedGitAttributes()) {
		t.Fatalf("requested %v, want %v", attributes, domain.ProtectedGitAttributes())
	}
}

func TestGitAttributesCheckerReturnsTheFinderError(t *testing.T) {
	var attributes []domain.GitAttribute
	cause := errors.New("git failed")

	if _, err := NewGitAttributesChecker(fakeChangedFileFinder{err: cause, attributes: &attributes}).Check(context.Background(), global.NewTargetProject("project")); !errors.Is(err, cause) {
		t.Fatalf("expected %v, got %v", cause, err)
	}
}
