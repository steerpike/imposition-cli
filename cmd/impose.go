package cmd

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"
	"github.com/samdwyer/imposition-cli/internal/imposition"
	"github.com/samdwyer/imposition-cli/internal/pdf"
	"github.com/samdwyer/imposition-cli/internal/telemetry"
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
  
  # Control signature handling
  imposition-cli impose --signature-mode auto --max-signature-size 32 document.pdf
  
  # Generate separate signature files
  imposition-cli impose --output-type separate document.pdf
  
  # Dry run to see what would happen
  imposition-cli impose --dry-run document.pdf`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		inputFile := args[0]
		
		// Create logger entry
		logger := telemetry.WithOperation("impose")
		
		// Validate input file exists and is a PDF
		outputFile := generateOutputFilename(inputFile)
		
		result, err := pdf.ValidatePDF(inputFile)
		if err != nil {
			return fmt.Errorf("failed to validate PDF: %w", err)
		}
		
		if !result.Valid {
			return fmt.Errorf("invalid PDF: %s", strings.Join(result.Issues, ", "))
		}
		
		logger.Infof("Validated PDF: %d pages", result.PageCount)
		
		// Parse string flags into typed values
		var schemeValue imposition.ImpositionScheme
		switch scheme {
		case "2up":
			schemeValue = imposition.Scheme2Up
		case "4up":
			schemeValue = imposition.Scheme4Up
		case "8up":
			schemeValue = imposition.Scheme8Up
		case "16up":
			schemeValue = imposition.Scheme16Up
		case "32up":
			schemeValue = imposition.Scheme32Up
		default:
			schemeValue = imposition.SchemeAuto
		}
		
		var sigModeValue imposition.SignatureMode
		switch signatureMode {
		case "single":
			sigModeValue = imposition.SignatureSingle
		case "multiple":
			sigModeValue = imposition.SignatureMultiple
		default:
			sigModeValue = imposition.SignatureAuto
		}
		
		var paperSizeValue imposition.PaperSize
		if size, ok := imposition.PaperSizes[strings.ToUpper(paperSize)]; ok {
			paperSizeValue = size
		} else {
			paperSizeValue = imposition.PaperSizes["A4"] // Default to A4
		}
		
		var outputTypeValue imposition.OutputType
		switch outputType {
		case "separate":
			outputTypeValue = imposition.OutputSeparate
		case "combined":
			outputTypeValue = imposition.OutputCombined
		default:
			outputTypeValue = imposition.OutputSingle
		}
		
		// Create imposition configuration
		config := imposition.ImpositionConfig{
			InputPath:        inputFile,
			OutputPath:       outputFile,
			Scheme:          schemeValue,
			SignatureMode:   sigModeValue,
			PaperSize:       paperSizeValue,
			Margins:         margins,
			MaxSignatureSize: maxSignatureSize,
			OutputType:      outputTypeValue,
			SignaturePrefix: signaturePrefix,
		}
		
		// Create imposition engine
		engine := imposition.NewImpositionEngine(config)
		
		if dryRun {
			// Show what we would do without processing
			fmt.Printf("Imposition Plan for: %s\n", inputFile)
			fmt.Printf("├─ Input pages: %d\n", result.PageCount)
			fmt.Printf("├─ Scheme: %s\n", scheme)
			fmt.Printf("├─ Signature mode: %s\n", signatureMode)
			fmt.Printf("├─ Paper size: %s\n", paperSize)
			fmt.Printf("├─ Max signature size: %d\n", maxSignatureSize)
			fmt.Printf("├─ Output type: %s\n", outputType)
			fmt.Printf("└─ Output file: %s\n", outputFile)
			
			return nil
		}
		
		// Process the document
		result_info, err := engine.ProcessDocument()
		if err != nil {
			return fmt.Errorf("failed to impose document: %w", err)
		}
		
		// Report results
		logger.Infof("Imposition complete")
		fmt.Printf("Imposition completed successfully:\n")
		fmt.Printf("├─ Input: %s (%d pages)\n", inputFile, result.PageCount)
		fmt.Printf("├─ Signatures processed: %d\n", len(result_info.SignatureResults))
		fmt.Printf("├─ Total sheets: %d\n", result_info.SignaturePlan.TotalSheets)
		fmt.Printf("└─ Output files: %d\n", len(result_info.OutputFiles))
		for _, file := range result_info.OutputFiles {
			fmt.Printf("    %s\n", file)
		}
		
		return nil
	},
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

// generateOutputFilename creates the default output filename
func generateOutputFilename(inputFile string) string {
	dir := filepath.Dir(inputFile)
	base := filepath.Base(inputFile)
	ext := filepath.Ext(base)
	name := strings.TrimSuffix(base, ext)
	return filepath.Join(dir, fmt.Sprintf("%s-imposed%s", name, ext))
}

func init() {
	rootCmd.AddCommand(imposeCmd)
	
	// Add flags for imposition options
	imposeCmd.Flags().BoolVar(&dryRun, "dry-run", false, "Show what would be done without actually processing the PDF")
	imposeCmd.Flags().StringVar(&scheme, "scheme", "auto", "Imposition scheme: auto, 2up, 4up, 8up, 16up, 32up")
	imposeCmd.Flags().StringVar(&signatureMode, "signature-mode", "auto", "Signature handling: auto, single, multiple")
	imposeCmd.Flags().StringVar(&paperSize, "paper-size", "a4", "Paper size: a4, letter, legal, tabloid")
	imposeCmd.Flags().Float64Var(&margins, "margins", 36.0, "Page margins in points (72 points = 1 inch)")
	imposeCmd.Flags().IntVar(&maxSignatureSize, "max-signature-size", 32, "Maximum pages per signature")
	imposeCmd.Flags().StringVar(&outputType, "output-type", "single", "Output type: single, separate, combined")
	imposeCmd.Flags().StringVar(&signaturePrefix, "signature-prefix", "sig", "Prefix for signature files when using separate output")
}