package codex

import (
	"bytes"
	"encoding/json"
	"errors"
	"path/filepath"
	"runtime"
	"strings"
)

const stopHookCommand = "caf validate --agent codex"

// encodeConfigurationJSON writes readable JSON without HTML-escaping command characters.
func encodeConfigurationJSON(value any, indent string) ([]byte, error) {
	var buffer bytes.Buffer
	encoder := json.NewEncoder(&buffer)
	encoder.SetEscapeHTML(false)
	encoder.SetIndent("", indent)
	if err := encoder.Encode(value); err != nil {
		return nil, err
	}
	return bytes.TrimSuffix(buffer.Bytes(), []byte("\n")), nil
}

// mergeStopHookConfiguration adds the CAF Stop Hook to a Codex configuration.
//
//   - The existing configuration must be a valid JSON object.
//   - Existing settings and hook handlers remain preserved.
//   - CAF adds its Stop Hook only when no Stop handler directly invokes CAF validation for Codex.
//   - The changed result is false when CAF is already installed.
//   - Invalid configuration returns an error without producing replacement content.
//
// [impl -> dsn~codex-stop-hook-installation~1]
func mergeStopHookConfiguration(existing []byte) ([]byte, bool, error) {
	var configuration map[string]json.RawMessage
	if err := json.Unmarshal(existing, &configuration); err != nil {
		return nil, false, err
	}
	if configuration == nil {
		return nil, false, errors.New("Codex configuration must be a JSON object")
	}
	var hooks map[string]json.RawMessage
	if rawHooks, exists := configuration["hooks"]; exists {
		if err := json.Unmarshal(rawHooks, &hooks); err != nil {
			return nil, false, err
		}
		if hooks == nil {
			return nil, false, errors.New("Codex hooks must be a JSON object")
		}
	} else {
		hooks = make(map[string]json.RawMessage)
	}
	var definition map[string]json.RawMessage
	if err := json.Unmarshal(StopHookDefinition(), &definition); err != nil {
		return nil, false, err
	}

	var definitionHooks map[string]json.RawMessage
	if err := json.Unmarshal(definition["hooks"], &definitionHooks); err != nil {
		return nil, false, err
	}
	var stopHookGroups []json.RawMessage
	if rawStopHooks, exists := hooks["Stop"]; exists {
		if err := json.Unmarshal(rawStopHooks, &stopHookGroups); err != nil {
			return nil, false, err
		}
		if stopHookGroups == nil {
			return nil, false, errors.New("Codex Stop hooks must be a JSON array")
		}
	}
	alreadyInstalled, err := containsCommandHandler(stopHookGroups)
	if err != nil {
		return nil, false, err
	}
	if alreadyInstalled {
		return existing, false, nil
	}

	var cafStopHookGroups []json.RawMessage
	if err := json.Unmarshal(definitionHooks["Stop"], &cafStopHookGroups); err != nil {
		return nil, false, err
	}

	stopHookGroups = append(stopHookGroups, cafStopHookGroups...)

	encodedStopHooks, err := encodeConfigurationJSON(stopHookGroups, "")
	if err != nil {
		return nil, false, err
	}
	hooks["Stop"] = encodedStopHooks

	encodedHooks, err := encodeConfigurationJSON(hooks, "")
	if err != nil {
		return nil, false, err
	}

	configuration["hooks"] = encodedHooks

	merged, err := encodeConfigurationJSON(configuration, "  ")
	if err != nil {
		return nil, false, err
	}
	return merged, true, nil
}

// containsCommandHandler checks whether one of the hook groups already invokes CAF validation for Codex.
//
//   - A Stop entry contains groups.
//   - Each group contains individual hook handlers.
//   - CAF recognizes path-qualified executables and both supported agent flag forms.
//   - Unknown JSON fields remain preserved because this function only inspects each group.
//   - Invalid JSON structures return an error instead of being silently replaced.
func containsCommandHandler(groups []json.RawMessage) (bool, error) {
	for _, rawGroup := range groups {
		var group struct {
			Hooks []struct {
				Type    string `json:"type"`
				Command string `json:"command"`
			} `json:"hooks"`
		}
		if err := json.Unmarshal(rawGroup, &group); err != nil {
			return false, err
		}
		for _, handler := range group.Hooks {
			if handler.Type == "command" && invokesCAFValidation(handler.Command) {
				return true, nil
			}
		}
	}
	return false, nil
}

func invokesCAFValidation(command string) bool {
	fields := strings.Fields(command)
	if len(fields) < 2 {
		return false
	}

	executable := strings.Trim(fields[0], `"'`)
	executableName := filepath.Base(executable)
	isCAF := executableName == "caf" || runtime.GOOS == "windows" && strings.EqualFold(executableName, "caf.exe")
	if !isCAF || fields[1] != "validate" {
		return false
	}

	agent := ""
	for index := 2; index < len(fields); index++ {
		switch {
		case fields[index] == "--":
			return false
		case strings.HasPrefix(fields[index], "--agent="):
			agent = strings.Trim(strings.TrimPrefix(fields[index], "--agent="), `"'`)
		case fields[index] == "--agent":
			agent = ""
			if index+1 < len(fields) && fields[index+1] != "--" {
				index++
				agent = strings.Trim(fields[index], `"'`)
			}
		}
	}
	return agent == "codex"
}
