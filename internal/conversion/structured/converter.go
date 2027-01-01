package structured

import (
	"context"
	"fmt"
	"os"

	"github.com/ricco-arisdy/convexfile/internal/conversion"
)

// Converter implements structured data conversions.
type Converter struct{}

var _ conversion.Converter = (*Converter)(nil)

// NewConverter creates a structured data converter.
func NewConverter() *Converter {
	return &Converter{}
}

// Convert executes a supported structured data conversion.
func (c *Converter) Convert(
	ctx context.Context,
	request conversion.ConversionRequest,
) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	if !isSupportedDirection(
		request.SourceFormat,
		request.TargetFormat,
	) {
		return fmt.Errorf(
			"unsupported structured data conversion: %s -> %s",
			request.SourceFormat,
			request.TargetFormat,
		)
	}

	value, err := decodeSource(
		request.InputPath,
		request.SourceFormat,
	)
	if err != nil {
		return err
	}

	content, err := encodeTarget(
		value,
		request.TargetFormat,
	)
	if err != nil {
		return err
	}

	if err := ctx.Err(); err != nil {
		return err
	}

	return os.WriteFile(
		request.OutputPath,
		content,
		0600,
	)
}

// InspectSource verifies source validity and target compatibility.
func InspectSource(
	ctx context.Context,
	request conversion.ConversionRequest,
) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	if !isSupportedDirection(
		request.SourceFormat,
		request.TargetFormat,
	) {
		return fmt.Errorf(
			"unsupported structured data conversion",
		)
	}

	value, err := decodeSource(
		request.InputPath,
		request.SourceFormat,
	)
	if err != nil {
		return err
	}

	_, err = encodeTarget(
		value,
		request.TargetFormat,
	)

	return err
}

// ValidateOutput verifies that generated structured data is readable.
func ValidateOutput(
	ctx context.Context,
	outputPath string,
	targetFormat string,
) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	_, err := decodeSource(
		outputPath,
		targetFormat,
	)

	return err
}

// isSupportedDirection checks implemented conversion directions.
func isSupportedDirection(
	sourceFormat string,
	targetFormat string,
) bool {
	switch sourceFormat {
	case "json":
		return targetFormat == "yaml" ||
			targetFormat == "xml" ||
			targetFormat == "csv" ||
			targetFormat == "toml"

	case "yaml":
		return targetFormat == "json" ||
			targetFormat == "toml"

	case "toml":
		return targetFormat == "json" ||
			targetFormat == "yaml"

	case "xml", "csv":
		return targetFormat == "json"

	default:
		return false
	}
}

// decodeSource reads and parses a structured data file.
func decodeSource(
	inputPath string,
	sourceFormat string,
) (any, error) {
	content, err := os.ReadFile(inputPath)
	if err != nil {
		return nil, err
	}

	switch sourceFormat {
	case "json":
		return decodeJSON(content)

	case "yaml":
		return decodeYAML(content)

	case "xml":
		return decodeXML(content)

	case "csv":
		return decodeCSV(content)

	case "toml":
		return decodeTOML(content)

	default:
		return nil, fmt.Errorf(
			"unsupported source format: %s",
			sourceFormat,
		)
	}
}

// encodeTarget serializes data into the requested target format.
func encodeTarget(
	value any,
	targetFormat string,
) ([]byte, error) {
	switch targetFormat {
	case "json":
		return encodeJSON(value)

	case "yaml":
		return encodeYAML(value)

	case "xml":
		return encodeXML(value)

	case "csv":
		return encodeCSV(value)

	case "toml":
		return encodeTOML(value)

	default:
		return nil, fmt.Errorf(
			"unsupported target format: %s",
			targetFormat,
		)
	}
}
