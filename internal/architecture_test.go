package internal_test

import (
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/kcmvp/archunit"
)

const internalPackage = "github.com/exasol/coding-agent-flow/internal/"

// globalFolder holds the domain classes that all domains share. Each domain layer may refer to it.
const globalFolder = "global"

// fileSystemFolder holds the file access to the Target Project that the adapters of all domains share.
const fileSystemFolder = globalFolder + "/filesystem"

// moduleRoot is the folder of go.mod, seen from internal, where go test runs this file.
const moduleRoot = ".."

// testFolder holds the acceptance tests and their fixtures, seen from the module root. It is test code, so the
// production rules skip it.
const testFolder = "test"

// cliFolder holds the command line interface. It receives the services of all domains from the root package. The CLI layer selects it and its sub-packages.
const cliFolder = "cli"

// commandFolder holds the compiled CAF entry points. They receive services from the root package.
const commandFolder = "cmd"

// layerFolders maps each layer of a domain to its folder pattern. The suffix "..." matches the folder package and its sub-packages.
var layerFolders = map[string]string{
	"Domain":  "domain...",
	"Port":    "application/port...",
	"Service": "application/service...",
	"Adapter": "adapter...",
}

// innerLayerFolders lists the layer folders that avoid os and net, such as os/exec and net/http.
var innerLayerFolders = []string{"domain", "application/port", "application/service"}

// domains returns the folders under internal that contain a domain folder, such as oftvalidation.
func domains(t *testing.T) []string {
	t.Helper()
	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	var result []string
	for _, entry := range entries {
		if info, err := os.Stat(filepath.Join(entry.Name(), "domain")); err == nil && entry.IsDir() && info.IsDir() {
			result = append(result, entry.Name())
		}
	}
	if len(result) == 0 {
		t.Fatal("internal has no domain")
	}
	return result
}

func layer(domain, name string) string {
	return domain + "/" + name
}

func hasGlobal() bool {
	info, err := os.Stat(globalFolder)
	return err == nil && info.IsDir()
}

// architecture defines the layers of all domains, and the Global layer if internal/global exists. archunit keeps one architecture per test binary.
func architecture(t *testing.T) archunit.Architecture {
	t.Helper()
	var layers []*archunit.Layer
	for _, domain := range domains(t) {
		for name, folder := range layerFolders {
			layers = append(layers, archunit.ArchLayer(layer(domain, name), internalPackage+domain+"/"+folder))
		}
	}
	if hasGlobal() {
		layers = append(layers,
			archunit.ArchLayer("Global", internalPackage+globalFolder),
			archunit.ArchLayer("Global File System", internalPackage+fileSystemFolder+"..."))
	}
	layers = append(layers, archunit.ArchLayer("CLI", internalPackage+cliFolder+"..."))
	return archunit.ArchUnit(layers...)
}

// TestLayersSelectPackages checks with archunit that each layer of each domain selects at least one package. archunit passes every rule on an empty layer.
//
// [utest -> constr~layers-depend-inward~1]
func TestLayersSelectPackages(t *testing.T) {
	architecture(t)
	for _, domain := range domains(t) {
		for name := range layerFolders {
			if len(archunit.Layers(layer(domain, name)).Packages().Objects()) == 0 {
				t.Errorf("layer %s selects no packages", layer(domain, name))
			}
		}
	}
}

// TestLayersDependInward checks with archunit that the layers of each domain depend inward: the domain refers only to itself, the Global layer, and the standard library, the port avoids the service and the adapters, the service avoids the adapters, and the adapters avoid the service.
//
// [utest -> constr~layers-depend-inward~1]
func TestLayersDependInward(t *testing.T) {
	arch := architecture(t)
	for _, domain := range domains(t) {
		allowedByDomain := []string{layer(domain, "Domain")}
		if hasGlobal() {
			allowedByDomain = append(allowedByDomain, "Global")
		}
		rules := map[string]archunit.Rule{
			"domain refers only to itself, Global, and the standard library": archunit.Layers(layer(domain, "Domain")).ShouldOnlyRefer(archunit.Layers(allowedByDomain...)),
			"port avoids service and adapter":                                archunit.Layers(layer(domain, "Port")).ShouldNotRefer(archunit.Layers(layer(domain, "Service"), layer(domain, "Adapter"))),
			"service avoids adapter":                                         archunit.Layers(layer(domain, "Service")).ShouldNotRefer(archunit.Layers(layer(domain, "Adapter"))),
			"adapter avoids service":                                         archunit.Layers(layer(domain, "Adapter")).ShouldNotRefer(archunit.Layers(layer(domain, "Service"))),
		}
		for name, rule := range rules {
			if err := arch.Validate(rule); err != nil {
				t.Errorf("%s: %s: %v", domain, name, err)
			}
		}
	}
}

// TestOnlyAdaptersUseTheFileSystem checks with go/parser that among the production files of the module only the adapters
// of the domains import the Global File System, and that the Global layer avoids os and net. It reads every non-test Go
// file of the module apart from the acceptance test fixtures in the test folder, so the root package, cmd, and the CLI
// are covered as well as the domain layers.
//
// [utest -> constr~file-system-in-adapters~1]
func TestOnlyAdaptersUseTheFileSystem(t *testing.T) {
	architecture(t)
	if len(archunit.Layers("Global File System").Packages().Objects()) == 0 {
		t.Fatal("layer Global File System selects no packages")
	}
	adapterFolders := make([]string, 0, len(domains(t)))
	for _, domain := range domains(t) {
		adapterFolders = append(adapterFolders, filepath.Join("internal", domain, "adapter"))
	}
	for _, file := range goFiles(t, moduleRoot) {
		relative, err := filepath.Rel(moduleRoot, file)
		if err != nil {
			t.Fatal(err)
		}
		if isInFolder(relative, testFolder) || isInFolder(relative, filepath.Join("internal", fileSystemFolder)) ||
			slices.ContainsFunc(adapterFolders, func(folder string) bool { return isInFolder(relative, folder) }) {
			continue
		}
		for _, path := range importsOf(t, file) {
			if isGlobalFileSystem(path) {
				t.Errorf("%s imports %s, which only adapters may use", relative, path)
			}
		}
	}
	entries, err := os.ReadDir(globalFolder)
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		file := filepath.Join(globalFolder, entry.Name())
		if entry.IsDir() || !strings.HasSuffix(file, ".go") || strings.HasSuffix(file, "_test.go") {
			continue
		}
		for _, path := range importsOf(t, file) {
			if isInputOutput(path) {
				t.Errorf("%s imports %s, which the Global layer avoids", file, path)
			}
		}
	}
}

// TestCLIAvoidsServicesAndTheFileSystem checks with archunit that the CLI avoids the services of all domains and the
// Global File System, and with go/parser that the CLI avoids os and net and cmd avoids domain services.
//
// [utest -> constr~cli-avoids-services~1]
func TestCLIAvoidsServicesAndTheFileSystem(t *testing.T) {
	arch := architecture(t)
	if len(archunit.Layers("CLI").Packages().Objects()) == 0 {
		t.Fatal("layer CLI selects no packages")
	}
	forbidden := []string{"Global File System"}
	for _, domain := range domains(t) {
		forbidden = append(forbidden, layer(domain, "Service"))
	}
	if err := arch.Validate(archunit.Layers("CLI").ShouldNotRefer(archunit.Layers(forbidden...))); err != nil {
		t.Errorf("CLI uses a service or the Global File System: %v", err)
	}
	for _, file := range goFiles(t, cliFolder) {
		for _, path := range importsOf(t, file) {
			if isInputOutput(path) {
				t.Errorf("%s imports %s, which the CLI avoids", file, path)
			}
		}
	}
	for _, file := range goFiles(t, filepath.Join(moduleRoot, commandFolder)) {
		for _, path := range importsOf(t, file) {
			for _, domain := range domains(t) {
				servicePackage := internalPackage + domain + "/application/service"
				if path == servicePackage || strings.HasPrefix(path, servicePackage+"/") {
					t.Errorf("%s imports %s; commands receive domain services from the root package", file, path)
				}
			}
		}
	}
}

// archunit checks how a domain uses another one, here the validation entry point uses OFT validation.
//
// Open Host Service: the root package passes the OFT application service to the adapter.
//
//	ofttracingvalidator.NewValidator(NewOFTTracingValidator())
//
// Published Language and Anti-Corruption Layer: the adapter receives OFTValidation and maps it to ValidationResult.
//
//	validation, err := validator.validator.Validate(ctx, targetProject)
//	if !validation.Valid() {
//		return domain.NewValidationResult(Name, domain.Finding, InvalidCode, "...")
//	}
//
// Service and domain of the validation entry point work with ValidationResult only.
//
// [utest -> constr~domains-refer-through-adapters~1]
func TestDomainsReferToOtherDomainsThroughAdapters(t *testing.T) {
	arch := architecture(t)
	allDomains := domains(t)
	for _, domain := range allDomains {
		for _, other := range allDomains {
			if other == domain {
				continue
			}
			rules := map[string]archunit.Rule{
				"domain, port, and service use only their own domain": archunit.Layers(layer(domain, "Domain"), layer(domain, "Port"), layer(domain, "Service")).
					ShouldNotRefer(archunit.Layers(layer(other, "Domain"), layer(other, "Port"), layer(other, "Service"), layer(other, "Adapter"))),
				"adapter uses only the domain classes of another domain": archunit.Layers(layer(domain, "Adapter")).
					ShouldNotRefer(archunit.Layers(layer(other, "Port"), layer(other, "Service"), layer(other, "Adapter"))),
			}
			for name, rule := range rules {
				if err := arch.Validate(rule); err != nil {
					t.Errorf("%s: %s: %v", domain, name, err)
				}
			}
		}
	}
}

// TestInnerLayersAvoidInputOutput checks with go/parser that the domain, the port, and the service of each domain avoid os and net, such as os/exec and net/http. archunit applies its rules to module packages only, so this test reads the imports of each file.
//
// [utest -> constr~layers-depend-inward~1]
func TestInnerLayersAvoidInputOutput(t *testing.T) {
	for _, domain := range domains(t) {
		for _, folder := range innerLayerFolders {
			for _, file := range goFiles(t, filepath.Join(domain, folder)) {
				for _, path := range importsOf(t, file) {
					if isInputOutput(path) {
						t.Errorf("%s imports %s, which the inner layers avoid", file, path)
					}
				}
			}
		}
	}
}

// isInputOutput reports whether the import path is os or net, or one of their sub-packages, such as os/exec.
func isInputOutput(path string) bool {
	return slices.ContainsFunc([]string{"os", "net"}, func(prefix string) bool { return path == prefix || strings.HasPrefix(path, prefix+"/") })
}

// Reports whether the import path is the Global File System or one of its sub-packages.
func isGlobalFileSystem(path string) bool {
	base := internalPackage + fileSystemFolder
	return path == base || strings.HasPrefix(path, base+"/")
}

// isInFolder reports whether the slash- or OS-separated path lies in the folder or one of its sub-folders.
func isInFolder(path, folder string) bool {
	return strings.HasPrefix(filepath.Clean(path)+string(filepath.Separator), filepath.Clean(folder)+string(filepath.Separator))
}

// goFiles returns the Go files of a folder and its sub-folders, apart from test files, hidden folders, and testdata.
func goFiles(t *testing.T, folder string) []string {
	t.Helper()
	var files []string
	err := filepath.WalkDir(folder, func(path string, entry fs.DirEntry, err error) error {
		if err == nil && entry.IsDir() && path != folder && (strings.HasPrefix(entry.Name(), ".") || entry.Name() == "testdata") {
			return filepath.SkipDir
		}
		if err == nil && !entry.IsDir() && strings.HasSuffix(path, ".go") && !strings.HasSuffix(path, "_test.go") {
			files = append(files, path)
		}
		return err
	})
	if err != nil || len(files) == 0 {
		t.Fatalf("%s has no Go files: %v", folder, err)
	}
	return files
}

// importsOf returns the import paths of a Go file.
func importsOf(t *testing.T, file string) []string {
	t.Helper()
	source, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	syntax, err := parser.ParseFile(token.NewFileSet(), file, source, parser.ImportsOnly)
	if err != nil {
		t.Fatal(err)
	}
	paths := make([]string, 0, len(syntax.Imports))
	for _, spec := range syntax.Imports {
		paths = append(paths, strings.Trim(spec.Path.Value, `"`))
	}
	return paths
}
