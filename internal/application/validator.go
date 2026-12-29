package application

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/ricco-arisdy/convexfile/internal/conversion"
)

// ResolvedRequest contains a request that has passed preliminary
// validation and route resolution.
type ResolvedRequest struct {
	SourcePath   string
	SourceFormat string
	TargetFormat string
	Route        conversion.Route
}

// ValidateRequest validates request parameters, source accessibility,
// and the requested conversion direction.
func ValidateRequest(
	request Request,
	registry *conversion.Registry,
) (ResolvedRequest, error) {
	if registry == nil {
		return ResolvedRequest{}, NewAppError(
			ErrorCategoryInternal,
			"An unexpected error occurred.",
			fmt.Errorf("conversion registry is unavailable"),
		)
	}

	if strings.TrimSpace(request.SourcePath) == "" {
		return ResolvedRequest{}, NewAppError(
			ErrorCategoryRequest,
			"Source file is required.",
			nil,
		)
	}

	if strings.TrimSpace(request.TargetFormat) == "" {
		return ResolvedRequest{}, NewAppError(
			ErrorCategoryRequest,
			"Target format is required.",
			nil,
		)
	}

	targetFormat := strings.ToLower(request.TargetFormat)

	if !isSupportedTarget(targetFormat, registry) {
		return ResolvedRequest{}, NewAppError(
			ErrorCategoryRequest,
			"Unsupported target format.",
			fmt.Errorf("target format: %s", targetFormat),
		)
	}

	sourcePath := filepath.Clean(request.SourcePath)

	if err := validateSourceFile(sourcePath); err != nil {
		return ResolvedRequest{}, err
	}

	sourceFormat := strings.ToLower(
		strings.TrimPrefix(filepath.Ext(sourcePath), "."),
	)

	if sourceFormat == "" {
		return ResolvedRequest{}, NewAppError(
			ErrorCategoryInput,
			"Invalid source file.",
			fmt.Errorf("source file has no format extension"),
		)
	}

	if sourceFormat == targetFormat {
		return ResolvedRequest{}, NewAppError(
			ErrorCategoryRequest,
			"Source and target formats must differ.",
			nil,
		)
	}

	route, found := registry.Lookup(sourceFormat, targetFormat)
	if !found {
		return ResolvedRequest{}, NewAppError(
			ErrorCategoryRequest,
			"Unsupported conversion direction.",
			fmt.Errorf("%s -> %s", sourceFormat, targetFormat),
		)
	}

	return ResolvedRequest{
		SourcePath:   sourcePath,
		SourceFormat: sourceFormat,
		TargetFormat: targetFormat,
		Route:        route,
	}, nil
}

// isSupportedTarget checks target availability in the registry.
func isSupportedTarget(
	target string,
	registry *conversion.Registry,
) bool {
	for _, route := range registry.Routes() {
		if route.TargetFormat == target {
			return true
		}
	}

	return false
}

// validateSourceFile checks whether a source is an accessible regular file.
func validateSourceFile(path string) error {
	info, err := os.Stat(path)
	if err != nil {
		if os.IsNotExist(err) {
			return NewAppError(
				ErrorCategoryInput,
				"Source file not found.",
				err,
			)
		}

		return NewAppError(
			ErrorCategoryInput,
			"Cannot read source file.",
			err,
		)
	}

	if !info.Mode().IsRegular() {
		return NewAppError(
			ErrorCategoryInput,
			"Invalid source file.",
			fmt.Errorf("source is not a regular file"),
		)
	}

	file, err := os.Open(path)
	if err != nil {
		return NewAppError(
			ErrorCategoryInput,
			"Cannot read source file.",
			err,
		)
	}

	defer file.Close()

	return nil
}
