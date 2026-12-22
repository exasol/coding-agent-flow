package codex

import (
	"bytes"
	"encoding/json"
	"testing"
)

// assertJSONEqual compares JSON values independently of object-key order and formatting.
func assertJSONEqual(t *testing.T, name, want, got string) {
	t.Helper()
	var wantValue, gotValue any
	if err := json.Unmarshal([]byte(want), &wantValue); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal([]byte(got), &gotValue); err != nil {
		t.Fatalf("%s: invalid JSON %q: %v", name, got, err)
	}
	wantBytes, _ := json.Marshal(wantValue)
	gotBytes, _ := json.Marshal(gotValue)
	if !bytes.Equal(wantBytes, gotBytes) {
		t.Errorf("%s: got %s, want %s", name, gotBytes, wantBytes)
	}
}
