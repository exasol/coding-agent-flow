package acceptance

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// BuildCAF builds the CAF command for acceptance tests and returns its path and a cleanup function.
func BuildCAF() (string, func(), error) {
	directory, err := os.MkdirTemp("", "caf-cli-test-")
	if err != nil {
		return "", nil, err
	}
	cleanup := func() { _ = os.RemoveAll(directory) }
	binary := filepath.Join(directory, "caf")
	build := exec.Command("go", "build", "-o", binary, "github.com/exasol/coding-agent-flow/cmd/caf")
	if output, err := build.CombinedOutput(); err != nil {
		cleanup()
		return "", nil, fmt.Errorf("build caf: %w\n%s", err, output)
	}
	return binary, cleanup, nil
}

// RunCAF runs the compiled CAF command and returns its exit code and captured output.
func RunCAF(t *testing.T, binary, directory, input string, arguments ...string) (int, string, string) {
	t.Helper()
	command := exec.Command(binary, arguments...)
	command.Dir = directory
	command.Stdin = strings.NewReader(input)
	var stdout, stderr bytes.Buffer
	command.Stdout = &stdout
	command.Stderr = &stderr
	err := command.Run()
	exitCode := 0
	if err != nil {
		var exitError *exec.ExitError
		if !errors.As(err, &exitError) {
			t.Fatalf("run caf: %v", err)
		}
		exitCode = exitError.ExitCode()
	}
	return exitCode, stdout.String(), stderr.String()
}
