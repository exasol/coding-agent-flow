# coding-agent-flow 0.1.0, released YYYY-MM-DD

Code name: Initial release

## Summary

Initial release of coding-agent-flow.

## Features

* #1: Initial implementation of CI workflow and release documentation.
* #3: Added detection of requirements documents in projects.
* #13: Added detection of reStructuredText (`.rst`) requirements documents.
* #37: Documentation: OFT Tracing Validator
* #41: Acceptance Tests: OFT Tracing Validator
* #43: Code Implementation: OFT Tracing Validator
* #45: Use Case: Link Checker
* #49: Use Case: Validation Runner
* #48: Use Case: Agent Turn Validator
* #59: Finding Target Project Path
* #12: Added the compiled `caf validate` interface for CI and Codex Stop hooks, with automatic Target Project discovery.
* #69: Use Case: Target Project Finder
* #52: Use Case: OFT Tracing Validator – Tell Tracing Defects from OFT Errors
* #70: Added a versioned Codex Stop Hook definition for `caf validate --agent codex` and manual configuration instructions.
* #71: Added `caf install hooks --agent codex` with user and project scopes for safe, idempotent Codex Stop Hook installation.
* #62: Use Case Design: Agent Turn Validator
* #74: Adopted Cobra for CLI routing and separated user documentation from developer documentation.
* #53: Use Case: OFT Tracing Defect Reporter

## Bugfixes

* #78: Reported an unreadable Start Directory as `E-CAF-17`.
* #80: Aligned the Agent Turn Validator use case, stop rules, and `E-CAF-14` with the behaviour of `caf validate --agent codex`.

## Refactoring

* #58: Remove "OFT Requirements Detection" Requirement
