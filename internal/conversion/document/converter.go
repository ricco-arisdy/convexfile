package document

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf8"

	"github.com/ricco-arisdy/convexfile/internal/conversion"
	"github.com/ricco-arisdy/convexfile/internal/engine"
)

var ErrNoExtractableText = errors.New(
	"PDF does not contain extractable text",
)

const inspectPDFScript = `
import sys
import pymupdf

with pymupdf.open(sys.argv[1]) as pdf:
    if not pdf.is_pdf or pdf.needs_pass or pdf.page_count == 0:
        raise SystemExit(2)

    if not any(page.get_text("text").strip() for page in pdf):
        raise SystemExit(3)
`

const pdfToDocxScript = `
import sys
from pdf2docx import Converter

converter = Converter(sys.argv[1])

try:
    converter.convert(
        sys.argv[2],
        multi_processing=False,
        ignore_page_error=False
    )
finally:
    converter.close()
`
const pdfToTxtScript = `
import sys
import pymupdf

with pymupdf.open(sys.argv[1]) as pdf:
    pages = [
        page.get_text("text").rstrip("\n")
        for page in pdf
    ]

    content = "\n\n".join(pages)

    with open(
        sys.argv[2],
        "w",
        encoding="utf-8",
        newline="\n"
    ) as output:
        output.write(content + "\n")
`

const validateDocxScript = `
import sys
from docx import Document
from docx.oxml.ns import qn

document = Document(sys.argv[1])

has_text = any(
    (node.text or "").strip()
    for node in document.element.body.iter(qn("w:t"))
)

if not has_text:
    raise SystemExit(2)
`

// Converter implements document file conversions.
type Converter struct{}

// Ensure Converter implements the shared conversion interface.
var _ conversion.Converter = (*Converter)(nil)

// NewConverter creates a document converter.
func NewConverter() *Converter {
	return &Converter{}
}

// Convert executes a supported document conversion.
func (c *Converter) Convert(
	ctx context.Context,
	request conversion.ConversionRequest,
) error {
	switch {
	case request.SourceFormat == "pdf" &&
		request.TargetFormat == "docx":

		return c.convertPDFToDOCX(ctx, request)

	case request.SourceFormat == "pdf" &&
		request.TargetFormat == "txt":

		return c.convertPDFToTXT(ctx, request)

	default:
		return fmt.Errorf(
			"unsupported document conversion: %s -> %s",
			request.SourceFormat,
			request.TargetFormat,
		)
	}
}

// convertPDFToTXT extracts PDF text into a temporary TXT output.
func (c *Converter) convertPDFToTXT(
	ctx context.Context,
	request conversion.ConversionRequest,
) error {
	_, err := engine.Run(
		ctx,
		"pymupdf",
		filepath.Dir(request.OutputPath),
		"-I",
		"-B",
		"-c",
		pdfToTxtScript,
		request.InputPath,
		request.OutputPath,
	)

	return err
}

// ValidateTXT verifies that the generated TXT contains
// valid UTF-8 encoded, non-empty text.
func ValidateTXT(
	ctx context.Context,
	outputPath string,
) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	content, err := os.ReadFile(outputPath)
	if err != nil {
		return err
	}

	if !utf8.Valid(content) {
		return errors.New(
			"TXT output contains invalid UTF-8 encoding",
		)
	}

	if strings.TrimSpace(string(content)) == "" {
		return errors.New(
			"TXT output does not contain text",
		)
	}

	return nil
}

// InspectPDF verifies that the source PDF contains extractable text.
func InspectPDF(
	ctx context.Context,
	inputPath string,
) error {
	dependency, err := engine.ResolveDependency("python")
	if err != nil {
		return err
	}

	result, err := engine.Run(
		ctx,
		"pymupdf",
		filepath.Dir(dependency.ExecutablePath),
		"-I",
		"-B",
		"-c",
		inspectPDFScript,
		inputPath,
	)

	if err != nil {
		if result.ExitCode == 3 {
			return ErrNoExtractableText
		}

		return err
	}

	return nil
}

// convertPDFToDOCX converts a PDF into a temporary DOCX output.
func (c *Converter) convertPDFToDOCX(
	ctx context.Context,
	request conversion.ConversionRequest,
) error {
	_, err := engine.Run(
		ctx,
		"pdf2docx",
		filepath.Dir(request.OutputPath),
		"-I",
		"-B",
		"-c",
		pdfToDocxScript,
		request.InputPath,
		request.OutputPath,
	)

	return err
}

// ValidateDOCX verifies that the generated DOCX is readable
// and contains extractable document text.
func ValidateDOCX(
	ctx context.Context,
	outputPath string,
) error {
	_, err := engine.Run(
		ctx,
		"python",
		filepath.Dir(outputPath),
		"-I",
		"-B",
		"-c",
		validateDocxScript,
		outputPath,
	)

	return err
}
