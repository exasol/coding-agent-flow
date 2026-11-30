# OFT Validation Design

## OFT Tracing Validator

`dsn~oft-tracing-validator~1`

The OFT Tracing Validator delegates tracing to [OpenFastTrace](https://github.com/itsallcode/openfasttrace) and decides the result in the domain. The service `OFTTracingValidator` calls the port `OFTTracer`, and the adapter `internal/oftvalidation/adapter/openfasttrace` implements it.

Covers:

- `req~oft-tracing-validation~2`

Needs: impl, utest

The adapter runs OpenFastTrace on the directory that the Target Project Path points to:

```shell
java -jar <OpenFastTrace JAR> trace --output-format aspec <target project>
```

It reads the ASpec report into an OFT Trace: the OFT Specification Items with their OFT Coverage, and the result of OFT from the exit code: `0` for `success` and `1` for `failure`, which means OFT finds a tracing defect.

The domain class `OFTTrace` derives the OFT Validation from the OFT Specification Items with the rules of the [OFT Trace scenarios](../requirements/scenarios/oft-validation/domain/oft_trace.feature). The service compares that result with the result of OFT and returns the error `E-CAF-9` when they differ.

Rationale: CAF owns the tracing rules, and OpenFastTrace checks them on every run. A difference shows a gap between the CAF rules and the OpenFastTrace version, which the CAF maintainers fix.

## OpenFastTrace JAR

`dsn~openfasttrace-jar~1`

The adapter runs the OpenFastTrace JAR from `OPENFASTTRACE_JAR` when it is set, else from the local Maven repository `~/.m2/repository`, where Maven downloads it on first use. It checks that the JAR reports the supported OpenFastTrace version and returns an error naming `OPENFASTTRACE_JAR` for a missing JAR, a file that is no JAR, or another version.

Covers:

- `req~oft-tracing-validation~2`

Needs: impl, utest

Rationale: Every CAF run uses the same OpenFastTrace version, so the tracing rules of CAF and OpenFastTrace stay aligned.
