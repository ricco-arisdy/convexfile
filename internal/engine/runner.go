package engine

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

// Dependency represents a resolved local external dependency.
type Dependency struct {
	Name           string
	ExecutablePath string
	PythonModule   string
}

// ResolveDependency resolves an approved external dependency
// to its local executable.
func ResolveDependency(name string) (Dependency, error) {
	var executable string
	var pythonModule string

	switch name {
	case "imagemagick":
		executable = "magick"

	case "vtracer":
		executable = "vtracer"

	case "pandoc":
		executable = "pandoc"

	case "libreoffice":
		executable = "soffice"

	case "python":
		executable = "python"

	case "pdf2docx":
		executable = "python"
		pythonModule = "pdf2docx"

	case "pymupdf":
		executable = "python"
		pythonModule = "pymupdf"

	default:
		return Dependency{}, fmt.Errorf(
			"unsupported external dependency: %s",
			name,
		)
	}

	path, err := resolveExecutable(executable)
	if err != nil {
		return Dependency{}, fmt.Errorf(
			"cannot resolve dependency %s: %w",
			name,
			err,
		)
	}

	return Dependency{
		Name:           name,
		ExecutablePath: path,
		PythonModule:   pythonModule,
	}, nil
}

// resolveExecutable locates an approved executable through PATH.
func resolveExecutable(executable string) (string, error) {
	if runtime.GOOS == "windows" {
		executable += ".exe"
	}

	path, err := exec.LookPath(executable)
	if err != nil {
		return "", fmt.Errorf(
			"executable not available: %w",
			err,
		)
	}

	if !filepath.IsAbs(path) {
		return "", fmt.Errorf(
			"relative executable paths are not allowed",
		)
	}

	if runtime.GOOS == "windows" &&
		strings.EqualFold(
			filepath.Base(filepath.Dir(path)),
			"WindowsApps",
		) {
		return "", fmt.Errorf(
			"application execution aliases are not supported",
		)
	}

	info, err := os.Stat(path)
	if err != nil {
		return "", fmt.Errorf(
			"cannot access executable: %w",
			err,
		)
	}

	if !info.Mode().IsRegular() {
		return "", fmt.Errorf(
			"executable is not a regular file",
		)
	}

	currentDirectory, err := os.Getwd()
	if err != nil {
		return "", fmt.Errorf(
			"cannot resolve current working directory: %w",
			err,
		)
	}

	currentInfo, err := os.Stat(currentDirectory)
	if err != nil {
		return "", err
	}

	executableDirectoryInfo, err := os.Stat(filepath.Dir(path))
	if err != nil {
		return "", err
	}

	if os.SameFile(currentInfo, executableDirectoryInfo) {
		return "", fmt.Errorf(
			"executables from the current working directory are not allowed",
		)
	}

	return path, nil
}

// ProcessResult contains the execution status and diagnostic output
// returned by an external engine.
type ProcessResult struct {
	ExitCode        int
	Stdout          string
	Stderr          string
	StdoutTruncated bool
	StderrTruncated bool
}

// maxDiagnosticBytes limits captured diagnostic output per stream.
const maxDiagnosticBytes = 64 * 1024

// diagnosticBuffer captures bounded process diagnostics.
type diagnosticBuffer struct {
	buffer    bytes.Buffer
	truncated bool
}

// Write accepts process output while limiting retained diagnostics.
func (b *diagnosticBuffer) Write(data []byte) (int, error) {
	originalLength := len(data)
	remaining := maxDiagnosticBytes - b.buffer.Len()

	if remaining <= 0 {
		if originalLength > 0 {
			b.truncated = true
		}

		return originalLength, nil
	}

	if len(data) > remaining {
		data = data[:remaining]
		b.truncated = true
	}

	_, err := b.buffer.Write(data)

	return originalLength, err
}

// Run executes an approved local dependency using separate arguments
// and a controlled working directory.
func Run(
	ctx context.Context,
	dependencyName string,
	workingDirectory string,
	arguments ...string,
) (ProcessResult, error) {
	result := ProcessResult{
		ExitCode: -1,
	}

	if ctx == nil {
		return result, fmt.Errorf("execution context is required")
	}

	if err := ctx.Err(); err != nil {
		return result, err
	}

	dependency, err := ResolveDependency(dependencyName)
	if err != nil {
		return result, err
	}

	if !filepath.IsAbs(workingDirectory) {
		return result, fmt.Errorf(
			"working directory must be absolute",
		)
	}

	directoryInfo, err := os.Stat(workingDirectory)
	if err != nil {
		return result, fmt.Errorf(
			"cannot access working directory: %w",
			err,
		)
	}

	if !directoryInfo.IsDir() {
		return result, fmt.Errorf(
			"working directory is not a directory",
		)
	}

	var stdout diagnosticBuffer
	var stderr diagnosticBuffer

	command := exec.CommandContext(
		ctx,
		dependency.ExecutablePath,
		arguments...,
	)

	command.Dir = workingDirectory
	command.Stdout = &stdout
	command.Stderr = &stderr

	err = command.Run()

	if command.ProcessState != nil {
		result.ExitCode = command.ProcessState.ExitCode()
	}

	result.Stdout = stdout.buffer.String()
	result.Stderr = stderr.buffer.String()
	result.StdoutTruncated = stdout.truncated
	result.StderrTruncated = stderr.truncated

	if err != nil {
		cause := err

		if ctx.Err() != nil {
			cause = ctx.Err()
		}

		return result, &ProcessError{
			Dependency: dependencyName,
			ExitCode:   result.ExitCode,
			Cause:      cause,
		}
	}

	return result, nil

}

// ProcessError represents a failed external engine execution.
type ProcessError struct {
	Dependency string
	ExitCode   int
	Cause      error
}

// Error returns an internal process failure description.
func (e *ProcessError) Error() string {
	return fmt.Sprintf(
		"external dependency %s failed with exit code %d",
		e.Dependency,
		e.ExitCode,
	)
}

// Unwrap preserves the original process error.
func (e *ProcessError) Unwrap() error {
	return e.Cause
}

// CheckDependencies checks the local dependencies required
// by the selected conversion direction.
func CheckDependencies(
	ctx context.Context,
	dependencies []string,
) error {
	for _, name := range dependencies {
		if err := ctx.Err(); err != nil {
			return err
		}

		dependency, err := ResolveDependency(name)
		if err != nil {
			return fmt.Errorf(
				"required dependency %s is unavailable: %w",
				name,
				err,
			)
		}

		if dependency.PythonModule != "" {
			err := checkPythonModule(ctx, dependency)
			if err != nil {
				return fmt.Errorf(
					"required Python module %s is unavailable: %w",
					dependency.PythonModule,
					err,
				)
			}
		}
	}

	return nil
}

// checkPythonModule checks whether an approved Python module
// is discoverable by the selected local interpreter.
func checkPythonModule(
	ctx context.Context,
	dependency Dependency,
) error {
	const script = "import importlib.util, sys; sys.exit(0 if importlib.util.find_spec(sys.argv[1]) is not None else 1)"

	workingDirectory := filepath.Dir(
		dependency.ExecutablePath,
	)

	_, err := Run(
		ctx,
		"python",
		workingDirectory,
		"-I",
		"-B",
		"-c",
		script,
		dependency.PythonModule,
	)

	return err
}
