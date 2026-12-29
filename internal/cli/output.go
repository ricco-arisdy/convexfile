package cli

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/ricco-arisdy/convexfile/internal/application"
	"github.com/spf13/cobra"
)

const (
	ExitSuccess        = 0
	ExitFailure        = 1
	ExitInvalidRequest = 2
)

// writeSuccess displays a successfully published conversion output.
func writeSuccess(
	cmd *cobra.Command,
	result application.Result,
) error {
	_, err := fmt.Fprintf(
		cmd.OutOrStdout(),
		"Conversion successful.\nOutput: %s\n",
		result.OutputPath,
	)

	return err
}

// writeWarning displays a non-fatal conversion warning.
func writeWarning(cmd *cobra.Command, message string) {
	if !strings.HasSuffix(message, ".") {
		message += "."
	}

	fmt.Fprintln(cmd.ErrOrStderr(), "Warning:", message)
}

// handleFlagError classifies CLI flag parsing errors.
func handleFlagError(cmd *cobra.Command, err error) error {
	message := "Invalid flag value."

	switch {
	case strings.HasPrefix(err.Error(), "unknown flag:"):
		message = "Unknown flag."

	case strings.HasPrefix(err.Error(), "unknown shorthand flag:"):
		message = "Unknown flag."

	case strings.Contains(err.Error(), "flag needs an argument: --to"):
		message = "Target format is required."
	}

	return application.NewAppError(
		application.ErrorCategoryRequest,
		message,
		err,
	)
}

// noArguments rejects unexpected positional arguments.
func noArguments(cmd *cobra.Command, args []string) error {
	if len(args) == 0 {
		return nil
	}

	message := "Unexpected arguments."

	if cmd.Name() == "convexfile" {
		message = "Unknown command."
	}

	return application.NewAppError(
		application.ErrorCategoryRequest,
		message,
		nil,
	)
}

// Execute runs the CLI and returns the approved process exit code.
func Execute(ctx context.Context, root *cobra.Command) int {
	var helpError error

	root.SetHelpFunc(func(cmd *cobra.Command, args []string) {
		helpError = writeHelp(cmd)
	})

	err := root.ExecuteContext(ctx)
	if err == nil {
		err = helpError
	}

	if err == nil {
		return ExitSuccess
	}

	var appError *application.AppError

	if !errors.As(err, &appError) {
		if strings.HasPrefix(err.Error(), "unknown command ") {
			appError = application.NewAppError(
				application.ErrorCategoryRequest,
				"Unknown command.",
				err,
			)
		} else {
			appError = application.NewAppError(
				application.ErrorCategoryInternal,
				"An unexpected error occurred.",
				err,
			)
		}
	}

	fmt.Fprintln(root.ErrOrStderr(), "Error:", appError.Message)

	if appError.Category == application.ErrorCategoryRequest {
		return ExitInvalidRequest
	}

	return ExitFailure
}
