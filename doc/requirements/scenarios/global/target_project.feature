Feature: Target Project
  Read a Target Project the same way in every CAF Operation.
  The Target Project Finder reads no file content, so the scenarios about unreadable files and content leave it out.

  @id:scn~global-target-project_path-no-directory~1
  # Covers: req~target-project-path-error~1
  # Needs: at
  Scenario Outline: Return an error when the target project path is no directory
    Given a target project path that is <path>
    When the caller runs each CAF Operation for the target project path
    Then each CAF Operation returns an error containing `Target Project`

    Examples:
      | path           |
      | missing        |
      | a regular file |

  @id:scn~global-target-project_symlinked-path~1
  # Covers: req~target-project-directory~1
  # Needs: at
  Scenario: Work on the directory that a symbolic link as target project path points to
    Given a target project path that is a symbolic link to a directory with valid content for each CAF Operation
    When the caller runs each CAF Operation for the target project path
    Then each CAF Operation returns the result of the directory

  @id:scn~global-target-project_unreadable-file~1
  # Covers: req~target-project-unreadable-file~1
  # Needs: at
  Scenario: Return an error when a file of the target project is unreadable
    Given a target project path containing valid content for each CAF Operation
    And one of its files is unreadable
    When the caller runs each CAF Operation for the target project path
    Then each CAF Operation returns an error

  @id:scn~global-target-project_problem-location~1
  # Covers: req~target-project-problem-location~1
  # Needs: at
  Scenario: Name the unreadable file in the error
    Given a target project path containing valid content for each CAF Operation
    And one of its files is unreadable
    When the caller runs each CAF Operation for the target project path
    Then each CAF Operation returns an error that names the unreadable file

  @id:scn~global-target-project_read-only~1
  # Covers: req~target-project-read-only~1
  # Needs: at
  Scenario: Leave the target project unchanged
    Given a target project path containing valid content for each CAF Operation
    When the caller runs each CAF Operation for the target project path
    Then the target project is unchanged

  @id:scn~global-target-project_content-privacy~1
  # Covers: req~target-project-content-privacy~1
  # Needs: at
  Scenario: Keep target project content out of error messages and tool-failure results
    Given a target project path containing invalid content with the secret `ghp_FakeSecret0123456789` for each CAF Operation
    When the caller runs each CAF Operation for the target project path
    Then each CAF Operation returns an error or a tool-failure result
    And neither its error text nor its JSON response nor its printed value contains `ghp_`
