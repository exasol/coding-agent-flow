Feature: Codex Stop Hook Installer
  Install the versioned CAF Stop Hook in a selected Codex configuration.

  @id:scn~codex-stop-hook-installer_user-scope~1
  # Covers: req~codex-stop-hook-installation~1
  # Needs: at
  Scenario: Install the Stop Hook in the user configuration by default
    Given the `caf` command is available on `PATH`
    And the user Codex configuration does not exist
    When the caller installs the Codex Stop Hook without selecting a scope
    Then the user Codex configuration contains the versioned CAF Stop Hook

  @id:scn~codex-stop-hook-installer_project-scope~1
  # Covers: req~codex-stop-hook-installation~1
  # Needs: at
  Scenario: Install the Stop Hook in the project configuration
    Given the `caf` command is available on `PATH`
    And the Target Project is discovered
    And the project Codex configuration does not exist
    When the caller installs the Codex Stop Hook with scope `project`
    Then the project Codex configuration contains the versioned CAF Stop Hook

  @id:scn~codex-stop-hook-installer_preserve-configuration~1
  # Covers: req~codex-stop-hook-installation~1
  # Needs: at
  Scenario: Preserve existing settings and hooks
    Given the selected Codex configuration contains existing settings and hooks
    And the `caf` command is available on `PATH`
    When the caller installs the Codex Stop Hook
    Then the existing settings and hooks remain unchanged
    And the selected Codex configuration contains the versioned CAF Stop Hook

  @id:scn~codex-stop-hook-installer_idempotent~1
  # Covers: req~codex-stop-hook-installation~1
  # Needs: at
  Scenario: Avoid duplicate Stop Hook handlers
    Given the selected Codex configuration already contains the versioned CAF Stop Hook
    And the `caf` command is available on `PATH`
    When the caller installs the Codex Stop Hook again
    Then the selected Codex configuration contains one CAF Stop Hook command handler

  @id:scn~codex-stop-hook-installer_caf-unavailable~1
  # Covers: req~codex-stop-hook-installation~1
  # Needs: at
  Scenario: Keep the configuration unchanged when CAF is unavailable
    Given the `caf` command is unavailable on `PATH`
    And the selected Codex configuration contains existing settings
    When the caller installs the Codex Stop Hook
    Then installation returns an error
    And the selected Codex configuration remains unchanged
