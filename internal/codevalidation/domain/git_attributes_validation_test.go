package domain

import (
	"encoding/json"
	"testing"
)

// [utest -> req~git-attributes-validation~1]
func TestChangedFileIsProtectedWhenLinguistGeneratedIsSetOrTrue(t *testing.T) {
	for value, protected := range map[string]bool{"set": true, "true": true, "unset": false, "false": false, "unspecified": false, "": false} {
		file := NewChangedFile("ci.yml", map[GitAttribute]string{LinguistGenerated: value})

		if file.Protected() != protected {
			t.Errorf("value %q: got protected %t, want %t", value, file.Protected(), protected)
		}
	}
}

func TestGitAttributesValidationUsesThePublishedResponseFormat(t *testing.T) {
	for want, files := range map[string][]ChangedFile{
		`{"valid":true,"files":[]}`: nil,
		`{"valid":false,"files":["a.yml","b.yml"]}`: {
			NewChangedFile("b.yml", map[GitAttribute]string{LinguistGenerated: "set"}),
			NewChangedFile("README.md", nil),
			NewChangedFile("a.yml", map[GitAttribute]string{LinguistGenerated: "true"}),
		},
	} {
		encoded, err := json.Marshal(NewGitAttributesValidation(files))

		if err != nil || string(encoded) != want {
			t.Errorf("got %s, %v, want %s", encoded, err, want)
		}
	}
}
