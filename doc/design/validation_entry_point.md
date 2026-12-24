# Validation Entry Point Design

## Configuration File

`dsn~configuration-file~1`

The adapter `internal/validationentrypoint/adapter/yamlconfig` reads `.caf.yaml` as a regular file of at most 64 KiB in the Target Project root.

Covers:

- `req~validation-selection~1`

Needs: impl, utest

Rationale: `.caf.yaml` belongs to the Target Project, so CAF treats it as untrusted input.

- Regular file: CAF checks the file type before it opens the file and checks the opened file again. A symbolic link cannot point CAF at a file outside the Target Project, and a FIFO or device cannot block the read.
- 64 KiB: the file holds a version and a list of Validation Names, which stays well below 1 KiB even with many validators. The limit leaves more than 50 times that headroom and bounds the memory and YAML parsing a broken or hostile file can cause. A larger file fails with `E-CAF-11`, which names the limit.

## Turn Decision Reason Size

`dsn~turn-decision-reason-size~1`

`TurnDecision` keeps its reason within `MaximumReasonSize`, 1 KiB. It lists the problems while they fit and ends with a line that counts the rest, such as `- and 150 more results`.

Covers:

- `req~agent-turn-validation~2`

Needs: impl, utest

Rationale: The reason becomes the hook response and the agent prompt, and a `.caf.yaml` can select many validations.

## Validation Command

`dsn~validation-command~1`

`caf validate` resolves the working directory with the shared Target Project filesystem rules, finds the Target Project root from that directory, runs the Validation Runner, and writes the `ValidationReport`. A bad working directory fails with `E-CAF-17`. `caf validate --agent codex` runs the Agent Turn Validator as `dsn~stop-hook-call~2` describes. The command accepts no project path, validation selection, or tool option, and reports unknown commands, arguments, and agent values as usage errors.

CAF uses [Cobra](https://github.com/spf13/cobra) because it provides the command tree, consistent flag and positional-argument validation, usage output, and context propagation needed by the current and planned entry points. These features avoid duplicating parser and help behavior as commands are added, while project discovery, validation execution, JSON protocols, and exit-status handling remain in CAF's existing logic.

Covers:

- `req~validation-selection~1`
- `req~target-project-discovery~2`
- `req~start-directory-error~1`

Needs: impl, utest, itest

Rationale: `.caf.yaml` is the only place that selects Validations, so a local run and a Stop hook run validate the same way. Cobra keeps command parsing consistent as CAF adds entry points without coupling validation behavior to the CLI framework.

## Validation Command Output

`dsn~validation-command-output~1`

`caf validate` writes the `ValidationReport` as JSON to standard output and exits with the Overall Result:

| Overall Result | Exit status |
| --- | --- |
| `pass`, `not_applicable` | `0` |
| `finding` | `1` |
| `tool_failure`, Validation Runner error, usage error | `2` |

A missing `.caf.yaml` or a Validation Runner error, such as an invalid `.caf.yaml`, writes its `E-CAF-n` message to standard error.

Covers:

- `req~validation-result~1`

Needs: impl, utest, itest

## Stop Hook Call

`dsn~stop-hook-call~2`

A Stop hook calls `caf validate --agent codex` once each time the agent is about to stop. CAF reads one Stop event from standard input, runs the Agent Turn Validator, writes one response to standard output, and exits with `0`. CAF keeps no state between calls: it reads everything it needs from the Stop event and the Target Project.

When no `.caf.yaml` exists from the Stop event working directory to the filesystem root, CAF treats the hook as not applicable and returns `end_turn` without reason. An existing but invalid `.caf.yaml` remains a validation failure. When `SIGINT` or `SIGTERM` interrupts the validation, CAF returns `end_turn` without reason. When the Target Project Finder fails, for example for a missing Start Directory, it returns `E-CAF-14` with the cause; CAF decides as for a Validation Runner error with this code and writes the error to standard error.

The Codex response contains only the safe error code of a Validation Runner error. The command writes the actionable, content-safe configuration error and mitigation to standard error. CAF discards the raw cause of a tool failure, such as OpenFastTrace output.

Covers:

- `req~agent-turn-validation~2`

Needs: impl, utest, itest

Rationale: A Stop hook is a separate process per call. State in files would need locking, cleanup, and a key per session, while the Stop event already says whether the turn continued. A user may install the Stop hook for all projects, so CAF validates only projects with `.caf.yaml`. A Continuation Request needs a Validation Report, so an interrupted CAF lets the agent stop. A Validation Runner error holds CAF text only, so standard error shows it to the user. Tool output can quote Target Project files, and hook output can reach logs.

## Codex Stop Hook Definition

`dsn~codex-stop-hook-definition~1`

CAF provides a version-controlled Codex Stop Hook definition with one synchronous command handler that runs `caf validate --agent codex`. The definition contains no project path, Validation selection, or other Target Project setting.

Covers:

- `req~agent-turn-validation~2`

Needs: impl, utest

Rationale: Codex runs the command in the session working directory and sends the Stop event through standard input, so CAF can discover the Target Project and use the existing Codex validation interface.

## Codex Stop Hook Installation

`dsn~codex-stop-hook-installation~1`

`caf install hooks --agent codex [--scope user|project]` installs the versioned Codex Stop Hook definition. The default scope is `user`.

| Scope | Configuration file |
| --- | --- |
| `user` | `$CODEX_HOME/hooks.json`, or `<user-home>/.codex/hooks.json` when `$CODEX_HOME` is unset |
| `project` | `<target-project-root>/.codex/hooks.json`, where CAF discovers the Target Project from the current working directory |

Before changing the configuration, CAF verifies that the `caf` command is available on `PATH`, because the installed hook invokes `caf validate --agent codex`.

When the configuration file is missing, CAF creates it with the Stop Hook definition and private permissions. When the file exists, CAF requires a regular file containing a valid JSON object and preserves its existing settings, hooks, and permissions. A successful installation reformats the JSON and may reorder object keys; an already-installed hook leaves the file unchanged. If the user configuration path is a symbolic link to a regular file, CAF atomically updates its target and preserves the link. Project scope performs file operations through an opened Target Project root, so a changed `.codex` path cannot redirect the write outside that root. CAF rejects directories and other special files before reading them. CAF adds the versioned hook group to `hooks.Stop` only when no Stop command directly invokes CAF validation for Codex, including path-qualified `caf` executables and both `--agent codex` and `--agent=codex` forms.

Successful installation and an already-installed hook both exit with status 0 and write a message to standard output. An unavailable `caf` command exits with status 2 and `E-CAF-18`. An invalid configuration or filesystem failure exits with status 2 and `E-CAF-19`. Other unsupported input and Target Project discovery failures also exit with status 2. Installation errors name the configuration file and the kind of problem without quoting its content. CAF performs no configuration write until command availability, path resolution, JSON parsing, and hook merging succeed.

Idempotency applies only to the selected configuration file.

Covers:

- `req~codex-stop-hook-installation~1`

Needs: impl, utest, itest

Rationale: The installer reuses the versioned hook definition while preserving the caller's existing Codex configuration.

## Codex Stop Event

`dsn~codex-stop-event~1`

The Codex adapter reads one JSON object of at most 1 MiB from standard input:

| Codex field | Required | CAF value |
| --- | --- | --- |
| `hook_event_name` | yes, `Stop` | - |
| `cwd` | yes | Start Directory |
| `stop_hook_active` | yes | Continuation Active |
| all other fields | no | ignored |

The Target Project Finder then finds the Target Project from the Start Directory. CAF creates the `StopEvent` from this Target Project and the Continuation Active flag only after the Target Project is found.

Covers:

- `req~agent-turn-validation~2`

Needs: impl, utest, itest

Rationale: CAF validates the Target Project, not the conversation, so it reads neither the transcript nor the last assistant message. Ignoring unknown fields keeps CAF working when Codex adds fields.

## Codex Stop Response

`dsn~codex-stop-response~1`

The Codex adapter writes the `TurnDecision` as one JSON object and exits with `0`:

| `TurnDecision` | Standard output |
| --- | --- |
| `end_turn` without reason | `{}` |
| `end_turn` with reason | `{"systemMessage":"<reason>"}` |
| `continue_turn` | `{"decision":"block","reason":"<reason>"}` |

Standard output holds only this JSON. Diagnostics go to standard error.

Covers:

- `req~agent-turn-validation~2`

Needs: impl, utest, itest

Rationale: Codex uses the reason of a block decision as the agent's next prompt. `systemMessage` shows remaining problems when the agent stops with them. CAF doesn't use exit code `2`, because Codex treats it as a continuation request too.

## Continuation Limit

`dsn~continuation-limit~1`

When `stop_hook_active` is `true`, CAF still validates the Target Project and returns `end_turn`, with the remaining problems as reason.

Covers:

- `req~agent-continuation-limit~1`

Needs: impl, utest, itest

Rationale: The flag bounds the loop at one Continuation Request without a counter or state file. CI remains the enforcement boundary.

## Invalid Stop Event

`dsn~invalid-stop-event~1`

When CAF cannot read a valid Stop event, such as invalid JSON, more than 1 MiB, a missing field, or another `hook_event_name`, it returns `end_turn` with the `E-CAF-n` code as `systemMessage`.

Covers:

- `req~agent-turn-validation~2`

Needs: impl, utest, itest

Rationale: Without a valid Stop event, CAF cannot read `stop_hook_active`. A Continuation Request could repeat the same invalid event forever.
