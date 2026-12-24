Feature: OFT Validation
  The OFT Validation is the response of the OFT Tracing Validator.

  @id:scn~domain-oft-validation_response~1
  # Covers: req~oft-tracing-validation~2
  # Needs: at
  Scenario Outline: Write the OFT Validation response without OFT Specification Items
    Given an OFT Validation with valid `<valid>`
    When the OFT Validation response is written
    Then the OFT Validation response is `<response>`

    Examples:
      | valid | response        |
      | true  | {"valid":true}  |
      | false | {"valid":false} |
