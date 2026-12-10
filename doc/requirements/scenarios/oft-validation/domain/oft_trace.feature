Feature: OFT Trace
  The OFT Trace translates the OFT Result into the OFT Validation.

  @id:scn~domain-oft-trace_validation-from-oft-result~1
  # Covers: req~oft-tracing-validation~2
  # Needs: at
  Scenario Outline: Take the verdict of OFT as the OFT Validation
    Given an OFT Trace with the OFT Result `<oft result>`
    When the OFT Validation is derived
    Then the OFT Validation has valid `<valid>`

    Examples:
      | oft result | valid |
      | success    | true  |
      | failure    | false |
