# OFT Validation Design

## OpenFastTrace Diagnosis

`dsn~openfasttrace-diagnosis~1`

OpenFastTrace reports a problem in the Target Project as a Java exception on standard error. The adapter `internal/oftvalidation/adapter/openfasttrace` maps the exception message to the kind of problem, the file, and the line, and adds `<file> line <n>: <kind>` to the error.

Covers:

- `req~target-project-problem-location~1`
- `req~target-project-content-out-of-errors~1`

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
