package cli

import (
	"fmt"

	"github.com/spf13/cobra"
)

// applicationVersion defines the target application version.
const applicationVersion = "1.0.0"

// newVersionCommand displays the current application version.
func newVersionCommand() *cobra.Command {
	command := &cobra.Command{
		Use:   "version",
		Short: "Display the current application version.",
		Args:  noArguments,
		RunE: func(cmd *cobra.Command, args []string) error {
			_, err := fmt.Fprintf(
				cmd.OutOrStdout(),
				"ConvexFile v%s\n",
				applicationVersion,
			)

			return err
		},
	}

	command.Flags().Bool("help", false, "Display help information")

	return command
}
