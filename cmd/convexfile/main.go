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

	service := application.NewService(
		registry,
		engine.CheckDependencies,
		inspectDocumentSource,
		validateDocumentOutput,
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
