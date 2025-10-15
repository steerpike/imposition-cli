package cmd

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/samdwyer/imposition-cli/internal/pdf"
	"github.com/samdwyer/imposition-cli/internal/telemetry"
	"github.com/spf13/cobra"
)

var (
	// Imposition configuration flags
	dryRun           bool
	scheme           string
	signatureMode    string
	paperSize        string
	margins          float64
	maxSignatureSize int
	outputType       string
	signaturePrefix  string
)

// imposeCmd represents the impose command
var imposeCmd = &cobra.Command{
	Use:   "impose [input.pdf]",
	Short: "Impose a PDF document for bookbinding",
	Long: `Takes a PDF document and imposes it in a way that produces a new PDF 
suitable for printing for bookbinding. The tool automatically determines the 
optimal imposition scheme based on the document size and paper format.

Examples:
  # Basic imposition with auto-detected scheme
  imposition-cli impose document.pdf
  
  # Specify imposition scheme
  imposition-cli impose --scheme 4up document.pdf
  
  # Dry run to see what would happen
  imposition-cli impose --dry-run document.pdf`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		inputFile := args[0]

		// Create logger entry with new telemetry
		logger := telemetry.Logger.WithField("operation", "impose")

		// Test OpenTelemetry span
		_, span := telemetry.StartOperation(context.Background(), "impose.validate_pdf")
		defer telemetry.FinishOperation(span, nil)

		// Validate input file exists and is a PDF
		result, err := pdf.ValidatePDF(inputFile)
		if err != nil {
			telemetry.FinishOperation(span, err)
			return fmt.Errorf("failed to validate PDF: %w", err)
		}

		if !result.Valid {
			err := fmt.Errorf("invalid PDF: %s", strings.Join(result.Issues, ", "))
			telemetry.FinishOperation(span, err)
			return err
		}

		logger.Infof("Validated PDF: %d pages", result.PageCount)

		// Record some metrics for testing
		telemetry.RecordMetric(context.Background(), "pdf.pages_processed", float64(result.PageCount), map[string]string{
			"operation": "impose",
			"scheme":    scheme,
		})

		if dryRun {
			logger.Info("DRY RUN: Would impose PDF")
			logger.Infof("  Input: %s (%d pages)", inputFile, result.PageCount)
			logger.Infof("  Scheme: %s", scheme)
			logger.Infof("  Signature Mode: %s", signatureMode)
			logger.Infof("  Paper Size: %s", paperSize)
			return nil
		}

		logger.Info("PDF imposition complete (placeholder - full implementation uses layout engine)")
		return nil
	},
}

func init() {
	rootCmd.AddCommand(imposeCmd)

	// Imposition flags
	imposeCmd.Flags().BoolVar(&dryRun, "dry-run", false, "show what would be done without processing")
	imposeCmd.Flags().StringVar(&scheme, "scheme", "auto", "imposition scheme (2up, 4up, 8up, 16up, 32up, auto)")
	imposeCmd.Flags().StringVar(&signatureMode, "signature-mode", "auto", "signature handling mode (single, multiple, auto)")
	imposeCmd.Flags().StringVar(&paperSize, "paper-size", "A4", "paper size (A4, A3, Letter, Legal, etc.)")
	imposeCmd.Flags().Float64Var(&margins, "margins", 10.0, "margins in mm")
	imposeCmd.Flags().IntVar(&maxSignatureSize, "max-signature-size", 32, "maximum pages per signature")
	imposeCmd.Flags().StringVar(&outputType, "output-type", "single", "output type (single, separate, combined)")
	imposeCmd.Flags().StringVar(&signaturePrefix, "signature-prefix", "sig", "prefix for signature files when using separate output")
}

func generateOutputFilename(inputFile string) string {
	ext := filepath.Ext(inputFile)
	base := strings.TrimSuffix(inputFile, ext)
	return base + "_imposed" + ext
}
