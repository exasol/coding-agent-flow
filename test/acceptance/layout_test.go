package acceptance

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"
)

var (
	scenarioIDPattern          = regexp.MustCompile(`@id:(scn~[^~\s]+~\d+)`)
	atMarkerPattern            = regexp.MustCompile(`\[at -> (scn~[^~\s]+~\d+)\]`)
	scenarioDeclarationPattern = regexp.MustCompile(`^\s*(?:Scenario(?: Outline| Template)?|Example):`)
)

type expectedTestLocation struct {
	path      string
	directory bool
	prefix    string
}

// TestAcceptanceTestsMirrorScenarios checks that each acceptance marker is next to the scenario it proves.
//
//   - Use-case scenarios map to a matching acceptance-test folder.
//   - Domain-class and global scenarios map to a matching test file.
//   - Missing, unknown, and misplaced markers fail with both paths in the message.
//
// [utest -> constr~acceptance-test-layout~1]
func TestAcceptanceTestsMirrorScenarios(t *testing.T) {
	repositoryRoot := filepath.Clean(filepath.Join(mustWorkingDirectory(t), "..", ".."))
	scenarioRoot := filepath.Join(repositoryRoot, "doc", "requirements", "scenarios")
	scenarios, problems, err := collectScenarios(repositoryRoot, scenarioRoot)
	if err != nil {
		t.Fatal(err)
	}
	markers := collectMatches(t, repositoryRoot, "_test.go", atMarkerPattern)

	for scenario, featureFiles := range scenarios {
		if len(featureFiles) != 1 {
			problems = append(problems, fmt.Sprintf("%s: defined in %s", scenario, strings.Join(featureFiles, ", ")))
			continue
		}
		expected, err := expectedAcceptanceTest(repositoryRoot, scenarioRoot, featureFiles[0])
		if err != nil {
			problems = append(problems, fmt.Sprintf("%s: %v", scenario, err))
			continue
		}
		if scenarioPrefix(scenario) != expected.prefix {
			problems = append(problems, fmt.Sprintf("%s: ID prefix does not match %s", scenario, relativePath(repositoryRoot, featureFiles[0])))
		}
		locations := markers[scenario]
		if len(locations) == 0 {
			problems = append(problems, fmt.Sprintf("%s: no [at -> ...] marker, expected in %s", scenario, displayExpectedPath(repositoryRoot, expected)))
		}
		for _, location := range locations {
			if !expected.matches(location) {
				problems = append(problems, fmt.Sprintf("%s: [at -> ...] is in %s, expected in %s", scenario, relativePath(repositoryRoot, location), displayExpectedPath(repositoryRoot, expected)))
			}
		}
	}
	for scenario, locations := range markers {
		if _, found := scenarios[scenario]; !found {
			for _, location := range locations {
				problems = append(problems, fmt.Sprintf("%s: marker in %s has no scenario", scenario, relativePath(repositoryRoot, location)))
			}
		}
	}
	if len(problems) > 0 {
		sort.Strings(problems)
		t.Fatalf("invalid acceptance-test layout:\n%s", strings.Join(problems, "\n"))
	}
}

func collectScenarios(repositoryRoot, scenarioRoot string) (map[string][]string, []string, error) {
	scenarios := make(map[string][]string)
	var problems []string
	err := filepath.WalkDir(scenarioRoot, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil || entry.IsDir() || !strings.HasSuffix(entry.Name(), ".feature") {
			return walkErr
		}
		content, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		var pendingIDs []string
		var docStringDelimiter string
		for index, line := range strings.Split(string(content), "\n") {
			trimmed := strings.TrimSpace(line)
			if delimiter := gherkinDocStringDelimiter(trimmed); delimiter != "" {
				if docStringDelimiter == "" {
					docStringDelimiter = delimiter
				} else if docStringDelimiter == delimiter {
					docStringDelimiter = ""
				}
				continue
			}
			if docStringDelimiter != "" {
				continue
			}
			if strings.HasPrefix(trimmed, "@") {
				for _, match := range scenarioIDPattern.FindAllStringSubmatch(line, -1) {
					pendingIDs = append(pendingIDs, match[1])
				}
				continue
			}
			if scenarioDeclarationPattern.MatchString(line) {
				if len(pendingIDs) != 1 {
					problems = append(problems, fmt.Sprintf("%s:%d: scenario has %d @id:scn tags, want 1", relativePath(repositoryRoot, path), index+1, len(pendingIDs)))
				} else {
					scenarios[pendingIDs[0]] = append(scenarios[pendingIDs[0]], path)
				}
				pendingIDs = nil
				continue
			}
			if trimmed == "" || strings.HasPrefix(trimmed, "#") {
				continue
			}
			for _, id := range pendingIDs {
				problems = append(problems, fmt.Sprintf("%s: %s is not followed by a scenario", relativePath(repositoryRoot, path), id))
			}
			pendingIDs = nil
		}
		for _, id := range pendingIDs {
			problems = append(problems, fmt.Sprintf("%s: %s is not followed by a scenario", relativePath(repositoryRoot, path), id))
		}
		return nil
	})
	return scenarios, problems, err
}

func gherkinDocStringDelimiter(line string) string {
	for _, delimiter := range []string{`"""`, "```"} {
		if strings.HasPrefix(line, delimiter) {
			return delimiter
		}
	}
	return ""
}

func collectMatches(t *testing.T, root, suffix string, pattern *regexp.Regexp) map[string][]string {
	t.Helper()
	matches := make(map[string][]string)
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() {
			if path != root && (entry.Name() == ".git" || entry.Name() == "vendor") {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(entry.Name(), suffix) {
			return nil
		}
		content, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		for _, match := range pattern.FindAllSubmatch(content, -1) {
			matches[string(match[1])] = append(matches[string(match[1])], path)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("scan %s: %v", root, err)
	}
	return matches
}

func expectedAcceptanceTest(repositoryRoot, scenarioRoot, featureFile string) (expectedTestLocation, error) {
	relative, err := filepath.Rel(scenarioRoot, featureFile)
	if err != nil {
		return expectedTestLocation{}, err
	}
	parts := strings.Split(filepath.ToSlash(relative), "/")
	name := strings.TrimSuffix(parts[len(parts)-1], ".feature")
	if parts[0] == "global" && len(parts) == 2 {
		return expectedTestLocation{
			path:   filepath.Join(repositoryRoot, "test", "acceptance", "global", name+"_test.go"),
			prefix: "global-" + strings.ReplaceAll(name, "_", "-"),
		}, nil
	}
	if len(parts) == 3 && parts[1] == "domain" {
		return expectedTestLocation{
			path:   filepath.Join(repositoryRoot, "test", "acceptance", parts[0], "domain", name+"_test.go"),
			prefix: "domain-" + strings.ReplaceAll(name, "_", "-"),
		}, nil
	}
	if name != "scenarios" || len(parts) != 4 {
		return expectedTestLocation{}, fmt.Errorf("unsupported scenario path %s", filepath.ToSlash(relative))
	}
	useCase := parts[len(parts)-2]
	return expectedTestLocation{
		path:      filepath.Join(append([]string{repositoryRoot, "test", "acceptance"}, parts[:len(parts)-1]...)...),
		directory: true,
		prefix:    useCase,
	}, nil
}

func (location expectedTestLocation) matches(actual string) bool {
	if location.directory {
		return filepath.Clean(filepath.Dir(actual)) == filepath.Clean(location.path)
	}
	return filepath.Clean(actual) == filepath.Clean(location.path)
}

func scenarioPrefix(scenario string) string {
	withoutType := strings.TrimPrefix(scenario, "scn~")
	if separator := strings.IndexByte(withoutType, '_'); separator >= 0 {
		return withoutType[:separator]
	}
	return strings.SplitN(withoutType, "~", 2)[0]
}

func displayExpectedPath(repositoryRoot string, expected expectedTestLocation) string {
	path := relativePath(repositoryRoot, expected.path)
	if expected.directory {
		return path + "/"
	}
	return path
}

func relativePath(repositoryRoot, path string) string {
	relative, err := filepath.Rel(repositoryRoot, path)
	if err != nil {
		return filepath.ToSlash(path)
	}
	return filepath.ToSlash(relative)
}

func mustWorkingDirectory(t *testing.T) string {
	t.Helper()
	directory, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	return directory
}

func TestExpectedAcceptanceTest(t *testing.T) {
	repositoryRoot := filepath.FromSlash("/repository")
	scenarioRoot := filepath.Join(repositoryRoot, "doc", "requirements", "scenarios")
	for name, test := range map[string]struct {
		feature   string
		expected  string
		directory bool
		prefix    string
	}{
		"use case": {
			"validation-entry-point/validation-selection/validation-runner/scenarios.feature",
			"test/acceptance/validation-entry-point/validation-selection/validation-runner", true, "validation-runner",
		},
		"domain class": {
			"validation-entry-point/domain/turn_decision.feature",
			"test/acceptance/validation-entry-point/domain/turn_decision_test.go", false, "domain-turn-decision",
		},
		"global class": {
			"global/target_project.feature",
			"test/acceptance/global/target_project_test.go", false, "global-target-project",
		},
	} {
		t.Run(name, func(t *testing.T) {
			actual, err := expectedAcceptanceTest(repositoryRoot, scenarioRoot, filepath.Join(scenarioRoot, filepath.FromSlash(test.feature)))
			if err != nil {
				t.Fatal(err)
			}
			wantPath := filepath.Join(repositoryRoot, filepath.FromSlash(test.expected))
			if actual.path != wantPath || actual.directory != test.directory || actual.prefix != test.prefix {
				t.Errorf("got %+v, want path %s, directory %t, prefix %s", actual, wantPath, test.directory, test.prefix)
			}
		})
	}
}

func TestExpectedAcceptanceTestRejectsExtraUseCasePathSegments(t *testing.T) {
	repositoryRoot := filepath.FromSlash("/repository")
	scenarioRoot := filepath.Join(repositoryRoot, "doc", "requirements", "scenarios")
	feature := filepath.Join(scenarioRoot, filepath.FromSlash("validation-entry-point/extra/validation-selection/validation-runner/scenarios.feature"))

	if _, err := expectedAcceptanceTest(repositoryRoot, scenarioRoot, feature); err == nil {
		t.Fatal("expected the extra scenario path segment to be rejected")
	}
}

func TestScenarioPatternsAcceptNamesWithMultipleUnderscores(t *testing.T) {
	scenario := "scn~validation-runner_case_with_details~1"
	for name, test := range map[string]struct {
		pattern *regexp.Regexp
		text    string
	}{
		"scenario ID": {scenarioIDPattern, "@id:" + scenario},
		"AT marker":   {atMarkerPattern, "[at -> " + scenario + "]"},
	} {
		t.Run(name, func(t *testing.T) {
			match := test.pattern.FindStringSubmatch(test.text)
			if len(match) != 2 || match[1] != scenario {
				t.Errorf("got %v, want %s", match, scenario)
			}
		})
	}
}

func TestCollectScenariosRejectsAScenarioWithoutAnID(t *testing.T) {
	repositoryRoot := t.TempDir()
	scenarioRoot := filepath.Join(repositoryRoot, "doc", "requirements", "scenarios")
	if err := os.MkdirAll(scenarioRoot, 0o700); err != nil {
		t.Fatal(err)
	}
	feature := "Feature: Example\n  Scenario: Missing ID\n    Given a precondition\n"
	if err := os.WriteFile(filepath.Join(scenarioRoot, "example.feature"), []byte(feature), 0o600); err != nil {
		t.Fatal(err)
	}

	_, problems, err := collectScenarios(repositoryRoot, scenarioRoot)
	if err != nil {
		t.Fatal(err)
	}
	if len(problems) != 1 || !strings.Contains(problems[0], "example.feature:2") {
		t.Fatalf("got %v, want one problem for example.feature:2", problems)
	}
}

func TestCollectScenariosIgnoresScenarioIDReferencesInSteps(t *testing.T) {
	repositoryRoot := t.TempDir()
	scenarioRoot := filepath.Join(repositoryRoot, "doc", "requirements", "scenarios")
	if err := os.MkdirAll(scenarioRoot, 0o700); err != nil {
		t.Fatal(err)
	}
	feature := "Feature: Example\n  @id:scn~example~1\n  Scenario: Example\n    Given text mentioning @id:scn~reference~1\n"
	if err := os.WriteFile(filepath.Join(scenarioRoot, "example.feature"), []byte(feature), 0o600); err != nil {
		t.Fatal(err)
	}

	scenarios, problems, err := collectScenarios(repositoryRoot, scenarioRoot)
	if err != nil {
		t.Fatal(err)
	}
	if len(problems) != 0 {
		t.Fatalf("got problems %v, want none", problems)
	}
	if len(scenarios) != 1 || len(scenarios["scn~example~1"]) != 1 {
		t.Fatalf("got scenarios %v, want only scn~example~1", scenarios)
	}
}

func TestCollectScenariosRecognizesExampleAlias(t *testing.T) {
	repositoryRoot := t.TempDir()
	scenarioRoot := filepath.Join(repositoryRoot, "doc", "requirements", "scenarios")
	if err := os.MkdirAll(scenarioRoot, 0o700); err != nil {
		t.Fatal(err)
	}
	feature := "Feature: Example\n  @id:scn~example~1\n  Example: Alias\n    Given a precondition\n"
	if err := os.WriteFile(filepath.Join(scenarioRoot, "example.feature"), []byte(feature), 0o600); err != nil {
		t.Fatal(err)
	}

	scenarios, problems, err := collectScenarios(repositoryRoot, scenarioRoot)
	if err != nil {
		t.Fatal(err)
	}
	if len(problems) != 0 || len(scenarios["scn~example~1"]) != 1 {
		t.Fatalf("got scenarios %v and problems %v, want one example scenario", scenarios, problems)
	}
}

func TestCollectScenariosIgnoresGherkinDocStringContent(t *testing.T) {
	for name, delimiter := range map[string]string{"quotation marks": `"""`, "backticks": "```"} {
		t.Run(name, func(t *testing.T) {
			repositoryRoot := t.TempDir()
			scenarioRoot := filepath.Join(repositoryRoot, "doc", "requirements", "scenarios")
			if err := os.MkdirAll(scenarioRoot, 0o700); err != nil {
				t.Fatal(err)
			}
			feature := fmt.Sprintf("Feature: Example\n  @id:scn~example~1\n  Scenario: Example\n    Given a document:\n      %s\n      @id:scn~reference~1\n      Scenario: Embedded text\n      %s\n", delimiter, delimiter)
			if err := os.WriteFile(filepath.Join(scenarioRoot, "example.feature"), []byte(feature), 0o600); err != nil {
				t.Fatal(err)
			}

			scenarios, problems, err := collectScenarios(repositoryRoot, scenarioRoot)
			if err != nil {
				t.Fatal(err)
			}
			if len(problems) != 0 || len(scenarios) != 1 || len(scenarios["scn~example~1"]) != 1 {
				t.Fatalf("got scenarios %v and problems %v, want only scn~example~1", scenarios, problems)
			}
		})
	}
}
