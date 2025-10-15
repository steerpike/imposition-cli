package imposition

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	"github.com/samdwyer/imposition-cli/internal/errors"
	"github.com/samdwyer/imposition-cli/internal/pdf"
	"github.com/samdwyer/imposition-cli/internal/telemetry"
)

// PDFLayoutProcessor handles creating imposed PDFs from page mappings
type PDFLayoutProcessor struct {
	inputPath  string
	outputPath string
	mappings   []PageMapping
}

// NewPDFLayoutProcessor creates a new PDF layout processor
func NewPDFLayoutProcessor(inputPath, outputPath string, mappings []PageMapping) *PDFLayoutProcessor {
	return &PDFLayoutProcessor{
		inputPath:  inputPath,
		outputPath: outputPath,
		mappings:   mappings,
	}
}

// CreateImposedPDF creates a new PDF with pages arranged according to the mappings
func (plp *PDFLayoutProcessor) CreateImposedPDF() error {
	_, span := telemetry.StartOperation(context.Background(), "imposition.create_imposed_pdf")
	defer telemetry.FinishOperation(span, nil)

	logger := telemetry.Logger.WithFields(map[string]interface{}{
		"input":       plp.inputPath,
		"output":      plp.outputPath,
		"sheet_count": len(plp.mappings),
	})

	logger.Debug("Creating imposed PDF with proper page layout")

	// For Phase 4 MVP, we'll create a simpler implementation that:
	// 1. Extracts individual pages
	// 2. Creates sheets with proper page arrangement
	// 3. Combines sheets into final PDF

	// For now, let's create a simplified version that extracts pages in the correct order
	// Full page positioning will be implemented in the next iteration

	err := plp.createSimplifiedImposition()
	if err != nil {
		return errors.NewImpositionError("create_imposed", plp.outputPath,
			"failed to create imposed PDF", err)
	}

	logger.Info("Successfully created imposed PDF")
	return nil
}

// createSimplifiedImposition creates a PDF with pages in bookbinding order
func (plp *PDFLayoutProcessor) createSimplifiedImposition() error {
	// Extract all unique pages in the order they appear in the mappings
	pageOrder := plp.extractPageOrder()

	if len(pageOrder) == 0 {
		return fmt.Errorf("no pages to process in mappings")
	}

	// Create output directory if needed
	outputDir := filepath.Dir(plp.outputPath)
	if err := os.MkdirAll(outputDir, 0755); err != nil {
		return fmt.Errorf("failed to create output directory: %w", err)
	}

	// Use PDF processor to extract pages in the correct bookbinding order
	processor := pdf.NewPDFProcessor(plp.inputPath, plp.outputPath)
	if err := processor.Load(); err != nil {
		return fmt.Errorf("failed to load input PDF: %w", err)
	}

	// Create output PDF with pages in bookbinding order
	if err := processor.CreateOutput(nil, pageOrder); err != nil {
		return fmt.Errorf("failed to create output PDF: %w", err)
	}

	return nil
}

// extractPageOrder extracts the page numbers in the order they should appear
// in the imposed PDF based on the mappings
func (plp *PDFLayoutProcessor) extractPageOrder() []int {
	var pageOrder []int

	for _, mapping := range plp.mappings {
		// Add front side pages
		for _, pos := range mapping.Front.Pages {
			if pos.SourcePage > 0 && !pos.IsBlank {
				pageOrder = append(pageOrder, pos.SourcePage)
			}
		}

		// Add back side pages (if any)
		for _, pos := range mapping.Back.Pages {
			if pos.SourcePage > 0 && !pos.IsBlank {
				pageOrder = append(pageOrder, pos.SourcePage)
			}
		}
	}

	return pageOrder
}

// Future enhancement: CreateAdvancedImposition will handle full page positioning
// This will include:
// - Page scaling and rotation
// - Proper positioning on sheets
// - Multiple pages per sheet
// - Crop marks and registration guides
func (plp *PDFLayoutProcessor) CreateAdvancedImposition() error {
	// TODO: Implement full page positioning and scaling
	// This will require more complex PDF manipulation:
	// 1. Create blank sheets of target paper size
	// 2. Position and scale pages according to mappings
	// 3. Handle page rotation for proper bookbinding
	// 4. Add crop marks and registration guides
	// 5. Combine all sheets into final PDF

	return fmt.Errorf("advanced imposition not yet implemented")
}
