Feature: OFT Tracing Defect Reporter
  Report the source location and coverage of OFT Specification Items and the tracing defects.

  @id:scn~oft-tracing-defect-reporter_source-location~1
  # Covers: req~oft-tracing-defect-reporting~1
  # Needs: at
  Scenario: Report the source location and coverage of each OFT Specification Item
    Given a target project path containing `features.md` with the OFT Feature `feat~located-fixture-feature~1` that needs an OFT Requirement
    And `requirements.md` with the OFT Requirement `req~located-fixture-requirement~1` that covers `feat~located-fixture-feature~1`
    When the caller validates OFT tracing for the target project path
    Then the OFT Validation response reports `feat~located-fixture-feature~1` in `features.md` at line `4` with covered OFT Artifact Types `[req]`
    And it reports `req~located-fixture-requirement~1` in `requirements.md` at line `4`

  @id:scn~oft-tracing-defect-reporter_uncovered-item~1
  # Covers: req~oft-tracing-defect-reporting~1
  # Needs: at
  Scenario: Report an uncovered OFT Specification Item
    Given a target project path containing `features.md` with the OFT Feature `feat~uncovered-fixture-feature~1` that needs an OFT Requirement
    And `feat~uncovered-fixture-feature~1` stays uncovered
    When the caller validates OFT tracing for the target project path
    Then the OFT Validation response has valid `false`
    And it reports the OFT Tracing Defect `uncovered` for `feat~uncovered-fixture-feature~1` in `features.md` at line `4` with uncovered OFT Artifact Types `[req]`

  @id:scn~oft-tracing-defect-reporter_link-defect~1
  # Covers: req~oft-tracing-defect-reporting~1
  # Needs: at
  Scenario Outline: Report a coverage link defect
    Given a target project path containing `features.md` with the OFT Feature `<feature>` that needs an OFT Requirement
    And `<covering file>` with `<covering item>` that covers `<covers>`
    When the caller validates OFT tracing for the target project path
    Then the OFT Validation response has valid `false`
    And it reports the OFT Tracing Defect `<kind>` for `<covering item>` in `<covering file>` at line `<line>` with target `<target>`

    Examples:
      | feature                         | covering file   | covering item                                      | covers                          | kind     | target                          | line |
      | feat~needed-fixture-feature~1   | requirements.md | req~orphaned-fixture-requirement~1                 | feat~other-fixture-feature~1    | orphaned | feat~other-fixture-feature~1    | 4    |
      | feat~revised-fixture-feature~2  | requirements.md | req~outdated-fixture-requirement~1                 | feat~revised-fixture-feature~1  | outdated | feat~revised-fixture-feature~2  | 4    |
      | feat~revised-fixture-feature~1  | requirements.md | req~predated-fixture-requirement~1                 | feat~revised-fixture-feature~2  | predated | feat~revised-fixture-feature~1  | 4    |
      | feat~unwanted-fixture-feature~1 | impl.go         | impl tag `[impl->feat~unwanted-fixture-feature~1]` | feat~unwanted-fixture-feature~1 | unwanted | feat~unwanted-fixture-feature~1 | 1    |
