# User Guide

## Install CAF

Download the archive for your operating system and architecture from the
[GitHub release](https://github.com/exasol/coding-agent-flow/releases). Download the matching
`caf_<version>_checksums.txt` file and verify the selected archive before extracting it. On Linux:

```shell
grep 'caf_<version>_<os>_<architecture>' caf_<version>_checksums.txt | sha256sum --check
```

On macOS, replace `sha256sum --check` with `shasum --algorithm 256 --check`. On Windows, compare
`Get-FileHash <archive> -Algorithm SHA256` with the archive's entry in the checksum file.

Extract the archive and move `caf` (`caf.exe` on Windows) to a directory on `PATH`. Verify the installation:

```shell
caf --help
```

CAF release archives support Linux, macOS, and Windows on `amd64` and `arm64`.

## Machine Validation CLI

CAF provides one non-interactive validation command:

```shell
caf validate
```

Without an agent option, the command is intended for CI. It prints a JSON report and exits with 0 for pass, 1 for a validation finding, or 2 for a tool failure.

## Project Configuration Discovery

CAF resolves working-directory symbolic links and searches from the resolved directory toward the filesystem root for `.caf.yaml`. The nearest file defines the project root and validation policy:

```yaml
version: 1
validators:
  - oft-tracing-validator
```

The initial supported validator identifier is `oft-tracing-validator`. It is currently the only validator selectable in `.caf.yaml` and run by `caf validate`:

- **OFT Tracing Validator** checks that the Target Project's requirements, features, implementation, and tests are traceable with [OpenFastTrace](https://github.com/itsallcode/openfasttrace). See [OpenFastTrace Setup](#openfasttrace-setup).

CAF also provides a standalone Link Checker through its API. It checks links in the Target Project for broken destinations and anchors with [lychee](https://github.com/lycheeverse/lychee), but it cannot currently be selected in `.caf.yaml` or run by `caf validate`; see [Link Checker Setup](#link-checker-setup).

The command runs the Validation Runner, so adding another Validator adapter does not add another validation command.

## Codex Stop Hook

The initial agent integration supports Codex:

```shell
caf validate --agent codex
```

The Codex `Stop` hook supplies one JSON object through standard input. CAF uses the payload's `cwd` for project discovery and writes only Codex response JSON to standard output. A pass produces `{}`. A finding or tool failure produces a `decision: block` response so Codex continues working. If no `.caf.yaml` is found, CAF is not applicable and produces `{}`. If `stop_hook_active` is true, CAF lets the turn stop and reports remaining problems as `systemMessage`, or produces `{}` on a pass. This bounds the continuation loop. Invalid Stop input also returns a safe `systemMessage` and lets the turn stop because CAF cannot determine whether a continuation is already active. When `SIGINT` or `SIGTERM` interrupts CAF, it produces `{}`. A configuration failure writes its safe, actionable diagnostics to standard error while the Codex response contains only the error code. CAF discards the raw output of a failed validator.

### Install the Stop Hook

Make sure that the `caf` executable is available on `PATH`.

Install the Stop Hook in the user configuration:

```shell
caf install hooks --agent codex
```

This writes to `$CODEX_HOME/hooks.json`. When `CODEX_HOME` is unset, CAF uses `~/.codex/hooks.json`.
In a project without `.caf.yaml`, the user-level hook lets the agent stop without validation.

Install the Stop Hook for the discovered Target Project:

```shell
caf install hooks --agent codex --scope project
```

CAF searches from the current working directory toward the filesystem root for the nearest `.caf.yaml` and writes the hook to `<target-project>/.codex/hooks.json`.

The installer preserves existing settings and hooks, but a successful installation reformats the JSON and may reorder object keys. Running it again succeeds without adding another CAF Codex validation handler and leaves an already-installed configuration unchanged. If `caf` is unavailable on `PATH`, the configuration remains unchanged.
If a user-level `hooks.json` is a symbolic link, the installer updates its target and preserves the link and the target's permissions. Project installation rejects paths that resolve outside the Target Project.

Open `/hooks` in Codex to review and trust the installed hook. The hook uses the Stop event working directory to discover the Target Project, so it does not store a project path or validation settings.

## OFT Requirements Detection

CAF delegates requirements detection to [OpenFastTrace](https://github.com/itsallcode/openfasttrace). Target Project contributors can define OFT Requirements in Markdown (`.md`) or reStructuredText (`.rst`) documents, including documents in the project root or `doc/requirements/`.

CAF recognizes the OFT Requirement items in those documents; the presence of a document alone is not a requirement.

## Link Checker Setup

The Link Checker checks links in the Target Project, including local files, anchors, and optionally external URLs. It runs the [lychee](https://github.com/lycheeverse/lychee) binary from `LYCHEE_BINARY`. Without it, CAF downloads the supported lychee version into the user cache directory on first use, for example `~/.cache/coding-agent-flow/lychee/`. CAF downloads lychee for Linux and macOS on amd64 and arm64; on other platforms, set `LYCHEE_BINARY`.

## OpenFastTrace Setup

OFT validation needs Java on the `PATH` and runs the supported [OpenFastTrace](https://github.com/itsallcode/openfasttrace) version, currently 4.12.1. CAF finds the JAR in this order:

1. `OPENFASTTRACE_JAR`: the path to a JAR. CAF requires `java -jar <JAR> help` to report the supported version. A missing file, another version, or an unrelated JAR fails with an error that names the variable.
2. The local Maven repository: `~/.m2/repository/org/itsallcode/openfasttrace/openfasttrace/<version>/openfasttrace-<version>.jar`.
3. Automatic download: when the JAR is missing in the local Maven repository, CAF runs Maven with `-Dmaven.repo.local=~/.m2/repository` to download it there, also when `~/.m2/settings.xml` sets another local repository. This needs Maven on the `PATH` and network access to Maven Central or to the repository mirror in `~/.m2/settings.xml`.

When the download fails, for example offline or with Maven missing, OFT validation fails with `download OpenFastTrace <version>: …` and the beginning of Maven's output. To work offline, download the JAR once while online, or set `OPENFASTTRACE_JAR`.

The automatic download runs this command, which also downloads the JAR ahead of time:

```shell
mvn --batch-mode org.apache.maven.plugins:maven-dependency-plugin:3.11.0:get -Dmaven.repo.local=$HOME/.m2/repository \
    -Dartifact=org.itsallcode.openfasttrace:openfasttrace:4.12.1 -Dtransitive=false
```
