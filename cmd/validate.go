package cmd

import (
	"context"
	"fmt"

	"github.com/samdwyer/imposition-cli/internal/pdf"
	"github.com/samdwyer/imposition-cli/internal/telemetry"
	"github.com/spf13/cobra"
)

// validateCmd represents the validate command
var validateCmd = &cobra.Command{
	Use:   "validate [input.pdf]",
	Short: "Validate a PDF file for processing",
	Long:  `Validate a PDF document to ensure it can be processed for imposition.`,
	Args:  cobra.ExactArgs(1),
	RunE:  runValidate,
}

func runValidate(cmd *cobra.Command, args []string) error {
	inputPath := args[0]

	_, span := telemetry.StartOperation(context.Background(), "validate.pdf")
	defer telemetry.FinishOperation(span, nil)

	fmt.Printf("🔍 Validating PDF: %s\n\n", inputPath)

	result, err := pdf.ValidatePDF(inputPath)
	if err != nil {
		telemetry.RecordMetric(context.Background(), "validation_failures_total", 1, map[string]string{
			"error_type": "validation_error",
		})
		telemetry.FinishOperation(span, err)
		fmt.Printf("❌ Validation failed: %v\n", err)
		return err
	}

	// Record validation metrics
	validStatus := "valid"
	if !result.Valid {
		validStatus = "invalid"
	}
	telemetry.RecordMetric(context.Background(), "pdf_validations_total", 1, map[string]string{
		"status": validStatus,
	})
	telemetry.RecordMetric(context.Background(), "pdf_pages_validated", float64(result.PageCount), map[string]string{
		"status": validStatus,
	})

	if result.Valid {
		fmt.Printf("✅ PDF is valid and ready for processing\n\n")
	} else {
		fmt.Printf("⚠️  PDF has issues but may still be processable\n\n")
	}

	// Display detailed information
	fmt.Printf("📄 PDF Information:\n")
	fmt.Printf("   Pages:      %d\n", result.PageCount)
	fmt.Printf("   File Size:  %.2f MB\n", float64(result.FileSize)/(1024*1024))
	fmt.Printf("   Version:    %s\n", result.Version)
	fmt.Printf("   Encrypted:  %v\n", result.Encrypted)

	if result.Title != "" && result.Title != "Unknown" {
		fmt.Printf("   Title:      %s\n", result.Title)
	}
	if result.Author != "" && result.Author != "Unknown" {
		fmt.Printf("   Author:     %s\n", result.Author)
	}

	if len(result.Issues) > 0 {
		fmt.Printf("\n⚠️  Issues found:\n")
		for _, issue := range result.Issues {
			fmt.Printf("   • %s\n", issue)
		}
	}

	if result.Encrypted {
		fmt.Printf("\n🔒 Note: Encrypted PDFs may have processing limitations\n")
	}

	return nil
}

func init() {
	rootCmd.AddCommand(validateCmd)
}
