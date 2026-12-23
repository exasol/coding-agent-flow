Feature: Agent Turn Validator
  Validate the Target Project when a coding agent is about to end its turn.

  @id:scn~agent-turn-validator_end-turn~1
  # Covers: req~agent-turn-validation~2
  # Needs: at
  Scenario: End the turn when validation passes
    Given a target project path whose `.caf.yaml` selects `oft-tracing-validator`
    And the OFT tracing of the target project is `valid`
    When the agent stops with a Stop Event without Continuation Active
    Then the TurnDecision response has action `end_turn`

  @id:scn~agent-turn-validator_continue-turn~1
  # Covers: req~agent-turn-validation~2
  # Needs: at
  Scenario Outline: Continue the turn when validation finds a problem or fails
    Given a target project path whose `.caf.yaml` selects `<validation>`
    And the OFT tracing of the target project is `<tracing>`
    When the agent stops with a Stop Event without Continuation Active
    Then the TurnDecision response has action `continue_turn`
    And the reason contains `<reason>`

    Examples:
      | validation            | tracing | reason                  |
      | oft-tracing-validator | invalid | CAF-OFT-TRACING-INVALID |
      | unknown-check         | valid   | CAF-UNKNOWN-VALIDATOR   |

  @id:scn~agent-turn-validator_continue-turn-on-error~1
  # Covers: req~agent-turn-validation~2
  # Needs: at
  Scenario Outline: Continue the turn with the error code when validation fails
    Given a Stop Event whose working directory is <working directory>
    When the agent stops with this Stop Event without Continuation Active
    Then the TurnDecision response has action `continue_turn`
    And the reason contains `<code>`

    Examples:
      | working directory                                 | code     |
      | a target project path with an invalid `.caf.yaml` | E-CAF-6  |
      | missing                                           | E-CAF-14 |

  @id:scn~agent-turn-validator_no-target-project~1
  # Covers: req~agent-turn-validation~2
  # Needs: at
  Scenario: End the turn without reason when no Target Project exists
    Given a Stop Event whose working directory has no `.caf.yaml` up to the filesystem root
    When the agent stops with this Stop Event without Continuation Active
    Then the TurnDecision response has action `end_turn` without reason

  @id:scn~agent-turn-validator_interrupted~1
  # Covers: req~agent-turn-validation~2
  # Needs: at
  Scenario: End the turn without reason when CAF is interrupted
    Given a target project path whose `.caf.yaml` selects `oft-tracing-validator`
    And the OFT tracing of the target project is `invalid`
    When CAF receives `SIGTERM` before it reads the Stop Event without Continuation Active
    Then the TurnDecision response has action `end_turn` without reason

  @id:scn~agent-turn-validator_invalid-stop-event~1
  # Covers: req~agent-turn-validation~2
  # Needs: at
  Scenario: End the turn with the error code when the Stop Event is invalid
    Given a Stop Event that is no JSON object
    When the agent stops with this Stop Event
    Then the TurnDecision response has action `end_turn`
    And the reason contains `E-CAF-15`
