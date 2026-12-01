# OFT Validation Design

## OpenFastTrace Command

`dsn~openfasttrace-command~1`

The adapter `internal/oftvalidation/adapter/openfasttrace` runs OpenFastTrace on the resolved Target Project directory and reads the ASpec report from standard output:

```shell
java -jar <OpenFastTrace JAR> trace --output-format aspec <target project>
```

Covers:

- `req~oft-tracing-validation~1`

Needs: impl, utest

Rationale: OpenFastTrace decides the tracing, and a broken or hostile Target Project must not make CAF wait or use memory without bounds.

| Exit code | Result |
|---|---|
| `0` | valid tracing, with a readable ASpec report |
| `1` | tracing with defects, with a readable ASpec report; without one, a tool failure |
| `2` | tool failure: command-line error |
| other | tool failure: unexpected exit code |

* Standard output larger than 64 MiB stops OpenFastTrace and fails.
* CAF keeps the first 8 KiB of standard error for `dsn~openfasttrace-diagnosis~1`.
* A cancellation stops OpenFastTrace and returns the cancellation; CAF waits at most 2 seconds for the output of the stopped process.

## OpenFastTrace JAR

`dsn~openfasttrace-jar~1`

The adapter runs the OpenFastTrace JAR of the supported version, `openFastTraceVersion` in `internal/oftvalidation/adapter/openfasttrace/jar.go`. It finds the JAR in this order:

1. `OPENFASTTRACE_JAR`: the configured JAR must exist, and `java -jar <JAR> help` must report the supported version in its first line within 30 seconds.
2. The local Maven repository `~/.m2/repository`.
3. A download with Maven into `~/.m2/repository`: `mvn --batch-mode org.apache.maven.plugins:maven-dependency-plugin:<version>:get -Dmaven.repo.local=~/.m2/repository -Dartifact=org.itsallcode.openfasttrace:openfasttrace:<version> -Dtransitive=false`.

Covers:

- `req~oft-tracing-validation~1`

Needs: impl, utest

Rationale: The adapter reads the ASpec report of the supported version. Maven runs in a new empty directory, because it reads `.mvn/maven.config`, `.mvn/extensions.xml`, and `pom.xml` from its working directory and its parents, so a Target Project could otherwise change the command or load build extensions.

## OpenFastTrace ASpec Report

`dsn~openfasttrace-aspec-report~1`

The adapter reads the OFT Specification Item IDs from the ASpec report: the attribute `doctype` of each `specobjects` element is the OFT Artifact Type, and the elements `id` and `version` of each `specobject` are the name and the revision.

Covers:

- `req~oft-tracing-validation~1`
- `req~oft-requirements-detection~1`
- `req~target-project-error-messages~1`

Needs: impl, utest

Rationale: The ASpec report lists every OFT Specification Item that OpenFastTrace found, so CAF needs no parser for the Target Project documents.

* The root element must be `specdocument`, so other XML, such as an HTML error page, is a tool failure, not an empty valid result.
* An empty report, invalid XML, another root element, or an invalid OFT Specification Item ID is a tool failure. The error names the kind of problem and, for invalid XML, the line. It leaves out the XML parser message and the invalid ID, because both quote the report.

## OpenFastTrace Diagnosis

`dsn~openfasttrace-diagnosis~1`

OpenFastTrace reports a problem in the Target Project as an uncaught Java exception on standard error, and its message quotes the line that holds the problem. The adapter `internal/oftvalidation/adapter/openfasttrace` adds only the file, the line, and the kind of problem to the error, as `<file> line <n>: <kind>`, and drops the rest of standard error.

Covers:

- `req~target-project-error-messages~1`

Needs: impl, utest

Rationale: The quoted line can hold a credential, and the file, the line, and the kind of problem are enough to find it.

| OpenFastTrace message | Kind of problem | Location |
|---|---|---|
| `Error parsing version number from specification item ID` | invalid revision in an OFT Specification Item ID | from another message, if present |
| `Error reading '<file>' at line <n>` | unreadable file | file, and line unless it is 0 |
| `XmlParserException`, `Failed to parse file '<file>'` | invalid XML | file |
| `Error processing line <file>:<n> '<line>'` | invalid line | file and line |
| another uncaught exception | the Java exception class, such as `IllegalStateException` | none |

The first matching kind wins. The file is relative to the Target Project; a file outside it stays out of the error. For unknown diagnostics, the error names only the exit code.
