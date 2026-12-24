# OFT Validation Glossary

Shared CAF terms are defined in the [Coding Agent Flow Domain Glossary](../glossary.md).

| Term | Meaning |
| --- | --- |
| OFT Specification Item | An OpenFastTrace item with a type, identifier, and revision number. |
| OFT Feature | An OFT Specification Item with the `feat` type that describes a product capability. |
| OFT Requirement | An OFT Specification Item with the `req` type that describes a product requirement and covers an OFT Feature. |
| OFT Artifact Type | The type of an OFT Specification Item, such as `feat`, `req`, or `impl`, that another item needs for its coverage. |
| OFT Coverage | The OFT Artifact Types that an OFT Specification Item needs, and which of them are covered and uncovered. |
| OFT Source Location | The project-relative source file and line of an OFT Specification Item. |
| OFT Tracing Defect | A tracing problem of one OFT Specification Item, with its OFT Source Location and kind. |
| OFT Tracing Defect Kind | `uncovered`: a needed OFT Artifact Type has no covering item; `orphaned`: the coverage link targets a missing item, including a missing revision; `outdated`: the item covers an older revision of an existing item; `predated`: the item covers a newer revision of an existing item; `unwanted`: the item covers an item that needs another OFT Artifact Type. For `outdated` and `predated`, the target is the existing revision, and OFT also reports the link to the missing revision as `orphaned`. |
| OFT Tracing Defect Reporter | The use case that reports the OFT Source Location and OFT Coverage of each OFT Specification Item and each OFT Tracing Defect. |
| OFT Tracing Validator | The use case that validates OFT tracing in a Target Project. |
| OFT Result | The verdict of OFT for a trace: `success` when OFT finds no tracing defect, `failure` otherwise. |
| OFT Trace | What OFT reports for a Target Project: its OFT Result and its OFT Specification Items. |
| OFT Validation response | The immutable result of validating a Target Project with OFT: `{"valid":true}` when tracing is valid, `{"valid":false}` otherwise. For a Target Project with OFT Specification Items, it also lists them in `oftSpecificationItems` and the OFT Tracing Defects in `oftTracingDefects`. |
