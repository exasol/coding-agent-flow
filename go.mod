module github.com/exasol/coding-agent-flow

go 1.27.4

require (
	github.com/exasol/error-reporting-go v0.2.1
	// Test-only dependency: internal/architecture_test.go uses archunit.
	github.com/kcmvp/archunit v0.2.0-alpha1
	github.com/spf13/cobra v1.10.2
	gopkg.in/yaml.v3 v3.0.1
)

// Indirect dependencies.
require (
	github.com/fatih/color v1.17.0 // indirect
	github.com/inconshreveable/mousetrap v1.1.0 // indirect
	// Test-only dependency of gopkg.in/yaml.v3.
	github.com/kr/pretty v0.3.1 // indirect
	github.com/mattn/go-colorable v0.1.13 // indirect
	github.com/mattn/go-isatty v0.0.20 // indirect
	github.com/samber/lo v1.51.0 // indirect
	github.com/spf13/pflag v1.0.9 // indirect
	golang.org/x/mod v0.43.0 // indirect
	golang.org/x/sync v0.25.0 // indirect
	golang.org/x/sys v0.50.0 // indirect
	golang.org/x/text v0.22.0 // indirect
	// archunit requires golang.org/x/tools v0.22.0, which fails to compile with the current Go version.
	golang.org/x/tools v0.53.0 // indirect
)
