package conversion

import "context"

// Converter defines the shared interface for conversion modules.
type Converter interface {
	Convert(ctx context.Context, request ConversionRequest) error
}

// ConversionRequest contains the parameters required by a converter.
type ConversionRequest struct {
	InputPath     string
	OutputPath    string
	SourceFormat  string
	TargetFormat  string
	ReportWarning func(string)
}
