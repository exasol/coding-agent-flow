Feature: Validation Command Target Project Discovery
  Determine the Target Project from where the caller starts CAF.

  @id:scn~validation-command_discovers-target-project~1
  # Covers: req~target-project-discovery~1
  # Needs: at
  Scenario: Discover a Target Project from a nested directory
    Given a target project whose `.caf.yaml` selects `[oft-tracing-validator]`
    And the OFT tracing of the target project is `valid`
    And the caller starts CAF in a directory below the target project root
    When the caller runs `caf validate`
    Then the ValidationReport response lists the results `[oft-tracing-validator: pass]`
