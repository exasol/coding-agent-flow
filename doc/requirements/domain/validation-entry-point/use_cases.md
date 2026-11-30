# Validation Entry Point Use Cases

## Validation Runner

The CAF Caller supplies a Target Project Path. The Validation Runner reads the Validation Selection from `.caf.yaml` in the Target Project root, runs each selected Validation, and returns a ValidationReport response.

```yaml
version: 1
validators:
  - oft-tracing-validator
```

The Validation Runner reports an Unknown Validation as `tool_failure` with the code `CAF-UNKNOWN-VALIDATOR` and runs the other selected Validations. Each selected Validation has one result under its name: a failed validator gives `tool_failure` with `CAF-VALIDATION-FAILED` and a message that names the `E-CAF-n` code of its error, and a result under another name gives `tool_failure` with `CAF-VALIDATION-NAME-MISMATCH`.

| Validation Name | Result |
| --- | --- |
| `oft-tracing-validator` | `pass` when the OFT Tracing Validator reports valid tracing, `finding` otherwise; `tool_failure` with `CAF-VALIDATION-FAILED` and `E-CAF-12` when OpenFastTrace cannot run |
| `git-attributes-checker` | `pass` when the Git Attributes Checker reports no Changed File with a Protected Git Attribute, `finding` with these files otherwise; `tool_failure` with `CAF-VALIDATION-FAILED` and the `E-CAF-n` code of the Git Attributes Checker when git cannot read the Changed Files |

Scenarios: [Validation Runner](../../scenarios/validation-entry-point/validation-selection/validation-runner/)
