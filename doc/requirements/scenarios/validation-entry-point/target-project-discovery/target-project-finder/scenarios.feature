Feature: Target Project Finder
  Find the Target Project from the directory where the CAF Caller starts CAF.

  @id:scn~target-project-finder_discovers-target-project~1
  # Covers: req~target-project-discovery~2
  # Needs: at
  Scenario: Find the Target Project from a nested directory
    Given a directory with `.caf.yaml` in `[.]`
    And the caller starts CAF in `nested/directory`
    When the caller finds the Target Project
    Then the Target Project Finder response is the directory `.`

  @id:scn~target-project-finder_nearest-target-project~1
  # Covers: req~target-project-discovery~2
  # Needs: at
  Scenario: Find the nearest Target Project
    Given a directory with `.caf.yaml` in `[., project]`
    And the caller starts CAF in `project/nested`
    When the caller finds the Target Project
    Then the Target Project Finder response is the directory `project`

  @id:scn~target-project-finder_no-target-project~1
  # Covers: req~target-project-discovery~2
  # Needs: at
  Scenario: Report that there is no Target Project
    Given a directory with `.caf.yaml` in `[]`
    And the caller starts CAF in `nested`
    When the caller finds the Target Project
    Then the Target Project Finder response reports no Target Project

  @id:scn~target-project-finder_missing-start-directory~1
  # Covers: req~start-directory-error~1
  # Needs: at
  Scenario: Report a missing Start Directory
    Given the caller starts CAF in a missing directory
    When the caller finds the Target Project
    Then the Target Project Finder returns `E-CAF-17` with the Start Directory and `is missing`

  @id:scn~target-project-finder_unreadable-start-directory~1
  # Covers: req~start-directory-error~1
  # Needs: at
  Scenario: Report an unreadable Start Directory
    Given the caller starts CAF in an unreadable directory
    When the caller finds the Target Project
    Then the Target Project Finder returns `E-CAF-17` with the Start Directory and `is unreadable`

  @id:scn~target-project-finder_empty-start-directory~1
  # Covers: req~start-directory-error~1
  # Needs: at
  Scenario: Report an empty Start Directory
    Given the caller starts CAF in a Start Directory with an empty path
    When the caller finds the Target Project
    Then the Target Project Finder returns `E-CAF-17` with the Start Directory and `is empty`

  @id:scn~target-project-finder_start-directory-no-directory~1
  # Covers: req~start-directory-error~1
  # Needs: at
  Scenario: Report a Start Directory that is no directory
    Given the caller starts CAF in a Start Directory that is a regular file
    When the caller finds the Target Project
    Then the Target Project Finder returns `E-CAF-17` with the Start Directory and `is no directory`
