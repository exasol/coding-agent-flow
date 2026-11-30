Feature: Git Attributes Checker
  Report changed files with a protected git attribute.

  @id:scn~git-attributes-checker_unchanged~1
  # Covers: req~git-attributes-validation~1
  # Needs: at
  Scenario: Pass when the branch leaves the files with linguist-generated unchanged
    Given a target project path with a git repository whose `.gitattributes` sets `linguist-generated` for `ci.yml`
    And the current branch changes `README.md`
    When the caller checks the git attributes of the target project path
    Then the response has valid `true`

  @id:scn~git-attributes-checker_changed~1
  # Covers: req~git-attributes-validation~1
  # Needs: at
  Scenario Outline: Report a changed file with linguist-generated
    Given a target project path with a git repository whose `.gitattributes` sets `linguist-generated` for `ci.yml`
    And <change>
    When the caller checks the git attributes of the target project path
    Then the response has valid `false` and lists the files `[ci.yml]`

    Examples:
      | change                                          |
      | a commit on the current branch changes `ci.yml` |
      | an uncommitted change to `ci.yml`               |
