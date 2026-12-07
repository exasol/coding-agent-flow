package domain

import (
	"encoding/json"
	"slices"
)

// GitAttribute is the name of a git attribute, such as linguist-generated.
type GitAttribute string

// LinguistGenerated marks a file that a tool generates, such as a workflow that PK generates.
const LinguistGenerated GitAttribute = "linguist-generated"

// ProtectedGitAttributes returns the git attributes that forbid manual changes of a file.
func ProtectedGitAttributes() []GitAttribute {
	return []GitAttribute{LinguistGenerated}
}

// ChangedFile is a file that the current branch changes, with the values of its protected git attributes as git
// reports them, such as set, unset, unspecified, or true.
type ChangedFile struct {
	path       string
	attributes map[GitAttribute]string
}

func NewChangedFile(path string, attributes map[GitAttribute]string) ChangedFile {
	copied := make(map[GitAttribute]string, len(attributes))
	for attribute, value := range attributes {
		copied[attribute] = value
	}
	return ChangedFile{path: path, attributes: copied}
}

func (file ChangedFile) Path() string {
	return file.path
}

// Protected reports whether a protected git attribute of the file is set, or set to true.
func (file ChangedFile) Protected() bool {
	return slices.ContainsFunc(ProtectedGitAttributes(), func(attribute GitAttribute) bool {
		value := file.attributes[attribute]
		return value == "set" || value == "true"
	})
}

// GitAttributesValidation is the result of the Git Attributes Checker. It is valid when the current branch changes no
// file with a protected git attribute.
type GitAttributesValidation struct {
	files []string
}

// NewGitAttributesValidation creates a GitAttributesValidation with the changed files that have a protected git
// attribute, sorted by path.
func NewGitAttributesValidation(changedFiles []ChangedFile) GitAttributesValidation {
	// [impl -> req~git-attributes-validation~1]
	files := []string{}
	for _, file := range changedFiles {
		if file.Protected() {
			files = append(files, file.path)
		}
	}
	slices.Sort(files)
	return GitAttributesValidation{files: slices.Compact(files)}
}

func (validation GitAttributesValidation) Valid() bool {
	return len(validation.files) == 0
}

// Files lists the changed files with a protected git attribute.
func (validation GitAttributesValidation) Files() []string {
	return slices.Clone(validation.files)
}

// gitAttributesValidationResponse is the JSON form of GitAttributesValidation.
type gitAttributesValidationResponse struct {
	Valid bool     `json:"valid"`
	Files []string `json:"files"`
}

// MarshalJSON writes the fields valid and files.
func (validation GitAttributesValidation) MarshalJSON() ([]byte, error) {
	files := validation.Files()
	if files == nil {
		files = []string{}
	}
	return json.Marshal(gitAttributesValidationResponse{Valid: validation.Valid(), Files: files})
}
