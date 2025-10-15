package cmd

import (
	"fmt"
	"path/filepath"

	"github.com/spf13/cobra"
	"github.com/samdwyer/imposition-cli/internal/pdf"
	"github.com/samdwyer/imposition-cli/internal/telemetry"
)

var (
	// Basic imposition flags for testing
	dryRun bool
)

// imposeCmd represents the impose command
var imposeCmd = &cobra.Command{
	Use:   "impose [input.pdf] [output.pdf]",
	Short: "Impose a PDF for bookbinding",
	Long: `Impose a PDF document for bookbinding by rearranging pages in the correct order 
for folding and cutting. Currently supports basic PDF processing and validation.`,
	Args: cobra.ExactArgs(2),
	RunE: runImpose,
}

func runImpose(cmd *cobra.Command, args []string) error {
	inputPath := args[0]
	outputPath := args[1]

	finish := telemetry.StartOperation("impose_pdf")
	defer finish()

	logger := telemetry.Logger.WithFields(map[string]interface{}{
		"input":  inputPath,
		"output": outputPath,
		"dry_run": dryRun,
	})

	logger.Info("Starting PDF imposition")

	// Validate input PDF
	logger.Debug("Validating input PDF")
	result, err := pdf.ValidatePDF(inputPath)
	if err != nil {
		logger.WithError(err).Error("Failed to validate PDF")
		return err
	}

	if !result.Valid {
		logger.WithField("issues", result.Issues).Error("PDF validation failed")
		return fmt.Errorf("PDF validation failed: %v", result.Issues)
	}

	logger.WithFields(map[string]interface{}{
		"pages":     result.PageCount,
		"file_size": result.FileSize,
		"version":   result.Version,
		"encrypted": result.Encrypted,
	}).Info("PDF validation successful")

	if dryRun {
		logger.Info("Dry run complete - no output generated")
		fmt.Printf("✅ PDF validation successful:\n")
		fmt.Printf("   📄 Pages: %d\n", result.PageCount)
		fmt.Printf("   📦 Size: %.2f MB\n", float64(result.FileSize)/(1024*1024))
		fmt.Printf("   📋 Version: %s\n", result.Version)
		if result.Encrypted {
			fmt.Printf("   🔒 Encrypted: Yes\n")
		}
		return nil
	}

	// Initialize PDF processor
	logger.Debug("Initializing PDF processor")
	processor := pdf.NewPDFProcessor(inputPath, outputPath)

	// Load the PDF
	logger.Debug("Loading PDF")
	if err := processor.Load(); err != nil {
		logger.WithError(err).Error("Failed to load PDF")
		return err
	}

	pageCount := processor.GetPageCount()
	logger.WithField("pages", pageCount).Debug("PDF loaded successfully")

	// For now, just create a copy of the PDF (Phase 3 will add actual imposition)
	logger.Debug("Creating output PDF")
	if err := processor.CreateOutputPDF(nil); err != nil {
		logger.WithError(err).Error("Failed to create output PDF")
		return err
	}

	logger.Info("PDF imposition completed successfully")
	fmt.Printf("✅ Successfully processed PDF:\n")
	fmt.Printf("   📄 Input: %s (%d pages)\n", filepath.Base(inputPath), pageCount)
	fmt.Printf("   📄 Output: %s\n", outputPath)
	fmt.Printf("   ⚠️  Note: Basic processing only - full imposition coming in Phase 3\n")

	return nil
}

func init() {
	rootCmd.AddCommand(imposeCmd)
	
	// Add flags
	imposeCmd.Flags().BoolVar(&dryRun, "dry-run", false, "validate input and show plan without processing")
}