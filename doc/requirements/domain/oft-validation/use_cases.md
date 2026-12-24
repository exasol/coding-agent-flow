# OFT Validation Use Cases

## OFT Tracing Validator

The CAF Caller supplies a Target Project Path. The OFT Tracing Validator validates OFT tracing in the Target Project and returns an OFT Validation response.

Target Project contributors define tracing validation rules through OFT traceability items and links. CAF invokes OFT's `trace` command, and OFT decides whether tracing is valid. The [OFT Validation Design](../../../design/oft_validation.md) describes how CAF runs OFT.

Scenarios: [OFT Tracing Validator](../../scenarios/oft-validation/oft-tracing-validation/oft-tracing-validator/)

## OFT Tracing Defect Reporter

The CAF Caller supplies a Target Project Path. The OFT Tracing Defect Reporter adds to the OFT Validation response the OFT Source Location and OFT Coverage of each OFT Specification Item and, for invalid tracing, each OFT Tracing Defect with its OFT Source Location, kind, and the target of a broken coverage link or the uncovered OFT Artifact Types. The caller, for example a coding agent, then fixes each defect at the reported place.

OFT decides whether tracing is valid. CAF reads the source locations and the coverage from the OFT report and derives the OFT Tracing Defects from them.

Scenarios: [OFT Tracing Defect Reporter](../../scenarios/oft-validation/oft-tracing-defect-reporting/oft-tracing-defect-reporter/)
