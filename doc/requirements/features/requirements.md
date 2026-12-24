# CAF Requirements

## OFT Tracing Validation

`req~oft-tracing-validation~2`

CAF validates the tracing of all OFT Specification Items in the Target Project and its subdirectories, from the specification documents to the coverage tags in the source code. It returns the OFT Validation response with `valid` `true` when the tracing is valid, also when the Target Project has no OFT Specification Items, and with `valid` `false` otherwise.

Covers:

- `feat~oft-validation~1`

Needs: dsn, scn, impl, utest

Rationale: CAF reports traceability results before implementation begins.

## OFT Tracing Error

`req~oft-tracing-error~1`

CAF returns an error instead of an OFT Validation response when it can't trace the Target Project.

Covers:

- `feat~oft-validation~1`

Needs: dsn, scn, impl

Rationale: The caller tells a failed check from invalid tracing, so a broken check never passes as valid tracing.

## OFT Tracing Defect Reporting

`req~oft-tracing-defect-reporting~1`

CAF reports the source file, source line, and OFT Coverage of each OFT Specification Item in the `OFTValidation` response. For invalid tracing, CAF reports each OFT Tracing Defect with its OFT Specification Item, source file, source line, and kind: `uncovered`, `orphaned`, `outdated`, `predated`, or `unwanted`.

Covers:

- `feat~oft-validation~1`

Needs: dsn, scn, impl, utest

Rationale: The caller fixes each tracing defect at its source location.

## Link Validation

`req~link-validation~1`

CAF checks the Links in the `.md`, `.rst`, `.txt`, and `.xml` documents of a Target Project and returns a `LinkValidation` response. `valid` reports the result. `brokenLinks` lists each Broken Link with source file, line, target, and status. CAF leaves the Target Project unchanged and ignores link-checker configuration files in it.

Covers:

- `feat~code-validation~1`

Needs: dsn, scn, impl, utest

Rationale: CAF reports broken document links before an agent hands over its work.

## External Link Validation

`req~external-link-validation~1`

CAF checks Local Links offline by default. On request, CAF also checks External Links and counts a URL that answers `429 Too Many Requests` as valid.

Covers:

- `feat~code-validation~1`

Needs: dsn, scn, impl, utest

Rationale: The default check is fast and independent of the network, and the caller adds External Links when needed.

## Validation Selection

`req~validation-selection~1`

CAF runs each validation that the Target Project selects and returns a `ValidationReport` with one result per selected validation, in the selected order. CAF reports a tool failure for an unknown validation and for a failed validation, with the error code of the failure.

Covers:

- `feat~validation-entry-point~1`

Needs: dsn, scn, impl, utest

Rationale: Each Target Project chooses its validations, and new validations use the same entry point.

## Validation Result

`req~validation-result~1`

CAF reports each validation as `pass`, `finding`, `tool_failure`, or `not_applicable`, and the overall result as the most severe one, in the order `tool_failure`, `finding`, `pass`, `not_applicable`.

Covers:

- `feat~validation-entry-point~1`

Needs: dsn, scn, impl, utest

Rationale: Coding agents and users act on one clear result for all selected validations.

## Target Project Discovery

`req~target-project-discovery~2`

CAF determines the Target Project from the directory where the CAF Caller starts CAF.

Covers:

- `feat~validation-entry-point~1`

Needs: dsn, scn, impl, utest

Rationale: Coding agents and CI use the same command without a checkout-specific Target Project path.

## Start Directory Error

`req~start-directory-error~1`

CAF returns an error that names the Start Directory and the kind of problem when the Start Directory is empty, missing, unreadable, or no directory.

Covers:

- `feat~validation-entry-point~1`

Needs: dsn, scn, impl, utest

Rationale: The CAF Caller learns why CAF found no Target Project.

## Target Project Directory

`req~target-project-directory~1`

CAF works on the directory that the Target Project Path from the CAF Caller points to, also through a symbolic link.

Covers:

- `feat~target-project~1`

Needs: dsn, scn, impl, utest

Rationale: A check of the wrong directory reports success for a project that CAF never checked.

## Target Project Path Error

`req~target-project-path-error~1`

CAF returns an error that names the Target Project Path and the kind of problem when the path is empty, missing, unreadable, or no directory.

Covers:

- `feat~target-project~1`

Needs: dsn, scn, impl, utest

Rationale: A check of a missing path reports success for a project that CAF never checked.

## Target Project Unreadable File

`req~target-project-unreadable-file~1`

CAF returns an error when it fails to read a file of the Target Project.

Covers:

- `feat~target-project~1`

Needs: scn, impl, utest

Rationale: A check that skips an unreadable file reports success for a file that CAF never checked.

## Target Project Read-only

`req~target-project-read-only~2`

CAF validation leaves the Target Project unchanged.

Covers:

- `feat~target-project~1`

Needs: scn, impl, utest

Rationale: A coding agent runs CAF validation at any time without side effects; an explicit installation request is a separate operation.

## Target Project Problem Location

`req~target-project-problem-location~1`

An error about a problem in a Target Project file names the file, the line, and the kind of problem, as far as the tool reports them.

Covers:

- `feat~target-project~1`

Needs: dsn, scn, impl, utest

Rationale: With the file and the line, a coding agent finds the problem at once.

## Target Project Content Privacy

`req~target-project-content-privacy~1`

CAF error messages and tool-failure results hold no content of Target Project files and no output of a tool that reads the Target Project, in every public form: the error text, the JSON response, the accessors, and the printed value.

Covers:

- `feat~target-project~1`

Needs: dsn, scn, impl, utest

Rationale: A Target Project file can hold a credential, and CAF errors and responses appear in CLI output, hook output, and logs.

## Codex Stop Hook Installation

`req~codex-stop-hook-installation~1`

CAF installs its Codex Stop Hook in the Codex configuration selected by the CAF Caller when the caller requests installation.

Covers:

- `feat~validation-entry-point~1`

Needs: dsn, scn, impl, utest

Rationale: The CAF Caller controls whether and where CAF changes the Codex configuration.

## Agent Turn Validation

`req~agent-turn-validation~2`

When a coding agent is about to end its turn, CAF validates the Target Project and returns a `TurnDecision`. CAF asks the agent to continue with the reason when validation finds a problem or fails. The reason names the status and the code of each problem and the names of CAF validations only, and for a failed validation its error code.

CAF lets the agent end its turn:

- when validation passes or is `not_applicable`;
- without reason when no `.caf.yaml` exists from the Start Directory to the filesystem root;
- without reason when CAF is interrupted before the validation ends;
- with the error code as reason when CAF cannot read a valid Stop Event.

Covers:

- `feat~validation-entry-point~1`

Needs: dsn, scn, impl, utest

Rationale: The agent fixes validation problems before it hands over its work.

## Agent Continuation Limit

`req~agent-continuation-limit~1`

CAF lets the agent end its turn, with the same reason, when the Stop Event reports that a Stop Hook already continued the turn, whether that was CAF or another Stop Hook.

Covers:

- `feat~validation-entry-point~1`

Needs: dsn, scn, impl, utest

Rationale: CAF keeps no state and cannot tell which Stop Hook continued the turn, so ending the turn keeps the agent out of an endless loop.
