# Validation Entry Point Use Cases

## Validation Runner

The CAF Caller supplies a Target Project Path. The Validation Runner reads the Validation Selection from `.caf.yaml` in the Target Project root, runs each selected Validation, and returns a ValidationReport response.

```yaml
version: 1
validators:
  - oft-tracing-validator
```

The Validation Runner reports an Unknown Validation as `tool_failure` with the code `CAF-UNKNOWN-VALIDATOR` and runs the other selected Validations. Each selected Validation has one result under its name, and an Unknown Validation under `unknown-validation-<n>`, where `<n>` is its position in the Validation Selection, because its name comes from the Target Project. A failed validator gives `tool_failure` with `CAF-VALIDATION-FAILED` and a message that names the `E-CAF-n` code of its error, and a result under another name gives `tool_failure` with `CAF-VALIDATION-NAME-MISMATCH`.

| Validation Name | Result |
| --- | --- |
| `oft-tracing-validator` | `pass` when the OFT Tracing Validator reports valid tracing, `finding` otherwise; `tool_failure` with `CAF-VALIDATION-FAILED` and `E-CAF-12` when OpenFastTrace cannot run |

Scenarios: [Validation Runner](../../scenarios/validation-entry-point/validation-selection/validation-runner/)

## Agent Turn Validator

A coding agent runs its Stop Hook when it is about to end its turn, and the Stop Hook calls CAF once with a Stop Event. The Agent Turn Validator runs the Validation Runner on the Target Project of the Stop Event and returns a TurnDecision response.

| Validation | TurnDecision response |
| --- | --- |
| Overall Result `pass` or `not_applicable` | `end_turn` |
| Overall Result `finding` or `tool_failure` | `continue_turn`, reason names each such result |
| Validation Runner error, such as an invalid `.caf.yaml` | `continue_turn`, reason names the `E-CAF-n` code |
| Target Project Finder error, such as a missing Start Directory | `continue_turn`, reason names `E-CAF-14` |
| No `.caf.yaml` from the Start Directory to the filesystem root | `end_turn` without reason |
| CAF interrupted, for example by `SIGINT` or `SIGTERM`, before the validation ends | `end_turn` without reason |
| Invalid Stop Event | `end_turn`, reason names the `E-CAF-n` code |

The reason becomes the prompt of the coding agent, so it holds only CAF text: the status and the code of each `finding` and `tool_failure` result, and its Validation Name when a CAF validator has this name, otherwise `unknown validation`.

Scenarios: [Agent Turn Validator](../../scenarios/validation-entry-point/agent-turn-validation/agent-turn-validator/)

## Agent Continuation Limiter

CAF keeps no state between Stop Hook calls. It learns about earlier calls in the same Agent Turn only from the Continuation Active flag of the Stop Event. The coding agent sets this flag when any Stop Hook continued the turn, so CAF cannot tell its own Continuation Request from that of another Stop Hook and treats both the same. When Continuation Active is set, the Agent Continuation Limiter still runs the Agent Turn Validator and returns `end_turn` for every Validation Report and every Validation Runner error, with the same reason. This bounds the Agent Turn at one Continuation Request.

Scenarios: [Agent Continuation Limiter](../../scenarios/validation-entry-point/agent-continuation-limit/agent-continuation-limiter/)

## Target Project Finder

The CAF Caller starts `caf validate` in a Start Directory. The Target Project Finder returns the nearest directory from the Start Directory up to the filesystem root that contains `.caf.yaml`, or reports that there is none. For a Start Directory that is empty, missing, unreadable, or no directory, it returns an error that names the Start Directory.

Scenarios: [Target Project Finder](../../scenarios/validation-entry-point/target-project-discovery/target-project-finder/)

## Codex Stop Hook Installer

The CAF Caller requests installation for the user or Target Project configuration. The Codex Stop Hook Installer installs the versioned Stop Hook definition in the selected configuration while preserving existing settings and avoiding duplicate command handlers.

Scenarios: [Codex Stop Hook Installer](../../scenarios/validation-entry-point/codex-stop-hook-installation/codex-stop-hook-installer/)
