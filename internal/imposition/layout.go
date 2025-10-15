package imposition

import (
	"context"
	"fmt"

	"github.com/samdwyer/imposition-cli/internal/errors"
	"github.com/samdwyer/imposition-cli/internal/telemetry"
)

// LayoutEngine handles page positioning and reordering for bookbinding
type LayoutEngine struct {
	scheme     ImpositionScheme
	paperSize  PaperSize
	margins    float64
	pageWidth  float64
	pageHeight float64
}

// NewLayoutEngine creates a new layout engine
func NewLayoutEngine(scheme ImpositionScheme, paperSize PaperSize, margins float64) *LayoutEngine {
	return &LayoutEngine{
		scheme:    scheme,
		paperSize: paperSize,
		margins:   margins,
	}
}

// CalculateLayout creates the proper page arrangement for bookbinding
func (le *LayoutEngine) CalculateLayout(sigInfo SignatureInfo) ([]PageMapping, error) {
	_, span := telemetry.StartOperation(context.Background(), "layout.calculate")
	defer telemetry.FinishOperation(span, nil)

	totalPages := sigInfo.PageCount + sigInfo.BlankPages

	// Add span attributes for debugging
	telemetry.RecordMetric(context.Background(), "layout.pages_total", float64(totalPages), map[string]string{
		"scheme":       string(le.scheme),
		"signature_id": sigInfo.ID,
	})

	// Calculate page dimensions based on scheme
	le.calculatePageDimensions()

	switch le.scheme {
	case Scheme2Up:
		return le.layout2Up(sigInfo, totalPages)
	case Scheme4Up:
		return le.layout4Up(sigInfo, totalPages)
	case Scheme8Up:
		return le.layout8Up(sigInfo, totalPages)
	case Scheme16Up:
		return le.layout16Up(sigInfo, totalPages)
	case Scheme32Up:
		return le.layout32Up(sigInfo, totalPages)
	default:
		return nil, errors.NewImpositionError("layout", "",
			fmt.Sprintf("unsupported imposition scheme: %s", le.scheme),
			errors.ErrInvalidScheme)
	}
}

// calculatePageDimensions calculates the size and spacing for pages based on scheme
func (le *LayoutEngine) calculatePageDimensions() {
	switch le.scheme {
	case Scheme2Up:
		// 2-up: side by side (1x2 layout)
		le.pageWidth = (le.paperSize.Width - 3*le.margins) / 2
		le.pageHeight = le.paperSize.Height - 2*le.margins
	case Scheme4Up:
		// 4-up: 2x2 layout
		le.pageWidth = (le.paperSize.Width - 3*le.margins) / 2
		le.pageHeight = (le.paperSize.Height - 3*le.margins) / 2
	case Scheme8Up, Scheme16Up, Scheme32Up:
		// Higher schemes: still 2x2 per sheet, multiple sheets
		le.pageWidth = (le.paperSize.Width - 3*le.margins) / 2
		le.pageHeight = (le.paperSize.Height - 3*le.margins) / 2
	}
}

// layout2Up creates 2-up layout (simple duplex booklet)
func (le *LayoutEngine) layout2Up(sigInfo SignatureInfo, totalPages int) ([]PageMapping, error) {
	if totalPages%4 != 0 {
		return nil, fmt.Errorf("2-up requires page count to be multiple of 4, got %d", totalPages)
	}

	sheets := totalPages / 4
	mappings := make([]PageMapping, sheets)

	for sheet := 0; sheet < sheets; sheet++ {
		// For 2-up booklet, pages are arranged so that when folded:
		// - Reading order is maintained
		// - Sheets are nested inside each other

		// Calculate which pages go on this sheet
		outerLeft := totalPages - (sheet * 2)      // Last page on this sheet
		outerRight := (sheet * 2) + 1              // First page on this sheet
		innerLeft := (sheet * 2) + 2               // Second page on this sheet
		innerRight := totalPages - (sheet * 2) - 1 // Second-to-last page on this sheet

		mappings[sheet] = PageMapping{
			SheetNumber: sheet + 1,
			Front: SheetSide{
				Pages: []PagePosition{
					// Left position: outer left page
					{
						SourcePage: le.getPageNumber(sigInfo, outerLeft),
						X:          le.margins,
						Y:          le.margins,
						Width:      le.pageWidth,
						Height:     le.pageHeight,
						Rotation:   0,
						IsBlank:    le.isBlankPage(sigInfo, outerLeft),
					},
					// Right position: outer right page
					{
						SourcePage: le.getPageNumber(sigInfo, outerRight),
						X:          le.margins + le.pageWidth,
						Y:          le.margins,
						Width:      le.pageWidth,
						Height:     le.pageHeight,
						Rotation:   0,
						IsBlank:    le.isBlankPage(sigInfo, outerRight),
					},
				},
			},
			Back: SheetSide{
				Pages: []PagePosition{
					// Left position: inner left page (printed upside down relative to front)
					{
						SourcePage: le.getPageNumber(sigInfo, innerLeft),
						X:          le.margins + le.pageWidth,
						Y:          le.margins,
						Width:      le.pageWidth,
						Height:     le.pageHeight,
						Rotation:   180,
						IsBlank:    le.isBlankPage(sigInfo, innerLeft),
					},
					// Right position: inner right page (printed upside down relative to front)
					{
						SourcePage: le.getPageNumber(sigInfo, innerRight),
						X:          le.margins,
						Y:          le.margins,
						Width:      le.pageWidth,
						Height:     le.pageHeight,
						Rotation:   180,
						IsBlank:    le.isBlankPage(sigInfo, innerRight),
					},
				},
			},
		}
	}

	return mappings, nil
}

// layout4Up creates 4-up layout (single fold booklet)
func (le *LayoutEngine) layout4Up(sigInfo SignatureInfo, totalPages int) ([]PageMapping, error) {
	if totalPages%4 != 0 {
		return nil, fmt.Errorf("4-up requires page count to be multiple of 4, got %d", totalPages)
	}

	sheets := totalPages / 4
	mappings := make([]PageMapping, sheets)

	for sheet := 0; sheet < sheets; sheet++ {
		// 4-up layout: arrange 4 pages on one sheet for single fold
		// When folded once, creates a 4-page booklet

		basePageNum := sheet * 4

		// Page arrangement for bookbinding (when folded creates proper reading order):
		// Front: [4] [1]  (top row)
		//        [3] [2]  (bottom row)
		// After folding: 1-2 | 3-4 (reading order)

		mappings[sheet] = PageMapping{
			SheetNumber: sheet + 1,
			Front: SheetSide{
				Pages: []PagePosition{
					// Top left: page 4 of this signature
					{
						SourcePage: le.getPageNumber(sigInfo, basePageNum+4),
						X:          le.margins,
						Y:          le.margins + le.pageHeight,
						Width:      le.pageWidth,
						Height:     le.pageHeight,
						Rotation:   0,
						IsBlank:    le.isBlankPage(sigInfo, basePageNum+4),
					},
					// Top right: page 1 of this signature
					{
						SourcePage: le.getPageNumber(sigInfo, basePageNum+1),
						X:          le.margins + le.pageWidth,
						Y:          le.margins + le.pageHeight,
						Width:      le.pageWidth,
						Height:     le.pageHeight,
						Rotation:   0,
						IsBlank:    le.isBlankPage(sigInfo, basePageNum+1),
					},
					// Bottom left: page 3 of this signature
					{
						SourcePage: le.getPageNumber(sigInfo, basePageNum+3),
						X:          le.margins,
						Y:          le.margins,
						Width:      le.pageWidth,
						Height:     le.pageHeight,
						Rotation:   0,
						IsBlank:    le.isBlankPage(sigInfo, basePageNum+3),
					},
					// Bottom right: page 2 of this signature
					{
						SourcePage: le.getPageNumber(sigInfo, basePageNum+2),
						X:          le.margins + le.pageWidth,
						Y:          le.margins,
						Width:      le.pageWidth,
						Height:     le.pageHeight,
						Rotation:   0,
						IsBlank:    le.isBlankPage(sigInfo, basePageNum+2),
					},
				},
			},
			// 4-up is typically single-sided, but back can be left empty for duplex printers
		}
	}

	return mappings, nil
}

// layout8Up creates 8-up layout (standard bookbinding signature)
func (le *LayoutEngine) layout8Up(sigInfo SignatureInfo, totalPages int) ([]PageMapping, error) {
	if totalPages%8 != 0 {
		return nil, fmt.Errorf("8-up requires page count to be multiple of 8, got %d", totalPages)
	}

	signatures := totalPages / 8
	mappings := make([]PageMapping, 0)

	for sig := 0; sig < signatures; sig++ {
		// 8-up layout creates a proper bookbinding signature with 2 nested sheets
		// Each sheet has 4 pages (2x2 layout) front and back
		basePageNum := sig * 8

		// Sheet 1 (outer sheet): contains pages 8,1,2,7
		mappings = append(mappings, PageMapping{
			SheetNumber: sig*2 + 1,
			Front: SheetSide{
				Pages: []PagePosition{
					// Top left: page 8 (last page of signature)
					{
						SourcePage: le.getPageNumber(sigInfo, basePageNum+8),
						X:          le.margins,
						Y:          le.margins + le.pageHeight,
						Width:      le.pageWidth,
						Height:     le.pageHeight,
						Rotation:   0,
						IsBlank:    le.isBlankPage(sigInfo, basePageNum+8),
					},
					// Top right: page 1 (first page of signature)
					{
						SourcePage: le.getPageNumber(sigInfo, basePageNum+1),
						X:          le.margins + le.pageWidth,
						Y:          le.margins + le.pageHeight,
						Width:      le.pageWidth,
						Height:     le.pageHeight,
						Rotation:   0,
						IsBlank:    le.isBlankPage(sigInfo, basePageNum+1),
					},
				},
			},
			Back: SheetSide{
				Pages: []PagePosition{
					// Top left: page 2 (second page, when flipped)
					{
						SourcePage: le.getPageNumber(sigInfo, basePageNum+2),
						X:          le.margins + le.pageWidth,
						Y:          le.margins + le.pageHeight,
						Width:      le.pageWidth,
						Height:     le.pageHeight,
						Rotation:   180,
						IsBlank:    le.isBlankPage(sigInfo, basePageNum+2),
					},
					// Top right: page 7 (seventh page, when flipped)
					{
						SourcePage: le.getPageNumber(sigInfo, basePageNum+7),
						X:          le.margins,
						Y:          le.margins + le.pageHeight,
						Width:      le.pageWidth,
						Height:     le.pageHeight,
						Rotation:   180,
						IsBlank:    le.isBlankPage(sigInfo, basePageNum+7),
					},
				},
			},
		})

		// Sheet 2 (inner sheet): contains pages 6,3,4,5
		mappings = append(mappings, PageMapping{
			SheetNumber: sig*2 + 2,
			Front: SheetSide{
				Pages: []PagePosition{
					// Top left: page 6
					{
						SourcePage: le.getPageNumber(sigInfo, basePageNum+6),
						X:          le.margins,
						Y:          le.margins + le.pageHeight,
						Width:      le.pageWidth,
						Height:     le.pageHeight,
						Rotation:   0,
						IsBlank:    le.isBlankPage(sigInfo, basePageNum+6),
					},
					// Top right: page 3
					{
						SourcePage: le.getPageNumber(sigInfo, basePageNum+3),
						X:          le.margins + le.pageWidth,
						Y:          le.margins + le.pageHeight,
						Width:      le.pageWidth,
						Height:     le.pageHeight,
						Rotation:   0,
						IsBlank:    le.isBlankPage(sigInfo, basePageNum+3),
					},
				},
			},
			Back: SheetSide{
				Pages: []PagePosition{
					// Top left: page 4 (when flipped)
					{
						SourcePage: le.getPageNumber(sigInfo, basePageNum+4),
						X:          le.margins + le.pageWidth,
						Y:          le.margins + le.pageHeight,
						Width:      le.pageWidth,
						Height:     le.pageHeight,
						Rotation:   180,
						IsBlank:    le.isBlankPage(sigInfo, basePageNum+4),
					},
					// Top right: page 5 (when flipped)
					{
						SourcePage: le.getPageNumber(sigInfo, basePageNum+5),
						X:          le.margins,
						Y:          le.margins + le.pageHeight,
						Width:      le.pageWidth,
						Height:     le.pageHeight,
						Rotation:   180,
						IsBlank:    le.isBlankPage(sigInfo, basePageNum+5),
					},
				},
			},
		})
	}

	return mappings, nil
}

// layout16Up creates 16-up layout (large signature)
func (le *LayoutEngine) layout16Up(sigInfo SignatureInfo, totalPages int) ([]PageMapping, error) {
	if totalPages%16 != 0 {
		return nil, fmt.Errorf("16-up requires page count to be multiple of 16, got %d", totalPages)
	}

	signatures := totalPages / 16
	mappings := make([]PageMapping, 0)

	for sig := 0; sig < signatures; sig++ {
		// 16-up layout: 4 nested sheets for 16 pages
		basePageNum := sig * 16

		// Generate the 4 sheets needed for 16-page signature
		sheetMappings := le.generate16UpSheets(sigInfo, basePageNum, sig*4+1)
		mappings = append(mappings, sheetMappings...)
	}

	return mappings, nil
}

// layout32Up creates 32-up layout (extra large signature)
func (le *LayoutEngine) layout32Up(sigInfo SignatureInfo, totalPages int) ([]PageMapping, error) {
	if totalPages%32 != 0 {
		return nil, fmt.Errorf("32-up requires page count to be multiple of 32, got %d", totalPages)
	}

	signatures := totalPages / 32
	mappings := make([]PageMapping, 0)

	for sig := 0; sig < signatures; sig++ {
		// 32-up layout: 8 nested sheets for 32 pages
		basePageNum := sig * 32

		// Generate the 8 sheets needed for 32-page signature
		sheetMappings := le.generate32UpSheets(sigInfo, basePageNum, sig*8+1)
		mappings = append(mappings, sheetMappings...)
	}

	return mappings, nil
}

// generate16UpSheets generates the 4 sheets needed for a 16-page signature
func (le *LayoutEngine) generate16UpSheets(sigInfo SignatureInfo, basePageNum, startSheetNum int) []PageMapping {
	mappings := make([]PageMapping, 4)

	// 16-up signature arrangement (4 sheets, nested):
	// Sheet 1 (outermost): 16,1 | 2,15
	// Sheet 2: 14,3 | 4,13
	// Sheet 3: 12,5 | 6,11
	// Sheet 4 (innermost): 10,7 | 8,9

	pageSequences := [][4]int{
		{16, 1, 2, 15}, // Sheet 1
		{14, 3, 4, 13}, // Sheet 2
		{12, 5, 6, 11}, // Sheet 3
		{10, 7, 8, 9},  // Sheet 4
	}

	for i, seq := range pageSequences {
		mappings[i] = PageMapping{
			SheetNumber: startSheetNum + i,
			Front:       le.createSheetSideFromPages(sigInfo, basePageNum, []int{seq[0], seq[1]}),
			Back:        le.createSheetSideFromPages(sigInfo, basePageNum, []int{seq[2], seq[3]}),
		}
	}

	return mappings
}

// generate32UpSheets generates the 8 sheets needed for a 32-page signature
func (le *LayoutEngine) generate32UpSheets(sigInfo SignatureInfo, basePageNum, startSheetNum int) []PageMapping {
	mappings := make([]PageMapping, 8)

	// 32-up signature arrangement (8 sheets, nested):
	pageSequences := [][4]int{
		{32, 1, 2, 31},   // Sheet 1 (outermost)
		{30, 3, 4, 29},   // Sheet 2
		{28, 5, 6, 27},   // Sheet 3
		{26, 7, 8, 25},   // Sheet 4
		{24, 9, 10, 23},  // Sheet 5
		{22, 11, 12, 21}, // Sheet 6
		{20, 13, 14, 19}, // Sheet 7
		{18, 15, 16, 17}, // Sheet 8 (innermost)
	}

	for i, seq := range pageSequences {
		mappings[i] = PageMapping{
			SheetNumber: startSheetNum + i,
			Front:       le.createSheetSideFromPages(sigInfo, basePageNum, []int{seq[0], seq[1]}),
			Back:        le.createSheetSideFromPages(sigInfo, basePageNum, []int{seq[2], seq[3]}),
		}
	}

	return mappings
}

// createSheetSideFromPages creates a sheet side with specified pages
func (le *LayoutEngine) createSheetSideFromPages(sigInfo SignatureInfo, basePageNum int, pageNums []int) SheetSide {
	positions := make([]PagePosition, len(pageNums))

	for i, pageNum := range pageNums {
		actualPageNum := basePageNum + pageNum

		// Position pages in 2x1 or 1x2 layout depending on scheme
		x := le.margins
		y := le.margins + le.pageHeight

		if len(pageNums) == 2 {
			// 2-up layout: side by side
			if i == 1 {
				x += le.pageWidth
			}
		}

		positions[i] = PagePosition{
			SourcePage: le.getPageNumber(sigInfo, actualPageNum),
			X:          x,
			Y:          y,
			Width:      le.pageWidth,
			Height:     le.pageHeight,
			Rotation:   0,
			IsBlank:    le.isBlankPage(sigInfo, actualPageNum),
		}
	}

	return SheetSide{
		Pages: positions,
	}
}

// Helper methods

// getPageNumber converts signature-relative page number to document page number
func (le *LayoutEngine) getPageNumber(sigInfo SignatureInfo, pageNum int) int {
	if pageNum > sigInfo.PageCount {
		// This is a blank page
		return 0
	}
	return sigInfo.StartPage + pageNum - 1
}

// isBlankPage checks if a page number represents a blank page
func (le *LayoutEngine) isBlankPage(sigInfo SignatureInfo, pageNum int) bool {
	return pageNum > sigInfo.PageCount
}
