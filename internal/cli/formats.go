package cli

import (
	"fmt"
	"strings"

	"github.com/ricco-arisdy/convexfile/internal/application"
	"github.com/spf13/cobra"
)

// newFormatsCommand displays the approved conversion matrix.
func newFormatsCommand(service *application.Service) *cobra.Command {
	command := &cobra.Command{
		Use:   "formats",
		Short: "Display supported conversion directions.",
		Args:  noArguments,
		RunE: func(cmd *cobra.Command, args []string) error {
			routes := service.Routes()

			categories := []struct {
				module string
				label  string
			}{
				{"image", "Image"},
				{"vector", "Vector"},
				{"icon", "Icon"},
				{"structured", "Structured Data"},
				{"document", "Document"},
				{"spreadsheet", "Spreadsheet"},
			}

			type routeKey struct {
				module string
				source string
				target string
			}

			available := make(map[routeKey]bool)
			displayed := make(map[routeKey]bool)
			uniqueFormats := make(map[string]bool)

			for _, route := range routes {
				available[routeKey{
					module: route.Module,
					source: route.SourceFormat,
					target: route.TargetFormat,
				}] = true

				uniqueFormats[route.SourceFormat] = true
				uniqueFormats[route.TargetFormat] = true
			}

			var output strings.Builder
			pairCount := 0

			fmt.Fprintln(&output, "Supported Conversions")

			for _, category := range categories {
				directionCount := 0

				for _, route := range routes {
					if route.Module == category.module {
						directionCount++
					}
				}

				fmt.Fprintf(
					&output,
					"\n%s (%d directions)\n",
					category.label,
					directionCount,
				)

				for _, route := range routes {
					if route.Module != category.module {
						continue
					}

					key := routeKey{
						module: route.Module,
						source: route.SourceFormat,
						target: route.TargetFormat,
					}

					if displayed[key] {
						continue
					}

					reverse := routeKey{
						module: route.Module,
						source: route.TargetFormat,
						target: route.SourceFormat,
					}

					arrow := "->"

					if route.Bidirectional && available[reverse] {
						arrow = "<->"
						displayed[reverse] = true
					}

					fmt.Fprintf(
						&output,
						"  %s %s %s\n",
						strings.ToUpper(route.SourceFormat),
						arrow,
						strings.ToUpper(route.TargetFormat),
					)

					displayed[key] = true
					pairCount++
				}
			}

			fmt.Fprintln(&output, "\nLegend:")
			fmt.Fprintln(&output, "  <->  Bidirectional conversion")
			fmt.Fprintln(&output, "  ->   Unidirectional conversion")

			fmt.Fprintf(&output, "\nTotal formats: %d\n", len(uniqueFormats))
			fmt.Fprintf(&output, "Total conversion pairs: %d\n", pairCount)
			fmt.Fprintf(&output, "Total conversion directions: %d\n", len(routes))

			fmt.Fprintln(
				&output,
				"\nAvailability depends on required local dependencies.",
			)

			_, err := fmt.Fprint(cmd.OutOrStdout(), output.String())
			return err
		},
	}

	command.Flags().Bool("help", false, "Display help information")

	return command
}
