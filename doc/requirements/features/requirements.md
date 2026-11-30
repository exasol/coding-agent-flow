# CAF Requirements

## OFT Tracing Validation

`req~oft-tracing-validation~2`

CAF validates the OFT Specification Items in the Target Project and returns the OFT Validation response `{"valid":true}` when their tracing is valid, and `{"valid":false}` otherwise.

Covers:

- `feat~oft-validation~1`

Needs: dsn, scn, impl, utest

Rationale: CAF reports traceability results before implementation begins.

## OFT Tracing Error

`req~oft-tracing-error~1`

CAF returns an error instead of an OFT Validation response when it can't trace the Target Project.

Covers:

- `feat~oft-validation~1`

Needs: scn, impl

Rationale: The caller tells a failed check from invalid tracing, so a broken check never passes as valid tracing.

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

Needs: scn, impl, utest

Rationale: Coding agents and users act on one clear result for all selected validations.
