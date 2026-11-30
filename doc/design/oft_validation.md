# OFT Validation Design

## OFT Tracing Validator

`dsn~oft-tracing-validator~1`

The OFT Tracing Validator delegates tracing and its verdict to [OpenFastTrace](https://github.com/itsallcode/openfasttrace). The service `OFTTracingValidator` calls the port `OFTTracer`, and the adapter `internal/oftvalidation/adapter/openfasttrace` implements it.

Covers:

- `req~oft-tracing-validation~2`

Needs: impl, utest

The adapter runs OpenFastTrace on the directory that the Target Project Path points to:

```shell
java -jar <OpenFastTrace JAR> trace --output-format aspec <target project>
```

OpenFastTrace exits with `1` both for tracing defects and for its own errors. The adapter tells them apart by the ASpec report: exit code `1` with a complete report means tracing defects, and exit code `1` without one is an error. Exit code `0` means valid tracing, and any other exit code is an error. The domain class `OFTTrace` translates the verdict into the OFT Validation.

Rationale: OpenFastTrace knows all its tracing rules, such as item status and forwarding, so CAF doesn't repeat them.

## OpenFastTrace JAR

`dsn~openfasttrace-jar~1`

The adapter runs the OpenFastTrace JAR from `OPENFASTTRACE_JAR` when it is set, else from the local Maven repository `~/.m2/repository`, where Maven downloads it on first use. It checks that the JAR reports the supported OpenFastTrace version and returns an error naming `OPENFASTTRACE_JAR` for a missing JAR, a file that is no JAR, or another version.

Covers:

- `req~oft-tracing-validation~2`

Needs: impl, utest

Rationale: Every CAF run uses the same OpenFastTrace version, so the tracing rules of CAF and OpenFastTrace stay aligned.
