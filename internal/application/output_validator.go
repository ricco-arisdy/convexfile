package application

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// OutputContentValidator validates the actual content of a target file.
type OutputContentValidator func(
	ctx context.Context,
	path string,
	targetFormat string,
) error

// ValidateOutput validates the temporary output before publication.
func ValidateOutput(
	ctx context.Context,
	path string,
	targetFormat string,
	validateContent OutputContentValidator,
) error {
	info, err := os.Lstat(path)
	if err != nil {
		return NewAppError(
			ErrorCategoryOutput,
			"Invalid conversion output.",
			err,
		)
	}

	if !info.Mode().IsRegular() {
		return NewAppError(
			ErrorCategoryOutput,
			"Invalid conversion output.",
			fmt.Errorf("output is not a regular file"),
		)
	}

	actualExtension := strings.ToLower(
		strings.TrimPrefix(filepath.Ext(path), "."),
	)

	if actualExtension != targetFormat {
		return NewAppError(
			ErrorCategoryOutput,
			"Invalid conversion output.",
			fmt.Errorf("output extension does not match the target format"),
		)
	}

	file, err := os.Open(path)
	if err != nil {
		return NewAppError(
			ErrorCategoryOutput,
			"Cannot read conversion output.",
			err,
		)
	}

	if err := file.Close(); err != nil {
		return NewAppError(
			ErrorCategoryOutput,
			"Cannot read conversion output.",
			err,
		)
	}

	if validateContent == nil {
		return NewAppError(
			ErrorCategoryInternal,
			"An unexpected error occurred.",
			fmt.Errorf("output content validator is unavailable"),
		)
	}

	if err := validateContent(ctx, path, targetFormat); err != nil {
		return NewAppError(
			ErrorCategoryOutput,
			"Invalid conversion output.",
			err,
		)
	}

	return nil
}
