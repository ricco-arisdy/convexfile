package application

// Request represents a conversion request from the CLI.
type Request struct {
	SourcePath   string
	TargetFormat string
}
