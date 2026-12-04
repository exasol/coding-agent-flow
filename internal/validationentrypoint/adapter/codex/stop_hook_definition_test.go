package codex

import "testing"

// [utest -> dsn~codex-stop-hook-definition~1]
func TestStopHookDefinitionRunsCAFValidation(t *testing.T) {
	const expected = `{
                "hooks": {
                        "Stop": [
                                {
                                        "hooks": [
                                                {
                                                        "type": "command",
                                                        "command": "caf validate --agent codex"
                                                }
                                        ]
                                }
                        ]
                }
    }`

	assertJSONEqual(t, "Codex Stop Hook definition", expected, string(StopHookDefinition()))

}
