package pdf

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/pdfcpu/pdfcpu/pkg/api"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/model"
	"github.com/samdwyer/imposition-cli/internal/errors"
	"github.com/samdwyer/imposition-cli/internal/telemetry"
)

// PDFProcessor handles PDF manipulation operations
type PDFProcessor struct {
	inputPath  string
	outputPath string
	context    *model.Context
}

// NewPDFProcessor creates a new PDF processor
func NewPDFProcessor(inputPath, outputPath string) *PDFProcessor {
	return &PDFProcessor{
		inputPath:  inputPath,
		outputPath: outputPath,
	}
}

// Load reads and validates the input PDF
func (p *PDFProcessor) Load() error {
	_, span := telemetry.StartOperation(context.Background(), "pdf.load")
	defer telemetry.FinishOperation(span, nil)

	// First validate the PDF
	if err := QuickValidate(p.inputPath); err != nil {
		return err
	}

	// Load the PDF context
	pdfCtx, err := api.ReadContextFile(p.inputPath)
	if err != nil {
		return errors.NewImpositionError("load", p.inputPath, "failed to load PDF", err)
	}

	p.context = pdfCtx
	return nil
}

// GetPageCount returns the number of pages in the loaded PDF
func (p *PDFProcessor) GetPageCount() int {
	if p.context == nil {
		return 0
	}
	return p.context.PageCount
}

// ExtractPage extracts a single page from the PDF
func (p *PDFProcessor) ExtractPage(pageNum int) (*model.Context, error) {
	_, span := telemetry.StartOperation(context.Background(), "pdf.extract_page")
	defer telemetry.FinishOperation(span, nil)

	if p.context == nil {
		return nil, errors.NewImpositionError("extract", p.inputPath, "PDF not loaded", errors.ErrInvalidPDF)
	}

	if pageNum < 1 || pageNum > p.context.PageCount {
		return nil, errors.NewImpositionError("extract", p.inputPath,
			fmt.Sprintf("page number %d out of range (1-%d)", pageNum, p.context.PageCount),
			errors.ErrInvalidPageCount)
	}

	// Extract the specific page - this is a simplified approach
	// In a full implementation, we'd create a new context with just this page
	// For now, we'll return the full context and let the caller handle page selection
	return p.context, nil
}

// ExtractPageRange extracts a range of pages from the PDF
func (p *PDFProcessor) ExtractPageRange(startPage, endPage int) (*model.Context, error) {
	_, span := telemetry.StartOperation(context.Background(), "pdf.extract_range")
	defer telemetry.FinishOperation(span, nil)

	if p.context == nil {
		return nil, errors.NewImpositionError("extract", p.inputPath, "PDF not loaded", errors.ErrInvalidPDF)
	}

	if startPage < 1 || endPage > p.context.PageCount || startPage > endPage {
		return nil, errors.NewImpositionError("extract", p.inputPath,
			fmt.Sprintf("invalid page range %d-%d for PDF with %d pages", startPage, endPage, p.context.PageCount),
			errors.ErrInvalidPageCount)
	}

	// For now, return the full context - actual page extraction would be more complex
	return p.context, nil
}

// CreateOutput saves the PDF context to the output path
func (p *PDFProcessor) CreateOutput(ctx *model.Context, pages []int) error {
	_, span := telemetry.StartOperation(context.Background(), "pdf.create_output")
	defer telemetry.FinishOperation(span, nil)

	if p.context == nil {
		return errors.NewImpositionError("create", p.outputPath, "no PDF context available", errors.ErrInvalidPDF)
	}

	// Ensure output directory exists
	outputDir := filepath.Dir(p.outputPath)
	if err := ensureDir(outputDir); err != nil {
		return errors.NewImpositionError("create", p.outputPath, "failed to create output directory", err)
	}

	// For now, this is a placeholder - actual page reordering would happen here
	// We'll implement the full imposition logic in Phase 3

	// Simple page selection (if pages are specified)
	if len(pages) > 0 {
		// Convert page numbers to 1-based string format for pdfcpu
		pageSelection := make([]string, len(pages))
		for i, pageNum := range pages {
			pageSelection[i] = fmt.Sprintf("%d", pageNum)
		}

		// Create new PDF with only selected pages using TrimFile
		err := api.TrimFile(p.inputPath, p.outputPath, pageSelection, nil)
		if err != nil {
			return errors.NewImpositionError("create", p.outputPath, "failed to extract pages", err)
		}
	} else {
		// Just copy the entire PDF
		err := api.OptimizeFile(p.inputPath, p.outputPath, nil)
		if err != nil {
			return errors.NewImpositionError("create", p.outputPath, "failed to create output PDF", err)
		}
	}

	return nil
}

// Merge combines multiple PDFs into one
func Merge(inputPaths []string, outputPath string) error {
	_, span := telemetry.StartOperation(context.Background(), "pdf.merge")
	defer telemetry.FinishOperation(span, nil)

	if len(inputPaths) == 0 {
		return errors.NewImpositionError("merge", outputPath, "no input files provided", errors.ErrMissingInputFile)
	}

	// Ensure output directory exists
	outputDir := filepath.Dir(outputPath)
	if err := ensureDir(outputDir); err != nil {
		return errors.NewImpositionError("merge", outputPath, "failed to create output directory", err)
	}

	// Use pdfcpu to merge PDFs
	err := api.MergeAppendFile(inputPaths, outputPath, false, nil)
	if err != nil {
		return errors.NewImpositionError("merge", outputPath, "failed to merge PDFs", err)
	}

	return nil
}

// Split divides a PDF into separate files
func Split(inputPath, outputDir string) ([]string, error) {
	_, span := telemetry.StartOperation(context.Background(), "pdf.split")
	defer telemetry.FinishOperation(span, nil)

	// Validate input
	if err := QuickValidate(inputPath); err != nil {
		return nil, err
	}

	// Ensure output directory exists
	if err := ensureDir(outputDir); err != nil {
		return nil, errors.NewImpositionError("split", outputDir, "failed to create output directory", err)
	}

	// Get page count to determine output files
	pageCount, err := GetPageCount(inputPath)
	if err != nil {
		return nil, err
	}

	// Split into individual pages
	baseFileName := strings.TrimSuffix(filepath.Base(inputPath), filepath.Ext(inputPath))
	outputFiles := make([]string, 0, pageCount)

	for i := 1; i <= pageCount; i++ {
		outputFile := filepath.Join(outputDir, fmt.Sprintf("%s-page-%03d.pdf", baseFileName, i))
		err := api.ExtractPagesFile(inputPath, outputFile, []string{fmt.Sprintf("%d", i)}, nil)
		if err != nil {
			return nil, errors.NewImpositionError("split", outputFile, "failed to extract page", err)
		}
		outputFiles = append(outputFiles, outputFile)
	}

	return outputFiles, nil
}

// ensureDir creates a directory if it doesn't exist
func ensureDir(dir string) error {
	// Use standard library for directory creation
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("failed to create directory: %w", err)
	}
	return nil
}
