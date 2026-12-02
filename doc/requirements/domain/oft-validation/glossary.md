# OFT Validation Glossary

Shared CAF terms are defined in the [Coding Agent Flow Domain Glossary](../glossary.md).

| Term | Meaning |
| --- | --- |
| OFT Specification Item | An OpenFastTrace item with a type, identifier, and revision number. |
| OFT Feature | An OFT Specification Item with the `feat` type that describes a product capability. |
| OFT Requirement | An OFT Specification Item with the `req` type that describes a product requirement and covers an OFT Feature. |
| OFT Tracing Validator | The use case that validates OFT tracing in a Target Project. |
| OFT Result | The verdict of OFT for a trace: `success` when OFT finds no tracing defect, `failure` otherwise. |
| OFT Trace | What OFT reports for a Target Project: its OFT Result. |
| OFT Validation response | The immutable result of validating a Target Project with OFT: `{"valid":true}` when tracing is valid, `{"valid":false}` otherwise. |
