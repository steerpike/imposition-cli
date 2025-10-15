package imposition

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/samdwyer/imposition-cli/internal/errors"
)

// ImpositionScheme represents the different imposition schemes
type ImpositionScheme string

const (
	Scheme2Up  ImpositionScheme = "2up"
	Scheme4Up  ImpositionScheme = "4up" 
	Scheme8Up  ImpositionScheme = "8up"
	Scheme16Up ImpositionScheme = "16up"
	Scheme32Up ImpositionScheme = "32up"
	SchemeAuto ImpositionScheme = "auto"
)

// PaperSize represents different paper sizes
type PaperSize struct {
	Name   string
	Width  float64 // in points (72 points = 1 inch)
	Height float64 // in points
}

var (
	// Standard paper sizes in points (72 points = 1 inch)
	PaperSizes = map[string]PaperSize{
		"A4":     {Name: "A4", Width: 595.276, Height: 841.890},     // 210 x 297 mm
		"A3":     {Name: "A3", Width: 841.890, Height: 1190.551},    // 297 x 420 mm
		"Letter": {Name: "Letter", Width: 612, Height: 792},          // 8.5 x 11 inches
		"Legal":  {Name: "Legal", Width: 612, Height: 1008},         // 8.5 x 14 inches
		"Tabloid": {Name: "Tabloid", Width: 792, Height: 1224},      // 11 x 17 inches
	}
)

// SchemeConfig holds configuration for an imposition scheme
type SchemeConfig struct {
	Scheme          ImpositionScheme
	PagesPerSheet   int     // Number of original pages per printed sheet
	SheetsPerFold   int     // Number of sheets per folded signature
	PagesPerSignature int   // Total pages in a complete signature
	Description     string
	MinPages        int     // Minimum pages for this scheme to be practical
	MaxPages        int     // Maximum recommended pages per signature
}

// GetSchemeConfigs returns all available imposition scheme configurations
func GetSchemeConfigs() map[ImpositionScheme]SchemeConfig {
	return map[ImpositionScheme]SchemeConfig{
		Scheme2Up: {
			Scheme:            Scheme2Up,
			PagesPerSheet:     2,
			SheetsPerFold:     1,
			PagesPerSignature: 4,  // 2 sheets folded once = 4 pages
			Description:       "Simple duplex printing - 2 pages per sheet, fold once",
			MinPages:          4,
			MaxPages:          8,
		},
		Scheme4Up: {
			Scheme:            Scheme4Up,
			PagesPerSheet:     4,
			SheetsPerFold:     1,
			PagesPerSignature: 4,  // 1 sheet with 4 pages, folded once
			Description:       "Booklet imposition - 4 pages per sheet, fold once", 
			MinPages:          4,
			MaxPages:          16,
		},
		Scheme8Up: {
			Scheme:            Scheme8Up,
			PagesPerSheet:     4,
			SheetsPerFold:     2,
			PagesPerSignature: 8,  // 2 sheets with 4 pages each, nested and folded
			Description:       "Standard signature - 8 pages per signature",
			MinPages:          8,
			MaxPages:          32,
		},
		Scheme16Up: {
			Scheme:            Scheme16Up,
			PagesPerSheet:     4,
			SheetsPerFold:     4,
			PagesPerSignature: 16, // 4 sheets with 4 pages each, nested and folded
			Description:       "Large signature - 16 pages per signature",
			MinPages:          16,
			MaxPages:          64,
		},
		Scheme32Up: {
			Scheme:            Scheme32Up,
			PagesPerSheet:     4,
			SheetsPerFold:     8,
			PagesPerSignature: 32, // 8 sheets with 4 pages each, nested and folded
			Description:       "Extra large signature - 32 pages per signature (thin paper)",
			MinPages:          32,
			MaxPages:          128,
		},
	}
}

// ValidateScheme validates an imposition scheme string
func ValidateScheme(scheme string) (ImpositionScheme, error) {
	normalized := strings.ToLower(strings.TrimSpace(scheme))
	
	switch normalized {
	case "2up", "2-up":
		return Scheme2Up, nil
	case "4up", "4-up":
		return Scheme4Up, nil
	case "8up", "8-up":
		return Scheme8Up, nil
	case "16up", "16-up":
		return Scheme16Up, nil
	case "32up", "32-up":
		return Scheme32Up, nil
	case "auto":
		return SchemeAuto, nil
	default:
		return "", errors.NewValidationError("scheme", scheme, 
			"must be one of: 2up, 4up, 8up, 16up, 32up, auto")
	}
}

// ValidatePaperSize validates a paper size string
func ValidatePaperSize(size string) (PaperSize, error) {
	normalized := strings.ToUpper(strings.TrimSpace(size))
	
	if paper, exists := PaperSizes[normalized]; exists {
		return paper, nil
	}
	
	// Check for custom size format like "612x792" (width x height in points)
	if strings.Contains(normalized, "X") {
		parts := strings.Split(normalized, "X")
		if len(parts) == 2 {
			width, err1 := strconv.ParseFloat(parts[0], 64)
			height, err2 := strconv.ParseFloat(parts[1], 64)
			if err1 == nil && err2 == nil && width > 0 && height > 0 {
				return PaperSize{
					Name:   fmt.Sprintf("Custom_%gx%g", width, height),
					Width:  width,
					Height: height,
				}, nil
			}
		}
	}
	
	available := make([]string, 0, len(PaperSizes))
	for name := range PaperSizes {
		available = append(available, name)
	}
	
	return PaperSize{}, errors.NewValidationError("paper_size", size,
		fmt.Sprintf("must be one of: %s, or custom format like '612x792'", 
			strings.Join(available, ", ")))
}

// AutoSelectScheme automatically selects the best imposition scheme for a given page count
func AutoSelectScheme(pageCount int) ImpositionScheme {
	// For very small documents, use simple schemes
	if pageCount <= 4 {
		return Scheme4Up
	}
	
	// For small booklets (5-16 pages), use 8up
	if pageCount <= 16 {
		return Scheme8Up
	}
	
	// For medium books (17-64 pages), use 16up
	if pageCount <= 64 {
		return Scheme16Up
	}
	
	// For large books, we'll need multiple signatures of 16 pages each
	// This will be handled in the signature planning phase
	return Scheme16Up
}

// GetSchemeInfo returns human-readable information about a scheme
func GetSchemeInfo(scheme ImpositionScheme) (SchemeConfig, error) {
	configs := GetSchemeConfigs()
	
	if scheme == SchemeAuto {
		return SchemeConfig{
			Scheme:      SchemeAuto,
			Description: "Automatically select optimal scheme based on page count",
		}, nil
	}
	
	if config, exists := configs[scheme]; exists {
		return config, nil
	}
	
	return SchemeConfig{}, errors.NewValidationError("scheme", string(scheme), "unknown imposition scheme")
}

// CalculateSheetsNeeded calculates how many printed sheets are needed for a signature
func CalculateSheetsNeeded(scheme ImpositionScheme, pagesInSignature int) (int, error) {
	config, err := GetSchemeInfo(scheme)
	if err != nil {
		return 0, err
	}
	
	if scheme == SchemeAuto {
		return 0, fmt.Errorf("cannot calculate sheets for auto scheme - must resolve to specific scheme first")
	}
	
	// Round up to ensure we have enough sheets
	sheets := (pagesInSignature + config.PagesPerSheet - 1) / config.PagesPerSheet
	return sheets, nil
}