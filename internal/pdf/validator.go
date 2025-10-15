package pdf

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/pdfcpu/pdfcpu/pkg/api"
	"github.com/samdwyer/imposition-cli/internal/errors"
)

// ValidationResult contains the results of PDF validation
type ValidationResult struct {
	Valid          bool
	PageCount      int
	FileSize       int64
	Encrypted      bool
	Version        string
	Title          string
	Author         string
	Subject        string
	HasPermissions bool
	Permissions    []string
	Issues         []string
}

// ValidatePDF validates a PDF file and returns detailed information
func ValidatePDF(filePath string) (*ValidationResult, error) {
	// Check if file exists and is readable
	fileInfo, err := os.Stat(filePath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, errors.NewImpositionError("validate", filePath, "file not found", errors.ErrMissingInputFile)
		}
		return nil, errors.NewImpositionError("validate", filePath, "cannot access file", err)
	}

	// Check file extension
	ext := strings.ToLower(filepath.Ext(filePath))
	if ext != ".pdf" {
		return nil, errors.NewImpositionError("validate", filePath, "not a PDF file", errors.ErrInvalidPDF)
	}

	// Initialize result
	result := &ValidationResult{
		FileSize: fileInfo.Size(),
		Issues:   make([]string, 0),
	}

	// Try to read and validate the PDF using pdfcpu
	ctx, err := api.ReadContextFile(filePath)
	if err != nil {
		result.Valid = false
		result.Issues = append(result.Issues, fmt.Sprintf("Failed to read PDF: %v", err))
		return result, nil // Return partial result rather than error
	}

	// Validate the PDF
	err = api.ValidateContext(ctx)
	if err != nil {
		result.Valid = false
		result.Issues = append(result.Issues, fmt.Sprintf("PDF validation failed: %v", err))
		// Continue with partial information gathering
	} else {
		result.Valid = true
	}

	// Get basic PDF information
	if ctx != nil {
		result.PageCount = ctx.PageCount
		
		// Get PDF version from header
		if ctx.HeaderVersion != nil {
			result.Version = ctx.HeaderVersion.String()
		}

		// Check if encrypted
		result.Encrypted = ctx.Encrypt != nil
		
		// Try to get document info (simplified approach)
		if ctx.XRefTable != nil && ctx.XRefTable.Root != nil {
			// Get document information dictionary if available
			// This is a simplified implementation - pdfcpu API for metadata is complex
			result.Title = "Unknown" // Placeholder
			result.Author = "Unknown" // Placeholder  
			result.Subject = "Unknown" // Placeholder
		}

		// Check permissions if encrypted
		if result.Encrypted {
			result.HasPermissions = true
			result.Permissions = []string{"encrypted"} // Simplified
			result.Issues = append(result.Issues, "PDF is encrypted - may have processing limitations")
		}
	}

	// Additional validation checks
	if result.PageCount == 0 {
		result.Issues = append(result.Issues, "PDF has no pages")
		result.Valid = false
	}

	if result.FileSize == 0 {
		result.Issues = append(result.Issues, "PDF file is empty")
		result.Valid = false
	}

	// Check for very large files (> 100MB for now)
	if result.FileSize > 100*1024*1024 {
		result.Issues = append(result.Issues, "PDF file is very large (>100MB) - may have memory issues")
	}

	return result, nil
}

// QuickValidate performs a fast validation check
func QuickValidate(filePath string) error {
	result, err := ValidatePDF(filePath)
	if err != nil {
		return err
	}

	if !result.Valid {
		return errors.NewImpositionError("validate", filePath, 
			fmt.Sprintf("PDF validation failed: %s", strings.Join(result.Issues, ", ")), 
			errors.ErrInvalidPDF)
	}

	return nil
}

// GetPageCount quickly returns just the page count of a PDF
func GetPageCount(filePath string) (int, error) {
	ctx, err := api.ReadContextFile(filePath)
	if err != nil {
		return 0, errors.NewImpositionError("validate", filePath, "failed to read PDF", errors.ErrInvalidPDF)
	}

	return ctx.PageCount, nil
}