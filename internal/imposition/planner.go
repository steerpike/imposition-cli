package imposition

import (
	"fmt"
	"math"

	"github.com/samdwyer/imposition-cli/internal/errors"
)

// SignatureMode represents different signature handling modes
type SignatureMode string

const (
	SignatureSingle   SignatureMode = "single"   // Single signature for entire document
	SignatureMultiple SignatureMode = "multiple" // Multiple signatures as needed
	SignatureAuto     SignatureMode = "auto"     // Automatically determine best approach
)

// SignaturePlan represents the plan for dividing a document into signatures
type SignaturePlan struct {
	TotalPages       int                `json:"total_pages"`
	SignatureMode    SignatureMode      `json:"signature_mode"`
	Scheme           ImpositionScheme   `json:"scheme"`
	SignatureSize    int                `json:"signature_size"`     // Pages per signature
	SignatureCount   int                `json:"signature_count"`
	Signatures       []SignatureInfo    `json:"signatures"`
	TotalBlankPages  int                `json:"total_blank_pages"`
	TotalSheets      int                `json:"total_sheets"`
	EstimatedTime    string             `json:"estimated_time"`
}

// SignatureInfo represents information about a single signature
type SignatureInfo struct {
	ID          string `json:"id"`           // e.g., "sig-001"
	StartPage   int    `json:"start_page"`   // First page number (1-based)
	EndPage     int    `json:"end_page"`     // Last page number (1-based)  
	PageCount   int    `json:"page_count"`   // Total pages in this signature
	BlankPages  int    `json:"blank_pages"`  // Blank pages added for proper folding
	SheetCount  int    `json:"sheet_count"`  // Printed sheets needed for this signature
	Description string `json:"description"`  // Human-readable description
}

// SignaturePlanner handles signature planning and calculation
type SignaturePlanner struct {
	totalPages    int
	scheme        ImpositionScheme
	signatureMode SignatureMode
	maxSigSize    int  // Maximum pages per signature
	autoMode      bool // Whether we're in auto-selection mode
}

// NewSignaturePlanner creates a new signature planner
func NewSignaturePlanner(totalPages int, scheme ImpositionScheme, mode SignatureMode, maxSigSize int) *SignaturePlanner {
	return &SignaturePlanner{
		totalPages:    totalPages,
		scheme:        scheme,
		signatureMode: mode,
		maxSigSize:    maxSigSize,
		autoMode:      scheme == SchemeAuto || mode == SignatureAuto,
	}
}

// CreatePlan creates a comprehensive signature plan
func (sp *SignaturePlanner) CreatePlan() (*SignaturePlan, error) {
	if sp.totalPages <= 0 {
		return nil, errors.NewValidationError("total_pages", sp.totalPages, "must be greater than 0")
	}

	// Resolve auto modes
	finalScheme := sp.scheme
	finalMode := sp.signatureMode

	if sp.scheme == SchemeAuto {
		finalScheme = AutoSelectScheme(sp.totalPages)
	}

	if sp.signatureMode == SignatureAuto {
		finalMode = sp.determineSignatureMode(finalScheme)
	}

	// Get scheme configuration
	schemeConfig, err := GetSchemeInfo(finalScheme)
	if err != nil {
		return nil, err
	}

	// Calculate signature size and count
	signatureSize := sp.determineSignatureSize(finalScheme, finalMode, schemeConfig)
	signatures, err := sp.calculateSignatures(signatureSize, schemeConfig)
	if err != nil {
		return nil, err
	}

	// Calculate totals
	totalBlankPages := 0
	totalSheets := 0
	for _, sig := range signatures {
		totalBlankPages += sig.BlankPages
		totalSheets += sig.SheetCount
	}

	return &SignaturePlan{
		TotalPages:      sp.totalPages,
		SignatureMode:   finalMode,
		Scheme:          finalScheme,
		SignatureSize:   signatureSize,
		SignatureCount:  len(signatures),
		Signatures:      signatures,
		TotalBlankPages: totalBlankPages,
		TotalSheets:     totalSheets,
		EstimatedTime:   sp.estimateProcessingTime(len(signatures), totalSheets),
	}, nil
}

// determineSignatureMode automatically determines the best signature mode
func (sp *SignaturePlanner) determineSignatureMode(scheme ImpositionScheme) SignatureMode {
	schemeConfig, _ := GetSchemeInfo(scheme)
	
	// If document fits in a single signature comfortably, use single mode
	if sp.totalPages <= schemeConfig.PagesPerSignature {
		return SignatureSingle
	}
	
	// For larger documents, use multiple signatures
	return SignatureMultiple
}

// determineSignatureSize calculates the optimal signature size
func (sp *SignaturePlanner) determineSignatureSize(scheme ImpositionScheme, mode SignatureMode, config SchemeConfig) int {
	if mode == SignatureSingle {
		// Single signature: use the minimum size that fits all pages
		// Must be multiple of 4 for proper folding
		minSize := ((sp.totalPages + 3) / 4) * 4
		
		// But don't exceed the scheme's recommended max
		if minSize > config.MaxPages && config.MaxPages > 0 {
			// If document is too large for single signature, use max size
			// This will result in multiple signatures even in "single" mode
			return config.MaxPages
		}
		
		return minSize
	}
	
	// Multiple signatures: use the scheme's default signature size
	signatureSize := config.PagesPerSignature
	
	// Apply user-specified maximum if provided
	if sp.maxSigSize > 0 && sp.maxSigSize < signatureSize {
		// Ensure it's still a multiple of 4
		signatureSize = (sp.maxSigSize / 4) * 4
		if signatureSize < 4 {
			signatureSize = 4
		}
	}
	
	return signatureSize
}

// calculateSignatures breaks down the document into individual signatures
func (sp *SignaturePlanner) calculateSignatures(signatureSize int, config SchemeConfig) ([]SignatureInfo, error) {
	signatures := make([]SignatureInfo, 0)
	currentPage := 1
	sigNumber := 1
	
	for currentPage <= sp.totalPages {
		endPage := currentPage + signatureSize - 1
		if endPage > sp.totalPages {
			endPage = sp.totalPages
		}
		
		actualPageCount := endPage - currentPage + 1
		
		// Calculate blank pages needed (signatures must be multiples of 4)
		blankPages := 0
		totalPagesInSig := actualPageCount
		
		if totalPagesInSig%4 != 0 {
			blankPages = 4 - (totalPagesInSig % 4)
			totalPagesInSig += blankPages
		}
		
		// Calculate sheets needed for this signature
		sheetsNeeded, err := CalculateSheetsNeeded(sp.scheme, totalPagesInSig)
		if err != nil {
			return nil, err
		}
		
		sigInfo := SignatureInfo{
			ID:          fmt.Sprintf("sig-%03d", sigNumber),
			StartPage:   currentPage,
			EndPage:     endPage,
			PageCount:   actualPageCount,
			BlankPages:  blankPages,
			SheetCount:  sheetsNeeded,
			Description: fmt.Sprintf("Pages %d-%d (%d pages + %d blank)", 
				currentPage, endPage, actualPageCount, blankPages),
		}
		
		signatures = append(signatures, sigInfo)
		
		currentPage = endPage + 1
		sigNumber++
	}
	
	return signatures, nil
}

// estimateProcessingTime estimates how long the imposition will take
func (sp *SignaturePlanner) estimateProcessingTime(signatureCount, sheetCount int) string {
	// Rough estimates based on typical processing times
	baseTime := 2.0                                    // Base overhead in seconds
	timePerSignature := 1.5                           // Seconds per signature
	timePerSheet := 0.5                               // Seconds per sheet
	
	totalSeconds := baseTime + (float64(signatureCount) * timePerSignature) + (float64(sheetCount) * timePerSheet)
	
	if totalSeconds < 60 {
		return fmt.Sprintf("~%.0f seconds", totalSeconds)
	}
	
	minutes := int(totalSeconds / 60)
	seconds := int(math.Mod(totalSeconds, 60))
	
	if minutes == 1 {
		return fmt.Sprintf("~1 minute %d seconds", seconds)
	}
	
	return fmt.Sprintf("~%d minutes %d seconds", minutes, seconds)
}

// ValidateSignatureMode validates a signature mode string
func ValidateSignatureMode(mode string) (SignatureMode, error) {
	switch mode {
	case "single":
		return SignatureSingle, nil
	case "multiple":
		return SignatureMultiple, nil
	case "auto":
		return SignatureAuto, nil
	default:
		return "", errors.NewValidationError("signature_mode", mode, 
			"must be one of: single, multiple, auto")
	}
}

// GetSignatureSummary returns a human-readable summary of the signature plan
func (plan *SignaturePlan) GetSignatureSummary() string {
	if len(plan.Signatures) == 1 {
		return fmt.Sprintf("Single signature: %d pages (%d sheets)", 
			plan.TotalPages, plan.TotalSheets)
	}
	
	return fmt.Sprintf("%d signatures: %d pages total (%d sheets, %d blank pages added)", 
		plan.SignatureCount, plan.TotalPages, plan.TotalSheets, plan.TotalBlankPages)
}