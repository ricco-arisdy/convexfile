package application

import "fmt"

// QualityClassification represents a quality or data loss category.
type QualityClassification string

const (
	NoKnownMaterialLoss QualityClassification = "QL-01"
	ExpectedQualityLoss QualityClassification = "QL-02"
	UnacceptableLoss    QualityClassification = "QL-03"
)

// QualityFinding represents a known quality or data limitation.
type QualityFinding struct {
	Classification QualityClassification
	Message        string
}

// QualityAssessment contains the current quality classification
// and applicable non-fatal warnings.
type QualityAssessment struct {
	Classification QualityClassification
	Warnings       []string
}

// AssessQuality evaluates known route limitations and findings
// obtained from source-specific inspection.
func AssessQuality(
	request ResolvedRequest,
	findings ...QualityFinding,
) (QualityAssessment, error) {
	assessment := QualityAssessment{
		Classification: NoKnownMaterialLoss,
	}

	addWarning := func(message string) {
		assessment.Classification = ExpectedQualityLoss
		assessment.Warnings = append(assessment.Warnings, message)
	}

	source := request.SourceFormat
	target := request.TargetFormat

	// JPEG uses lossy encoding.
	if target == "jpg" {
		addWarning("JPEG uses lossy compression.")
	}

	// Raster-to-vector conversion involves approximation.
	if (source == "png" || source == "jpg") && target == "svg" {
		addWarning("Vector tracing may not exactly reproduce the original image.")
	}

	// Raster outputs cannot retain vector scalability.
	if source == "svg" && (target == "png" || target == "jpg" || target == "webp") {
		addWarning("Raster output does not preserve vector scalability.")
	}

	// PDF reconstruction may change document layout.
	if source == "pdf" && target == "docx" {
		addWarning("Document layout and formatting may change.")
	}

	// Plain text cannot represent rich document formatting.
	if (source == "docx" || source == "pdf") && target == "txt" {
		addWarning("Plain text does not preserve document formatting.")
	}

	// JSON and XML use different structural representations.
	if (source == "json" && target == "xml") ||
		(source == "xml" && target == "json") {
		addWarning("Some data types or structures may not be representable in the target format.")
	}

	// Markdown cannot preserve every HTML formatting feature.
	if source == "html" && target == "md" {
		addWarning("Some HTML features and formatting may not be preserved.")
	}

	// Tabular data formats cannot preserve all workbook properties.
	if source == "xlsx" && (target == "csv" || target == "json") {
		addWarning("The target format cannot preserve all workbook formatting and properties.")
	}

	// PDF is a rendered representation of spreadsheet content.
	if source == "xlsx" && target == "pdf" {
		addWarning("PDF output does not preserve editable spreadsheet data.")
	}

	// Evaluate findings specific to the source content.
	for _, finding := range findings {
		switch finding.Classification {
		case NoKnownMaterialLoss:
			continue

		case ExpectedQualityLoss:
			addWarning(finding.Message)

		case UnacceptableLoss:
			assessment.Classification = UnacceptableLoss

			return assessment, fmt.Errorf(
				"unacceptable quality or data loss: %s",
				finding.Message,
			)

		default:
			return assessment, fmt.Errorf(
				"invalid quality classification",
			)
		}
	}

	return assessment, nil
}
