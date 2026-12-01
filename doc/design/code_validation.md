# Code Validation Design

## Link Checker

`dsn~link-checker~1`

The Link Checker delegates link checking to [lychee](https://github.com/lycheeverse/lychee), like OFT Validation delegates tracing to OpenFastTrace. The service `LinkChecker` calls the port `BrokenLinkFinder`, and the adapter `internal/codevalidation/adapter/lychee` implements it.

Covers:

- `req~link-validation~1`

### lychee Command

The adapter runs lychee in the Target Project:

```shell
lychee --config <CAF configuration> --format json --no-progress --include-fragments --extensions md,rst,txt,xml --root-dir <target project> <scope arguments> .
```

The scope arguments come from `dsn~external-link-checker~1`.

The CAF configuration is a temporary file outside the Target Project. It replaces the `lychee.toml` that lychee reads from the Target Project by default, so the Target Project stays unchanged.

### lychee Report

lychee exits with `0` when all Links resolve and with `2` for Broken Links. For these exit codes, the adapter reads the Broken Links from the JSON report and converts `file://` URLs in the Target Project to project-relative paths. It reports other exit codes, and a report that differs from the exit code, as errors.

## External Link Checker

`dsn~external-link-checker~1`

The Link Scope selects the lychee arguments. `NewLinkChecker()` checks Local Links, and `NewLinkChecker(WithExternalLinks())` adds External Links.

Covers:

- `req~external-link-validation~1`

| Link Scope | Public API | Scope arguments |
|---|---|---|
| Local Links | `NewLinkChecker()` | `--offline` |
| Local and External Links | `NewLinkChecker(WithExternalLinks())` | `--accept 200..=299,429 --timeout 10 --max-retries 2` |

## lychee JSON Report

`dsn~lychee-json-report~1`

The adapter `internal/codevalidation/adapter/lychee` reads a report entry with the URL `error:` as an input that lychee cannot read, not as a Broken Link. It returns `E-CAF-2` with the project-relative file from the status `Cannot read input content from file '<file>'`.

Covers:

- `req~target-project-path~1`
- `req~target-project-error-messages~1`

Needs: impl, utest

Rationale: lychee reports an unreadable file as a failed link and exits with `2`, so the Link Checker would return a Broken Link instead of an error.

A report that is no lychee JSON report fails with `E-CAF-3` and a fixed reason, without the JSON parser message, because it quotes the report.

## lychee Binary

`dsn~lychee-binary~1`

The adapter runs the lychee binary of the supported version, `lycheeVersion` in `internal/codevalidation/adapter/lychee/binary.go`. It finds the binary in this order:

1. `LYCHEE_BINARY`: the configured binary must exist.
2. The user cache directory, for example `~/.cache/coding-agent-flow/lychee/<version>/lychee`.
3. A download of the release archive from the lychee GitHub release into the user cache directory.

Before each check, `lychee --version` must report the supported version within 10 seconds. A failure returns `E-CAF-4`.

Covers:

- `req~link-validation~1`

Needs: impl, utest

Rationale: The adapter reads the JSON report of the supported version, and a downloaded binary runs on the machine of the caller, so CAF verifies what it downloads.

* Release archives exist for Linux and macOS on amd64 and arm64; on other platforms, the caller sets `LYCHEE_BINARY`.
* The download takes at most 2 minutes, and the archive has at most 64 MiB.
* The SHA-256 checksum of the archive must match the checksum from the release page, kept in `binary.go`.
* The adapter extracts the regular file named `lychee` into a temporary file next to the target, makes it executable, and renames it, so a stopped download leaves no partial binary.
