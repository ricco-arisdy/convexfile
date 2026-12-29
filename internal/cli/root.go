package cli

import (
	"fmt"

	"github.com/ricco-arisdy/convexfile/internal/application"
	"github.com/spf13/cobra"
)

// NewRootCommand creates the root command for ConvexFile.
func NewRootCommand(service *application.Service) *cobra.Command {
	root := &cobra.Command{
		Use:                "convexfile",
		Short:              "Change the format. Preserve the quality.",
		Long:               "ConvexFile is a developer-first, offline command-line file conversion tool.",
		Version:            applicationVersion,
		Args:               noArguments,
		SilenceUsage:       true,
		SilenceErrors:      true,
		DisableSuggestions: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			return writeHelp(cmd)
		},
	}

	root.CompletionOptions.DisableDefaultCmd = true
	root.SetFlagErrorFunc(handleFlagError)

	root.Flags().Bool("help", false, "Display help information")
	root.Flags().Bool("version", false, "Display application version")

	root.SetVersionTemplate("ConvexFile v{{.Version}}\n")

	root.SetHelpFunc(func(cmd *cobra.Command, args []string) {
		_ = writeHelp(cmd)
	})

	root.AddCommand(
		newConvertCommand(service),
		newFormatsCommand(service),
		newVersionCommand(),
	)

	root.SetHelpCommand(newHelpCommand(root))

	return root
}

// newHelpCommand displays help for the root or a supported command.
func newHelpCommand(root *cobra.Command) *cobra.Command {
	command := &cobra.Command{
		Use:   "help [command]",
		Short: "Display general or command-specific help.",
		Args: func(cmd *cobra.Command, args []string) error {
			if len(args) > 1 {
				return application.NewAppError(
					application.ErrorCategoryRequest,
					"Unexpected arguments.",
					nil,
				)
			}

			return nil
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) == 0 {
				return writeHelp(root)
			}

			for _, child := range root.Commands() {
				if child.Name() == args[0] && !child.Hidden {
					return writeHelp(child)
				}
			}

			return application.NewAppError(
				application.ErrorCategoryRequest,
				"Unknown command.",
				fmt.Errorf("unknown help target: %s", args[0]),
			)
		},
	}

	command.Flags().Bool("help", false, "Display help information")

	return command
}

// writeHelp renders the approved command-specific help information.
func writeHelp(cmd *cobra.Command) error {
	var content string

	switch cmd.Name() {
	case "convert":
		content = `Convert a file to another supported format.

Usage:
  convexfile convert <source> --to <format>

Arguments:
  source      Path to the source file

Flags:
  --to        Target format (required)
  --help      Display help information

Examples:
  convexfile convert logo.png --to webp
  convexfile convert config.json --to yaml

Use "convexfile formats" to view supported conversions.
`

	case "formats":
		content = `Display supported conversion directions.

Usage:
  convexfile formats

Flags:
  --help      Display help information
`

	case "version":
		content = `Display the current application version.

Usage:
  convexfile version

Flags:
  --help      Display help information
`

	case "help":
		content = `Display general or command-specific help.

Usage:
  convexfile help [command]

Arguments:
  command     Name of a supported command (optional)

Flags:
  --help      Display help information
`

	default:
		content = `ConvexFile

Change the format. Preserve the quality.

Usage:
  convexfile [command]

Available Commands:
  convert     Convert a file to another format
  formats     Display supported conversions
  help        Display help information
  version     Display application version

Flags:
  --help      Display help information
  --version   Display application version

Example:
  convexfile convert logo.png --to webp

Use "convexfile help [command]" for more information.
`
	}

	_, err := fmt.Fprint(cmd.OutOrStdout(), content)
	return err
}
