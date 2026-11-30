# OFT Validation Use Cases

## OFT Tracing Validator

The CAF Caller supplies a Target Project Path. The OFT Tracing Validator validates OFT tracing in the Target Project and returns an OFT Validation response.

Target Project contributors define tracing validation rules through OFT traceability items and links. CAF invokes OFT's `trace` command and decides from the OFT Trace whether tracing is valid, as the [OFT Trace scenarios](../../scenarios/oft-validation/domain/oft_trace.feature) describe. The [OFT Validation Design](../../../design/oft_validation.md) describes how CAF runs OFT.

Scenarios: [OFT Tracing Validator](../../scenarios/oft-validation/oft-tracing-validation/oft-tracing-validator/)
