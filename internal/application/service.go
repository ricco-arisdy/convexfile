package application

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"

	"github.com/ricco-arisdy/convexfile/internal/conversion"
)

// DependencyChecker checks only the dependencies required by a route.
type DependencyChecker func(
	ctx context.Context,
	dependencies []string,
) error

// SourceInspector validates source content and identifies
// source-specific quality limitations.
type SourceInspector func(
	ctx context.Context,
	route conversion.Route,
	request conversion.ConversionRequest,
) ([]QualityFinding, error)

// Service coordinates the complete conversion workflow.
type Service struct {
	registry          *conversion.Registry
	checkDependencies DependencyChecker
	inspectSource     SourceInspector
	validateContent   OutputContentValidator
}

// NewService creates the application service with its required components.
func NewService(
	registry *conversion.Registry,
	checkDependencies DependencyChecker,
	inspectSource SourceInspector,
	validateContent OutputContentValidator,
) *Service {
	return &Service{
		registry:          registry,
		checkDependencies: checkDependencies,
		inspectSource:     inspectSource,
		validateContent:   validateContent,
	}
}

// Routes returns the approved conversion directions.
func (s *Service) Routes() []conversion.Route {
	if s.registry == nil {
		return nil
	}

	return s.registry.Routes()
}

// Convert executes a validated conversion request.
func (s *Service) Convert(
	ctx context.Context,
	request Request,
	reportWarning func(string),
) (Result, error) {
	if reportWarning == nil {
		return Result{}, NewAppError(
			ErrorCategoryInternal,
			"An unexpected error occurred.",
			fmt.Errorf("warning reporter is unavailable"),
		)
	}

	// Validate the request and resolve the conversion direction.
	resolved, err := ValidateRequest(request, s.registry)
	if err != nil {
		return Result{}, err
	}

	if resolved.Route.Converter == nil {
		return Result{}, NewAppError(
			ErrorCategoryInternal,
			"An unexpected error occurred.",
			fmt.Errorf("converter is not registered"),
		)
	}

	if s.inspectSource == nil || s.validateContent == nil {
		return Result{}, NewAppError(
			ErrorCategoryInternal,
			"An unexpected error occurred.",
			fmt.Errorf("required content validation is unavailable"),
		)
	}

	if err := ctx.Err(); err != nil {
		return Result{}, NewAppError(
			ErrorCategoryConversion,
			"Conversion cancelled.",
			err,
		)
	}

	// Check dependencies required by the selected route.
	if len(resolved.Route.Dependencies) > 0 {
		if s.checkDependencies == nil {
			return Result{}, NewAppError(
				ErrorCategoryInternal,
				"An unexpected error occurred.",
				fmt.Errorf("dependency checker is unavailable"),
			)
		}

		if err := s.checkDependencies(
			ctx,
			resolved.Route.Dependencies,
		); err != nil {
			return Result{}, classifyError(
				err,
				ErrorCategoryDependency,
				"Required dependency not found.",
			)
		}
	}

	// Use an absolute input path for converter execution.
	inputPath, err := filepath.Abs(resolved.SourcePath)
	if err != nil {
		return Result{}, NewAppError(
			ErrorCategoryInput,
			"Cannot read source file.",
			err,
		)
	}

	conversionRequest := conversion.ConversionRequest{
		InputPath:    inputPath,
		SourceFormat: resolved.SourceFormat,
		TargetFormat: resolved.TargetFormat,
	}

	// Validate source content and inspect known limitations.
	findings, err := s.inspectSource(
		ctx,
		resolved.Route,
		conversionRequest,
	)
	if err != nil {
		return Result{}, classifyError(
			err,
			ErrorCategoryInput,
			"Invalid source file.",
		)
	}

	// Apply the approved quality and data loss policy.
	assessment, err := AssessQuality(resolved, findings...)
	if err != nil {
		if assessment.Classification == UnacceptableLoss {
			return Result{}, NewAppError(
				ErrorCategoryConversion,
				"Source data cannot be represented in the target format.",
				err,
			)
		}

		return Result{}, NewAppError(
			ErrorCategoryInternal,
			"An unexpected error occurred.",
			err,
		)
	}

	// Prepare temporary output without overwriting existing files.
	workspace, err := PrepareFileWorkspace(resolved)
	if err != nil {
		return Result{}, classifyError(
			err,
			ErrorCategoryOutput,
			"Cannot save output file.",
		)
	}

	// Cleanup is attempted on successful and failed conversions.
	defer func() {
		if err := workspace.Cleanup(); err != nil {
			reportWarning(fmt.Sprintf(
				"Temporary workspace cleanup failed: %s",
				workspace.directory,
			))
		}
	}()

	// Report known warnings before converter execution.
	for _, warning := range assessment.Warnings {
		reportWarning(warning)
	}

	conversionRequest.OutputPath = workspace.temporaryOutputPath
	conversionRequest.ReportWarning = reportWarning

	// Execute the selected converter.
	if err := resolved.Route.Converter.Convert(
		ctx,
		conversionRequest,
	); err != nil {
		return Result{}, classifyError(
			err,
			ErrorCategoryConversion,
			"Conversion failed.",
		)
	}

	// Validate output before publication.
	if err := ValidateOutput(
		ctx,
		workspace.temporaryOutputPath,
		resolved.TargetFormat,
		s.validateContent,
	); err != nil {
		return Result{}, err
	}

	if err := ctx.Err(); err != nil {
		return Result{}, NewAppError(
			ErrorCategoryConversion,
			"Conversion cancelled.",
			err,
		)
	}

	// Publish the valid output without replacing an existing file.
	if err := workspace.Publish(); err != nil {
		return Result{}, classifyError(
			err,
			ErrorCategoryOutput,
			"Cannot save output file.",
		)
	}

	return Result{
		OutputPath: workspace.finalOutputPath,
	}, nil
}

// classifyError preserves existing application classifications.
func classifyError(
	err error,
	category ErrorCategory,
	message string,
) error {
	var appError *AppError

	if errors.As(err, &appError) {
		return err
	}

	return NewAppError(category, message, err)
}
