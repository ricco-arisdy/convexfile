package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/signal"

	"github.com/ricco-arisdy/convexfile/internal/application"
	"github.com/ricco-arisdy/convexfile/internal/cli"
	"github.com/ricco-arisdy/convexfile/internal/conversion"
	"github.com/ricco-arisdy/convexfile/internal/conversion/document"
	"github.com/ricco-arisdy/convexfile/internal/conversion/structured"
	"github.com/ricco-arisdy/convexfile/internal/engine"
)

func main() {
	os.Exit(run())
}

func run() int {
	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
	)
	defer stop()

	registry := conversion.NewRegistry()

	if err := registry.Register(
		"pdf",
		"docx",
		document.NewConverter(),
	); err != nil {
		fmt.Fprintln(
			os.Stderr,
			"Error: An unexpected error occurred.",
		)

		return cli.ExitFailure
	}

	if err := registry.Register(
		"pdf",
		"txt",
		document.NewConverter(),
	); err != nil {
		fmt.Fprintln(
			os.Stderr,
			"Error: An unexpected error occurred.",
		)

		return cli.ExitFailure
	}

	structuredConverter := structured.NewConverter()

	for _, direction := range [][2]string{
		{"json", "yaml"},
		{"yaml", "json"},
		{"json", "xml"},
		{"xml", "json"},
		{"json", "csv"},
		{"csv", "json"},
		{"json", "toml"},
		{"toml", "json"},
		{"yaml", "toml"},
		{"toml", "yaml"},
	} {
		if err := registry.Register(
			direction[0],
			direction[1],
			structuredConverter,
		); err != nil {
			fmt.Fprintln(
				os.Stderr,
				"Error: An unexpected error occurred.",
			)

			return cli.ExitFailure
		}
	}

	service := application.NewService(
		registry,
		engine.CheckDependencies,
		inspectConversionSource,
		validateConversionOutput,
	)

	root := cli.NewRootCommand(service)

	root.SetOut(os.Stdout)
	root.SetErr(os.Stderr)

	return cli.Execute(ctx, root)
}

func inspectDocumentSource(
	ctx context.Context,
	route conversion.Route,
	request conversion.ConversionRequest,
) ([]application.QualityFinding, error) {
	if route.SourceFormat != "pdf" ||
		(route.TargetFormat != "docx" &&
			route.TargetFormat != "txt") {
		return nil, fmt.Errorf(
			"source inspector unavailable for %s -> %s",
			route.SourceFormat,
			route.TargetFormat,
		)
	}

	err := document.InspectPDF(ctx, request.InputPath)

	if errors.Is(err, document.ErrNoExtractableText) {
		return []application.QualityFinding{
			{
				Classification: application.UnacceptableLoss,
				Message:        "PDF does not contain extractable text.",
			},
		}, nil
	}

	if err != nil {
		return nil, err
	}

	return nil, nil
}

func validateDocumentOutput(
	ctx context.Context,
	path string,
	targetFormat string,
) error {
	switch targetFormat {
	case "docx":
		return document.ValidateDOCX(ctx, path)

	case "txt":
		return document.ValidateTXT(ctx, path)

	default:
		return fmt.Errorf(
			"output content validator unavailable for %s",
			targetFormat,
		)
	}
}

func inspectConversionSource(
	ctx context.Context,
	route conversion.Route,
	request conversion.ConversionRequest,
) ([]application.QualityFinding, error) {
	switch route.SourceFormat {
	case "pdf":
		return inspectDocumentSource(ctx, route, request)

	case "json", "yaml", "xml", "csv", "toml":
		if err := structured.InspectSource(
			ctx,
			request,
		); err != nil {
			return nil, err
		}

		if route.SourceFormat == "xml" {
			return []application.QualityFinding{
				{
					Classification: application.ExpectedQualityLoss,
					Message:        "XML comments and formatting may not be preserved.",
				},
			}, nil
		}

		if route.SourceFormat == "json" &&
			route.TargetFormat == "csv" {
			return []application.QualityFinding{
				{
					Classification: application.ExpectedQualityLoss,
					Message:        "CSV stores field values as text. Original data types may not be preserved.",
				},
			}, nil
		}

		if route.SourceFormat == "toml" {
			return []application.QualityFinding{
				{
					Classification: application.ExpectedQualityLoss,
					Message:        "TOML comments and formatting may not be preserved.",
				},
			}, nil
		}

		if route.SourceFormat == "yaml" &&
			route.TargetFormat == "toml" {
			return []application.QualityFinding{
				{
					Classification: application.ExpectedQualityLoss,
					Message:        "YAML comments and formatting may not be preserved.",
				},
			}, nil
		}
		return nil, nil

	default:
		return nil, fmt.Errorf(
			"source inspector unavailable for %s -> %s",
			route.SourceFormat,
			route.TargetFormat,
		)
	}
}

func validateConversionOutput(
	ctx context.Context,
	path string,
	targetFormat string,
) error {
	switch targetFormat {
	case "docx", "txt":
		return validateDocumentOutput(
			ctx,
			path,
			targetFormat,
		)

	case "json", "yaml", "xml", "csv", "toml":
		return structured.ValidateOutput(
			ctx,
			path,
			targetFormat,
		)

	default:
		return fmt.Errorf(
			"output content validator unavailable for %s",
			targetFormat,
		)
	}
}
