# Architecture

These constraints are architectural decisions. They cover no requirement: we chose them by weighing their benefits against their costs. `internal/architecture_test.go` checks the production structure, and `test/acceptance/layout_test.go` checks the acceptance-test layout, so a change that breaks a constraint fails the build.

## Layers Depend Inward

`constr~layers-depend-inward~1`

Each folder under `internal/` that has a `domain/` folder is a domain with four layers: domain, port, service, and adapter. Each layer has at least one package. The domain refers only to itself, `internal/global/`, and the standard library. The port avoids the service and the adapters. The service avoids the adapters, and the adapters avoid the service. The domain, the port, and the service avoid `os` and `net`.

Rationale: The business rules stay independent of tools, files, and processes, so we can test them without a Target Project and replace a tool by writing a new adapter.

Needs: utest

## File System in Adapters Only

`constr~file-system-in-adapters~1`

Only the adapters of the domains use `internal/global/filesystem/`. Every other production package of the module avoids it: the domain, the port, and the service of each domain, `internal/global/`, `internal/cli/`, the root package, and `cmd/`. The acceptance tests under `test/` are test code, so the constraint leaves them out. `internal/global/` avoids `os` and `net`.

Rationale: All domains resolve the Target Project the same way, and the file access stays at the edge of each domain.

Needs: utest

## Domains Refer to Other Domains Through Adapters

`constr~domains-refer-through-adapters~1`

The domain, the port, and the service of a domain avoid every layer of another domain. An adapter uses only the domain classes of another domain, which the root package passes to it as an application service.

Rationale: Each domain keeps its own language. The adapter is the Anti-Corruption Layer that maps the Published Language of another domain to its own, so a change in one domain stays out of the core of the others.

Needs: utest

## CLI Avoids Services and the File System

`constr~cli-avoids-services~1`

`internal/cli/` and its sub-packages receive the services of all domains as parameters from `cmd/caf`. They have at least one package, avoid the services of all domains and `internal/global/filesystem/`, and avoid `os` and `net`. `cmd/` creates domain services only through the root `codingagentflow` package.

Rationale: The CLI parses arguments, calls the services it receives, and maps their results to output and exit codes. The root package owns the application wiring, so the command and CLI stay independent of internal service packages.

Needs: utest

## Acceptance Tests Mirror Scenarios

`constr~acceptance-test-layout~1`

Each scenario in `doc/requirements/scenarios/` has its `[at -> ...]` marker in the acceptance test that mirrors the scenario file, as the developer guide describes. A marker in any other Go test file fails the check.

Rationale: A reader finds the test of a scenario from its path alone, and a test in the wrong folder fails the build instead of a review.

Needs: utest
