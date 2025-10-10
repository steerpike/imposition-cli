package errors

import (
	"errors"
	"fmt"
)

// Error types for different failure modes
var (
	// Input validation errors
	ErrInvalidPDF       = errors.New("invalid PDF file")
	ErrUnsupportedPDF   = errors.New("unsupported PDF features")
	ErrMissingInputFile = errors.New("input file not found")
	ErrInvalidPageCount = errors.New("invalid page count")

	// Processing errors
	ErrMemoryExhaustion        = errors.New("memory exhaustion during processing")
	ErrPDFCorruption          = errors.New("PDF corruption during processing")
	ErrImpositionCalculation   = errors.New("imposition calculation failure")
	ErrSignatureCalculation    = errors.New("signature calculation failure")

	// Output errors
	ErrInsufficientDiskSpace = errors.New("insufficient disk space")
	ErrWritePermission       = errors.New("write permission denied")
	ErrOutputPathValidation  = errors.New("output path validation failed")
	ErrPDFGeneration        = errors.New("PDF generation failed")

	// Configuration errors
	ErrInvalidConfig    = errors.New("invalid configuration")
	ErrMissingConfig    = errors.New("missing required configuration")
	ErrInvalidScheme    = errors.New("invalid imposition scheme")
	ErrInvalidPaperSize = errors.New("invalid paper size")
)

// ImpositionError wraps errors with additional context
type ImpositionError struct {
	Op      string // Operation that failed
	Path    string // File path if relevant
	Message string // Human-readable message
	Err     error  // Underlying error
}

func (e *ImpositionError) Error() string {
	if e.Path != "" {
		return fmt.Sprintf("%s %s: %s: %v", e.Op, e.Path, e.Message, e.Err)
	}
	return fmt.Sprintf("%s: %s: %v", e.Op, e.Message, e.Err)
}

func (e *ImpositionError) Unwrap() error {
	return e.Err
}

// NewImpositionError creates a new ImpositionError
func NewImpositionError(op, path, message string, err error) *ImpositionError {
	return &ImpositionError{
		Op:      op,
		Path:    path,
		Message: message,
		Err:     err,
	}
}

// Validation error with field information
type ValidationError struct {
	Field   string
	Value   interface{}
	Message string
}

func (e *ValidationError) Error() string {
	return fmt.Sprintf("validation failed for field '%s' with value '%v': %s", e.Field, e.Value, e.Message)
}

// NewValidationError creates a new ValidationError
func NewValidationError(field string, value interface{}, message string) *ValidationError {
	return &ValidationError{
		Field:   field,
		Value:   value,
		Message: message,
	}
}

// IsTemporary returns true if the error is temporary and can be retried
func IsTemporary(err error) bool {
	var impositionErr *ImpositionError
	if errors.As(err, &impositionErr) {
		// Memory exhaustion and some I/O errors might be temporary
		return errors.Is(impositionErr.Err, ErrMemoryExhaustion)
	}
	return false
}

// IsUserError returns true if the error is due to user input/configuration
func IsUserError(err error) bool {
	return errors.Is(err, ErrInvalidPDF) ||
		errors.Is(err, ErrUnsupportedPDF) ||
		errors.Is(err, ErrMissingInputFile) ||
		errors.Is(err, ErrInvalidPageCount) ||
		errors.Is(err, ErrInvalidConfig) ||
		errors.Is(err, ErrMissingConfig) ||
		errors.Is(err, ErrInvalidScheme) ||
		errors.Is(err, ErrInvalidPaperSize) ||
		errors.Is(err, ErrOutputPathValidation)
}