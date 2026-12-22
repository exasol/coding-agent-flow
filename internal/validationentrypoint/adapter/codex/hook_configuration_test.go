package codex

import (
	"bytes"
	"encoding/json"
	"testing"
)

// TestMergeStopHookConfigurationAddsHookToEmptyConfiguration checks that CAF adds the Stop Hook to an empty configuration.
//
//   - The existing configuration is an empty JSON object.
//   - CAF adds its complete Stop Hook definition.
//   - The result reports that the configuration changed.
//
// [utest -> dsn~codex-stop-hook-installation~1]
func TestMergeStopHookConfigurationAddsHookToEmptyConfiguration(t *testing.T) {
	merged, changed, err := mergeStopHookConfiguration([]byte(`{}`))

	if err != nil {
		t.Fatal(err)
	}
	if !changed {
		t.Fatal("expected the configuration to change")
	}
	assertJSONEqual(t, "merged configuration", string(StopHookDefinition()), string(merged))
}

// TestMergeStopHookConfigurationPreservesExistingSettingsAndHooks checks that CAF keeps unrelated configuration values.
//
//   - The existing configuration contains a setting and a PreToolUse hook.
//   - CAF keeps both existing values unchanged.
//   - CAF adds its Stop Hook beside the existing hook.
//
// [utest -> dsn~codex-stop-hook-installation~1]
func TestMergeStopHookConfigurationPreservesExistingSettingsAndHooks(t *testing.T) {
	existing := []byte(`{"theme":"dark","hooks":{"PreToolUse":[{"hooks":[{"type":"command","command":"existing-check"}]}]}}`)
	expected := `{"theme":"dark","hooks":{"PreToolUse":[{"hooks":[{"type":"command","command":"existing-check"}]}],"Stop":[{"hooks":[{"type":"command","command":"caf validate --agent codex"}]}]}}`

	merged, changed, err := mergeStopHookConfiguration(existing)

	if err != nil {
		t.Fatal(err)
	}
	if !changed {
		t.Fatal("expected the configuration to change")
	}
	assertJSONEqual(t, "merged configuration", expected, string(merged))
}

// TestMergeStopHookConfigurationPreservesCommandCharacters checks readable command encoding.
//
//   - The existing configuration contains a shell command with &&.
//   - CAF adds its Stop Hook.
//   - The existing command remains written with literal && characters.
//   - JSON HTML escaping does not rewrite the command.
//
// [utest -> dsn~codex-stop-hook-installation~1]
func TestMergeStopHookConfigurationPreservesCommandCharacters(t *testing.T) {
	existing := []byte(`{
		"hooks": {
			"PreToolUse": [
				{
					"hooks": [
						{
							"type": "command",
							"command": "first && second"
						}
					]
				}
			]
		}
	}`)

	merged, changed, err := mergeStopHookConfiguration(existing)

	if err != nil {
		t.Fatal(err)
	}
	if !changed {
		t.Fatal("expected the configuration to change")
	}
	if !bytes.Contains(merged, []byte(`first && second`)) {
		t.Fatalf("existing command was rewritten: %s", merged)
	}
	if bytes.Contains(merged, []byte(`\u0026`)) {
		t.Fatalf("existing command was HTML-escaped: %s", merged)
	}
}

// TestMergeStopHookConfigurationPreservesExistingStopHandlers checks that CAF adds its handler without replacing other Stop handlers.
//
//   - The existing configuration already contains another Stop handler.
//   - CAF keeps the existing Stop handler unchanged.
//   - CAF appends its own Stop Hook group.
//
// [utest -> dsn~codex-stop-hook-installation~1]
func TestMergeStopHookConfigurationPreservesExistingStopHandlers(t *testing.T) {
	existing := []byte(`{"hooks":{"Stop":[{"hooks":[{"type":"command","command":"existing-stop"}]}]}}`)
	expected := `{"hooks":{"Stop":[{"hooks":[{"type":"command","command":"existing-stop"}]},{"hooks":[{"type":"command","command":"caf validate --agent codex"}]}]}}`

	merged, changed, err := mergeStopHookConfiguration(existing)

	if err != nil {
		t.Fatal(err)
	}
	if !changed {
		t.Fatal("expected the configuration to change")
	}
	assertJSONEqual(t, "merged configuration", expected, string(merged))
}

// TestMergeStopHookConfigurationDoesNotDuplicateCAFStopHandler checks that repeated installation keeps one CAF Stop handler.
//
//   - The existing configuration already contains the CAF Stop command.
//   - CAF returns the configuration without adding another handler.
//   - The result reports that the configuration did not change.
//
// [utest -> dsn~codex-stop-hook-installation~1]
func TestMergeStopHookConfigurationDoesNotDuplicateCAFStopHandler(t *testing.T) {
	existing := StopHookDefinition()

	merged, changed, err := mergeStopHookConfiguration(existing)

	if err != nil {
		t.Fatal(err)
	}
	if changed {
		t.Fatal("expected the configuration to remain unchanged")
	}
	assertJSONEqual(t, "unchanged configuration", string(existing), string(merged))
}

// TestMergeStopHookConfigurationRecognizesEquivalentCAFCommands checks command forms that already invoke CAF validation.
//
//   - The existing command may use a path-qualified CAF executable.
//   - The Codex agent flag may use either supported syntax.
//   - Installation does not add a duplicate CAF handler.
//
// [utest -> dsn~codex-stop-hook-installation~1]
func TestMergeStopHookConfigurationRecognizesEquivalentCAFCommands(t *testing.T) {
	for _, command := range []string{
		"/usr/local/bin/caf validate --agent codex",
		"caf validate --agent=codex",
		`"/usr/local/bin/caf" validate --agent "codex"`,
	} {
		t.Run(command, func(t *testing.T) {
			encodedCommand, err := json.Marshal(command)
			if err != nil {
				t.Fatal(err)
			}
			existing := []byte(`{"hooks":{"Stop":[{"hooks":[{"type":"command","command":` + string(encodedCommand) + `}]}]}}`)

			merged, changed, err := mergeStopHookConfiguration(existing)

			if err != nil {
				t.Fatal(err)
			}
			if changed {
				t.Fatalf("added a duplicate CAF handler beside %q", command)
			}
			if !bytes.Equal(merged, existing) {
				t.Fatalf("existing configuration changed:\ngot:  %s\nwant: %s", merged, existing)
			}
		})
	}
}

// TestMergeStopHookConfigurationRejectsInvalidConfiguration checks that CAF does not replace malformed configuration.
//
//   - The root configuration must be a JSON object.
//   - The hooks value must be a JSON object.
//   - The Stop value must be a JSON array.
//   - Invalid input returns an error without producing changed content.
//
// [utest -> dsn~codex-stop-hook-installation~1]
func TestMergeStopHookConfigurationRejectsInvalidConfiguration(t *testing.T) {
	tests := map[string][]byte{
		"invalid JSON":      []byte(`{`),
		"root is an array":  []byte(`[]`),
		"hooks is an array": []byte(`{"hooks":[]}`),
		"Stop is an object": []byte(`{"hooks":{"Stop":{}}}`),
	}

	for name, input := range tests {
		t.Run(name, func(t *testing.T) {
			merged, changed, err := mergeStopHookConfiguration(input)

			if err == nil {
				t.Fatal("expected an error")
			}
			if changed {
				t.Fatal("expected the configuration to remain unchanged")
			}
			if merged != nil {
				t.Fatalf("expected no merged configuration, got %s", merged)
			}
		})
	}
}
