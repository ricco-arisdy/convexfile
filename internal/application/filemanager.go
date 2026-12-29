package application

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// FileWorkspace represents the temporary workspace and output paths
// associated with a single conversion.
type FileWorkspace struct {
	directory           string
	temporaryOutputPath string
	finalOutputPath     string
	finalAbsolutePath   string
}

// PrepareFileWorkspace determines the output path and creates
// a unique temporary workspace on the destination filesystem.
func PrepareFileWorkspace(request ResolvedRequest) (FileWorkspace, error) {
	extension := filepath.Ext(request.SourcePath)

	basePath := strings.TrimSuffix(
		request.SourcePath,
		extension,
	)

	finalOutputPath := basePath + "." + request.TargetFormat

	finalAbsolutePath, err := filepath.Abs(finalOutputPath)
	if err != nil {
		return FileWorkspace{}, fmt.Errorf(
			"cannot resolve output path: %w", err,
		)
	}

	if err := ensureOutputAvailable(finalAbsolutePath); err != nil {
		return FileWorkspace{}, err
	}

	directory, err := os.MkdirTemp(
		filepath.Dir(finalAbsolutePath),
		".convexfile-",
	)
	if err != nil {
		return FileWorkspace{}, fmt.Errorf(
			"cannot create temporary workspace: %w", err,
		)
	}

	temporaryOutputPath := filepath.Join(
		directory,
		"output."+request.TargetFormat,
	)

	return FileWorkspace{
		directory:           directory,
		temporaryOutputPath: temporaryOutputPath,
		finalOutputPath:     finalOutputPath,
		finalAbsolutePath:   finalAbsolutePath,
	}, nil
}

// ensureOutputAvailable rejects an existing output file or object.
func ensureOutputAvailable(path string) error {
	_, err := os.Lstat(path)

	if err == nil {
		return NewAppError(
			ErrorCategoryOutput,
			"Output file already exists.",
			fmt.Errorf("output path: %s", path),
		)
	}

	if !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("cannot inspect output path: %w", err)
	}

	return nil
}

// Publish publishes a previously validated temporary output
// without replacing an existing destination.
func (workspace FileWorkspace) Publish() error {
	info, err := os.Lstat(workspace.temporaryOutputPath)
	if err != nil {
		return fmt.Errorf("cannot access temporary output: %w", err)
	}

	if !info.Mode().IsRegular() {
		return fmt.Errorf("invalid temporary output file")
	}

	if err := os.Link(
		workspace.temporaryOutputPath,
		workspace.finalAbsolutePath,
	); err != nil {
		if errors.Is(err, os.ErrExist) {
			return NewAppError(
				ErrorCategoryOutput,
				"Output file already exists.",
				err,
			)
		}

		return fmt.Errorf("cannot safely publish output: %w", err)
	}

	return nil
}

// Cleanup removes only the temporary workspace created
// for the associated conversion.
func (workspace FileWorkspace) Cleanup() error {
	if workspace.directory == "" {
		return nil
	}

	if err := os.RemoveAll(workspace.directory); err != nil {
		return fmt.Errorf("cannot clean temporary workspace: %w", err)
	}

	return nil
}
