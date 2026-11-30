Feature: OFT Trace
  The OFT Trace decides from the OFT Specification Items and their OFT Coverage whether tracing is valid.

  @id:scn~domain-oft-trace_valid-when-each-need-is-covered~1
  # Covers: req~oft-tracing-validation~2
  # Needs: at
  Scenario Outline: Return valid when each needed OFT Artifact Type has a covering OFT Specification Item
    Given an OFT Trace with <items>
    When the OFT Validation is derived
    Then the OFT Validation has valid `true`

    Examples:
      | items                                                                                                                |
      | `feat~f~1` without needs                                                                                             |
      | `feat~f~1` that needs `req`, and `req~r~1` that covers `feat~f~1`                                                    |
      | `feat~f~1` that needs `req`, `req~r~1` that covers `feat~f~1` and needs `impl`, and `impl~i~1` that covers `req~r~1` |

  @id:scn~domain-oft-trace_invalid-when-a-need-is-uncovered~1
  # Covers: req~oft-tracing-validation~2
  # Needs: at
  Scenario Outline: Return invalid when a needed OFT Artifact Type has no covering OFT Specification Item
    Given an OFT Trace with <items>
    When the OFT Validation is derived
    Then the OFT Validation has valid `false`

    Examples:
      | items                                                                              |
      | `feat~f~1` that needs `req`                                                        |
      | `feat~f~1` that needs `req`, and `req~r~1` that covers `feat~f~1` and needs `impl` |

  @id:scn~domain-oft-trace_invalid-when-a-link-misses-its-target~1
  # Covers: req~oft-tracing-validation~2
  # Needs: at
  Scenario Outline: Return invalid when a coverage link reaches no OFT Specification Item in the same revision
    Given an OFT Trace with <items>
    When the OFT Validation is derived
    Then the OFT Validation has valid `false`

    Examples:
      | items                                                             |
      | `req~r~1` that covers `feat~missing~1`                            |
      | `feat~f~2` that needs `req`, and `req~r~1` that covers `feat~f~1` |
      | `feat~f~1` that needs `req`, and `req~r~1` that covers `feat~f~2` |

  @id:scn~domain-oft-trace_invalid-on-unwanted-coverage~1
  # Covers: req~oft-tracing-validation~2
  # Needs: at
  Scenario: Return invalid when an OFT Specification Item covers one that doesn't need its OFT Artifact Type
    Given an OFT Trace with `feat~f~1` that needs `req`, `req~r~1` that covers `feat~f~1`, and `impl~i~1` that covers `feat~f~1`
    When the OFT Validation is derived
    Then the OFT Validation has valid `false`

  @id:scn~domain-oft-trace_invalid-on-duplicate-id~1
  # Covers: req~oft-tracing-validation~2
  # Needs: at
  Scenario: Return invalid when an OFT Specification Item ID appears twice
    Given an OFT Trace with `feat~f~1` that needs `req` twice, and `req~r~1` that covers `feat~f~1`
    When the OFT Validation is derived
    Then the OFT Validation has valid `false`
