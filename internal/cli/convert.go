package cli

import (
	"strings"

	"github.com/ricco-arisdy/convexfile/internal/application"
	"github.com/spf13/cobra"
)

// newConvertCommand creates the unified file conversion command.
func newConvertCommand(service *application.Service) *cobra.Command {
	var targets []string

	command := &cobra.Command{
		Use:   "convert <source> --to <format>",
		Short: "Convert a source file to a supported target format.",

		Args: func(cmd *cobra.Command, args []string) error {
			if len(args) == 0 {
				return application.NewAppError(
					application.ErrorCategoryRequest,
					"Source file is required.",
					nil,
				)
			}

			if len(args) != 1 {
				return application.NewAppError(
					application.ErrorCategoryRequest,
					"Exactly one source file is required.",
					nil,
				)
			}

			return nil
		},

		RunE: func(cmd *cobra.Command, args []string) error {
			if len(targets) > 1 {
				return application.NewAppError(
					application.ErrorCategoryRequest,
					"Target format must be specified only once.",
					nil,
				)
			}

			if len(targets) == 0 || strings.TrimSpace(targets[0]) == "" {
				return application.NewAppError(
					application.ErrorCategoryRequest,
					"Target format is required.",
					nil,
				)
			}

			request := application.Request{
				SourcePath:   args[0],
				TargetFormat: targets[0],
			}

			result, err := service.Convert(
				cmd.Context(),
				request,
				func(message string) {
					writeWarning(cmd, message)
				},
			)

			if err != nil {
				return err
			}

			return writeSuccess(cmd, result)

		},
	}

	command.Flags().StringArrayVar(
		&targets,
		"to",
		nil,
		"Target file format (required)",
	)

	command.Flags().Bool(
		"help",
		false,
		"Display help information",
	)

	return command
}
