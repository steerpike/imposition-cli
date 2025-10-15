package imposition

import (
	"fmt"

	"github.com/samdwyer/imposition-cli/internal/errors"
)

// PageMapping represents how pages are arranged on a sheet
type PageMapping struct {
	SheetNumber int                    `json:"sheet_number"`
	Front       SheetSide              `json:"front"`
	Back        SheetSide              `json:"back"`
}

// SheetSide represents one side of a printed sheet
type SheetSide struct {
	Pages    []PagePosition         `json:"pages"`
	Rotation int                    `json:"rotation"` // Rotation in degrees
}

// PagePosition represents the position of a page on a sheet side
type PagePosition struct {
	SourcePage int     `json:"source_page"`  // Original page number (0 = blank page)
	X          float64 `json:"x"`            // X position on sheet
	Y          float64 `json:"y"`            // Y position on sheet  
	Width      float64 `json:"width"`        // Width of page area
	Height     float64 `json:"height"`       // Height of page area
	Rotation   int     `json:"rotation"`     // Page rotation in degrees
	IsBlank    bool    `json:"is_blank"`     // True if this is a blank page
}

// PageCalculator calculates page arrangements for different imposition schemes
type PageCalculator struct {
	scheme     ImpositionScheme
	paperSize  PaperSize
	margins    float64 // Margin in points
}

// NewPageCalculator creates a new page calculator
func NewPageCalculator(scheme ImpositionScheme, paperSize PaperSize, margins float64) *PageCalculator {
	return &PageCalculator{
		scheme:    scheme,
		paperSize: paperSize,
		margins:   margins,
	}
}

// CalculatePageMappings calculates how pages should be arranged for a signature
func (pc *PageCalculator) CalculatePageMappings(sigInfo SignatureInfo) ([]PageMapping, error) {
	totalPages := sigInfo.PageCount + sigInfo.BlankPages
	
	switch pc.scheme {
	case Scheme4Up:
		return pc.calculate4Up(sigInfo, totalPages)
	case Scheme8Up:
		return pc.calculate8Up(sigInfo, totalPages)
	case Scheme16Up:
		return pc.calculate16Up(sigInfo, totalPages)
	case Scheme2Up:
		return pc.calculate2Up(sigInfo, totalPages)
	case Scheme32Up:
		return pc.calculate32Up(sigInfo, totalPages)
	default:
		return nil, errors.NewImpositionError("calculate", "", 
			fmt.Sprintf("unsupported imposition scheme: %s", pc.scheme), 
			errors.ErrInvalidScheme)
	}
}

// calculate4Up implements 4-up imposition (booklet style)
func (pc *PageCalculator) calculate4Up(sigInfo SignatureInfo, totalPages int) ([]PageMapping, error) {
	if totalPages != 4 {
		return nil, fmt.Errorf("4-up requires exactly 4 pages, got %d", totalPages)
	}

	// Calculate page dimensions (2x2 layout)
	pageWidth := (pc.paperSize.Width - 3*pc.margins) / 2
	pageHeight := (pc.paperSize.Height - 3*pc.margins) / 2

	// 4-up imposition: pages arranged for folding once
	// Sheet front: [4] [1]  (when folded, becomes: 1|2 and 3|4)
	//              [3] [2]
	// Sheet back:  [2] [3]  
	//              [1] [4]

	pagePositions := []PageMapping{
		{
			SheetNumber: 1,
			Front: SheetSide{
				Pages: []PagePosition{
					// Top row: page 4 (left), page 1 (right)
					{SourcePage: pc.getPageNumber(sigInfo, 4), X: pc.margins, Y: pc.margins + pageHeight, 
						Width: pageWidth, Height: pageHeight, Rotation: 0, IsBlank: pc.isBlankPage(sigInfo, 4)},
					{SourcePage: pc.getPageNumber(sigInfo, 1), X: pc.margins + pageWidth, Y: pc.margins + pageHeight, 
						Width: pageWidth, Height: pageHeight, Rotation: 0, IsBlank: pc.isBlankPage(sigInfo, 1)},
					// Bottom row: page 3 (left), page 2 (right)  
					{SourcePage: pc.getPageNumber(sigInfo, 3), X: pc.margins, Y: pc.margins, 
						Width: pageWidth, Height: pageHeight, Rotation: 0, IsBlank: pc.isBlankPage(sigInfo, 3)},
					{SourcePage: pc.getPageNumber(sigInfo, 2), X: pc.margins + pageWidth, Y: pc.margins, 
						Width: pageWidth, Height: pageHeight, Rotation: 0, IsBlank: pc.isBlankPage(sigInfo, 2)},
				},
			},
			// Note: For 4-up, we typically print single-sided and fold
			// But we could add back side if duplex printing is desired
		},
	}

	return pagePositions, nil
}

// calculate8Up implements 8-up imposition (standard signature)
func (pc *PageCalculator) calculate8Up(sigInfo SignatureInfo, totalPages int) ([]PageMapping, error) {
	if totalPages != 8 {
		return nil, fmt.Errorf("8-up requires exactly 8 pages, got %d", totalPages)
	}

	// Calculate page dimensions (2x2 layout per side)
	pageWidth := (pc.paperSize.Width - 3*pc.margins) / 2  
	pageHeight := (pc.paperSize.Height - 3*pc.margins) / 2

	// 8-up uses 2 sheets, nested and folded
	mappings := []PageMapping{
		// Sheet 1 (outer sheet)
		{
			SheetNumber: 1,
			Front: pc.createSheetSide([]int{8, 1}, sigInfo, pageWidth, pageHeight), // Pages 8, 1
			Back:  pc.createSheetSide([]int{2, 7}, sigInfo, pageWidth, pageHeight), // Pages 2, 7
		},
		// Sheet 2 (inner sheet)  
		{
			SheetNumber: 2,
			Front: pc.createSheetSide([]int{6, 3}, sigInfo, pageWidth, pageHeight), // Pages 6, 3
			Back:  pc.createSheetSide([]int{4, 5}, sigInfo, pageWidth, pageHeight), // Pages 4, 5
		},
	}

	return mappings, nil
}

// calculate16Up implements 16-up imposition 
func (pc *PageCalculator) calculate16Up(sigInfo SignatureInfo, totalPages int) ([]PageMapping, error) {
	if totalPages != 16 {
		return nil, fmt.Errorf("16-up requires exactly 16 pages, got %d", totalPages)
	}

	pageWidth := (pc.paperSize.Width - 3*pc.margins) / 2
	pageHeight := (pc.paperSize.Height - 3*pc.margins) / 2

	// 16-up uses 4 sheets, nested and folded
	mappings := []PageMapping{
		{SheetNumber: 1, Front: pc.createSheetSide([]int{16, 1}, sigInfo, pageWidth, pageHeight), 
			Back: pc.createSheetSide([]int{2, 15}, sigInfo, pageWidth, pageHeight)},
		{SheetNumber: 2, Front: pc.createSheetSide([]int{14, 3}, sigInfo, pageWidth, pageHeight), 
			Back: pc.createSheetSide([]int{4, 13}, sigInfo, pageWidth, pageHeight)},
		{SheetNumber: 3, Front: pc.createSheetSide([]int{12, 5}, sigInfo, pageWidth, pageHeight), 
			Back: pc.createSheetSide([]int{6, 11}, sigInfo, pageWidth, pageHeight)},
		{SheetNumber: 4, Front: pc.createSheetSide([]int{10, 7}, sigInfo, pageWidth, pageHeight), 
			Back: pc.createSheetSide([]int{8, 9}, sigInfo, pageWidth, pageHeight)},
	}

	return mappings, nil
}

// calculate2Up implements 2-up imposition (simple duplex)
func (pc *PageCalculator) calculate2Up(sigInfo SignatureInfo, totalPages int) ([]PageMapping, error) {
	if totalPages%4 != 0 {
		return nil, fmt.Errorf("2-up requires page count to be multiple of 4, got %d", totalPages)
	}

	pageWidth := (pc.paperSize.Width - 3*pc.margins) / 2
	pageHeight := pc.paperSize.Height - 2*pc.margins

	mappings := make([]PageMapping, 0, totalPages/2)
	
	for sheet := 0; sheet < totalPages/4; sheet++ {
		// Each sheet has 4 pages: 2 on front, 2 on back
		basePageNum := sheet*4 + 1
		
		mapping := PageMapping{
			SheetNumber: sheet + 1,
			Front: SheetSide{
				Pages: []PagePosition{
					{SourcePage: pc.getPageNumber(sigInfo, basePageNum+3), X: pc.margins, Y: pc.margins,
						Width: pageWidth, Height: pageHeight, IsBlank: pc.isBlankPage(sigInfo, basePageNum+3)},
					{SourcePage: pc.getPageNumber(sigInfo, basePageNum), X: pc.margins + pageWidth, Y: pc.margins,
						Width: pageWidth, Height: pageHeight, IsBlank: pc.isBlankPage(sigInfo, basePageNum)},
				},
			},
			Back: SheetSide{
				Pages: []PagePosition{
					{SourcePage: pc.getPageNumber(sigInfo, basePageNum+1), X: pc.margins, Y: pc.margins,
						Width: pageWidth, Height: pageHeight, IsBlank: pc.isBlankPage(sigInfo, basePageNum+1)},
					{SourcePage: pc.getPageNumber(sigInfo, basePageNum+2), X: pc.margins + pageWidth, Y: pc.margins,
						Width: pageWidth, Height: pageHeight, IsBlank: pc.isBlankPage(sigInfo, basePageNum+2)},
				},
			},
		}
		
		mappings = append(mappings, mapping)
	}

	return mappings, nil
}

// calculate32Up implements 32-up imposition
func (pc *PageCalculator) calculate32Up(sigInfo SignatureInfo, totalPages int) ([]PageMapping, error) {
	if totalPages != 32 {
		return nil, fmt.Errorf("32-up requires exactly 32 pages, got %d", totalPages)
	}

	pageWidth := (pc.paperSize.Width - 3*pc.margins) / 2
	pageHeight := (pc.paperSize.Height - 3*pc.margins) / 2

	// 32-up uses 8 sheets - this is a simplified implementation
	mappings := make([]PageMapping, 8)
	
	// This is a complex arrangement - for now, implement basic pattern
	pageOrder := [][]int{
		{32, 1}, {30, 3}, {28, 5}, {26, 7}, {24, 9}, {22, 11}, {20, 13}, {18, 15},
	}
	
	for i := 0; i < 8; i++ {
		mappings[i] = PageMapping{
			SheetNumber: i + 1,
			Front: pc.createSheetSide(pageOrder[i], sigInfo, pageWidth, pageHeight),
			Back:  pc.createSheetSide([]int{pageOrder[i][1] + 1, pageOrder[i][0] - 1}, sigInfo, pageWidth, pageHeight),
		}
	}

	return mappings, nil
}

// Helper functions

func (pc *PageCalculator) createSheetSide(pageNums []int, sigInfo SignatureInfo, pageWidth, pageHeight float64) SheetSide {
	positions := make([]PagePosition, len(pageNums))
	
	for i, pageNum := range pageNums {
		x := pc.margins + float64(i%2)*pageWidth
		y := pc.margins + float64(i/2)*pageHeight
		
		positions[i] = PagePosition{
			SourcePage: pc.getPageNumber(sigInfo, pageNum),
			X:          x,
			Y:          y,
			Width:      pageWidth,
			Height:     pageHeight,
			Rotation:   0,
			IsBlank:    pc.isBlankPage(sigInfo, pageNum),
		}
	}
	
	return SheetSide{Pages: positions}
}

func (pc *PageCalculator) getPageNumber(sigInfo SignatureInfo, pageNumInSig int) int {
	if pageNumInSig > sigInfo.PageCount {
		return 0 // Blank page
	}
	return sigInfo.StartPage + pageNumInSig - 1
}

func (pc *PageCalculator) isBlankPage(sigInfo SignatureInfo, pageNumInSig int) bool {
	return pageNumInSig > sigInfo.PageCount
}