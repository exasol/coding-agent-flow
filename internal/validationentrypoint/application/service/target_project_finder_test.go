package service

import (
	"errors"
	"testing"

	"github.com/exasol/coding-agent-flow/internal/global"
	"github.com/exasol/coding-agent-flow/internal/validationentrypoint/domain"
)

type fakeLocator struct {
	targetProject global.TargetProject
	found         bool
	err           error
	start         string
}

func (locator *fakeLocator) Locate(start domain.StartDirectory) (global.TargetProject, bool, error) {
	locator.start = start.Path()
	return locator.targetProject, locator.found, locator.err
}

// [utest -> req~target-project-discovery~2]
func TestTargetProjectFinderReturnsTheLocatedTargetProject(t *testing.T) {
	locator := &fakeLocator{targetProject: global.NewTargetProject("/project"), found: true}

	targetProject, found, err := NewTargetProjectFinder(locator).Find(domain.NewStartDirectory("/project/nested"))

	if err != nil || !found || targetProject.Path() != "/project" || locator.start != "/project/nested" {
		t.Fatalf("got %q, %t, %v from start %q", targetProject.Path(), found, err, locator.start)
	}
}

// [utest -> req~target-project-discovery~2]
func TestTargetProjectFinderReportsAMissingTargetProject(t *testing.T) {
	_, found, err := NewTargetProjectFinder(&fakeLocator{}).Find(domain.NewStartDirectory("/directory"))

	if err != nil || found {
		t.Fatalf("got %t, %v, want not found", found, err)
	}
}

func TestTargetProjectFinderPassesTheLocatorError(t *testing.T) {
	cause := errors.New("unreadable")

	_, found, err := NewTargetProjectFinder(&fakeLocator{err: cause}).Find(domain.NewStartDirectory("/directory"))

	if !errors.Is(err, cause) || found {
		t.Fatalf("got %t, %v, want %v", found, err, cause)
	}
}
