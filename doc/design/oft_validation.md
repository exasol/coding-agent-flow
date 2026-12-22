# OFT Validation Design

## OFT Tracing Validator

`dsn~oft-tracing-validator~1`

The OFT Tracing Validator delegates tracing and its verdict to [OpenFastTrace](https://github.com/itsallcode/openfasttrace). The service `OFTTracingValidator` calls the port `OFTTracer`, and the adapter `internal/oftvalidation/adapter/openfasttrace` implements it.

Covers:

- `req~oft-tracing-validation~2`
- `req~oft-tracing-error~1`

Needs: impl, utest

The adapter runs OpenFastTrace on the directory that the Target Project Path points to:

```shell
java -jar <OpenFastTrace JAR> trace --output-format aspec <target project>
```

OpenFastTrace exits with `1` both for tracing defects and for its own errors. The adapter tells them apart by the ASpec report: exit code `1` with a complete report means tracing defects, and exit code `1` without one is an error. A complete report is well-formed XML with the root element `specdocument` that lists at least one specification item with an ID, because each tracing defect belongs to an item. For exit code `0` the report can list no items, as for a Target Project without specification items. Exit code `0` means valid tracing, and any other exit code is an error.

The port returns the verdict as the domain class `OFTTrace` with its `OFTResult`: `success` for exit code `0`, `failure` for tracing defects. `OFTTrace` translates the verdict into the OFT Validation: tracing is valid exactly when the `OFTResult` is `success`.

Rationale: OpenFastTrace knows all its tracing rules, such as item status and forwarding, so CAF doesn't repeat them.

## OpenFastTrace Output Limits

`dsn~openfasttrace-output-limits~1`

The adapter keeps at most 64 MiB of the ASpec report and 8 KiB of the OpenFastTrace diagnostics. A larger report stops OpenFastTrace and returns an error that names the limit.

Covers:

- `req~oft-tracing-error~1`

Needs: impl, utest

Rationale: The memory that CAF uses for the OpenFastTrace output stays bounded for any Target Project, and the first lines of the diagnostics hold the cause. The limits cover only this stored output; the runtime and memory of the OpenFastTrace process are outside this decision.

## OpenFastTrace JAR

`dsn~openfasttrace-jar~1`

The adapter runs the OpenFastTrace JAR from `OPENFASTTRACE_JAR` when it is set, else from the local Maven repository `~/.m2/repository`, where Maven downloads it on first use. It checks that the JAR reports the supported OpenFastTrace version and returns an error naming `OPENFASTTRACE_JAR` for a missing JAR, a file that is no JAR, or another version.

Covers:

- `req~oft-tracing-validation~2`
- `req~oft-tracing-error~1`

Needs: impl, utest

Rationale: Every CAF run uses the same OpenFastTrace version, so OpenFastTrace traces a Target Project the same way on every run.

## OpenFastTrace Diagnosis

`dsn~openfasttrace-diagnosis~1`

OpenFastTrace reports a problem in the Target Project as a Java exception on standard error. The adapter `internal/oftvalidation/adapter/openfasttrace` maps the exception message to the kind of problem, the file, and the line, and adds `<file> line <n>: <kind>` to the error.

Covers:

- `req~target-project-problem-location~1`
- `req~target-project-content-privacy~1`

Needs: impl, utest

Rationale: The exception message quotes the line with the problem, and this line can hold a credential.

| OpenFastTrace message | Kind of problem | Location |
|---|---|---|
| `Error parsing version number from specification item ID` | invalid revision in an OFT Specification Item ID | from another message |
| `Error reading '<file>' at line <n>` | unreadable file | file, and line above 0 |
| `XmlParserException`, `Failed to parse file '<file>'` | invalid XML | file |
| `Error processing line <file>:<n> '<line>'` | invalid line | file and line |
| another uncaught exception | the Java exception class, such as `IllegalStateException` | — |

The first matching kind applies. The file is relative to the Target Project. For other messages, the error contains the exit code.
