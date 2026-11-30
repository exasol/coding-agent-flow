package domain

import "testing"

func mustParse(t *testing.T, text string) OFTSpecificationItemID {
	t.Helper()
	id, err := ParseOFTSpecificationItemID(text)
	if err != nil {
		t.Fatal(err)
	}
	return id
}

func TestParseOFTSpecificationItemIDReadsTypeNameAndRevision(t *testing.T) {
	id := mustParse(t, "req~oft-validation~2")

	if id.Type() != "req" || id.String() != "req~oft-validation~2" {
		t.Fatalf("got type %s, text %s", id.Type(), id)
	}
}

func TestParseOFTSpecificationItemIDRefusesMalformedIDs(t *testing.T) {
	for _, text := range []string{"", "req~name", "req~name~one", "~name~1", "req~~1", "req~name~-1", "req~a~b~1"} {
		if _, err := ParseOFTSpecificationItemID(text); err == nil {
			t.Errorf("expected %q to be refused", text)
		}
	}
}
