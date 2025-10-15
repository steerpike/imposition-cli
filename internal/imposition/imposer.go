package imposition

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/samdwyer/imposition-cli/internal/errors"
	"github.com/samdwyer/imposition-cli/internal/pdf"
	"github.com/samdwyer/imposition-cli/internal/telemetry"
)

// ImpositionConfig holds configuration for the imposition process
type ImpositionConfig struct {
	InputPath       string           `json:"input_path"`
	OutputPath      string           `json:"output_path"`
	Scheme          ImpositionScheme `json:"scheme"`
	SignatureMode   SignatureMode    `json:"signature_mode"`
	PaperSize       PaperSize        `json:"paper_size"`
	Margins         float64          `json:"margins"`        // in points
	MaxSignatureSize int             `json:"max_signature_size"`
	OutputType      OutputType       `json:"output_type"`
	SignaturePrefix string           `json:"signature_prefix"`
}

// OutputType represents different output formats
type OutputType string

const (
	OutputSingle   OutputType = "single"   // Single PDF with all signatures
	OutputSeparate OutputType = "separate" // Separate PDF per signature
	OutputCombined OutputType = "combined" // Both single and separate files
)

// ImpositionEngine handles the core imposition process
type ImpositionEngine struct {
	config    ImpositionConfig
	processor *pdf.PDFProcessor
	planner   *SignaturePlanner
	calculator *PageCalculator
}

// NewImpositionEngine creates a new imposition engine
func NewImpositionEngine(config ImpositionConfig) *ImpositionEngine {
	return &ImpositionEngine{
		config: config,
	}
}

// ProcessDocument performs the complete imposition process
func (ie *ImpositionEngine) ProcessDocument() (*ImpositionResult, error) {
	finish := telemetry.StartOperation("imposition.process")
	defer finish()

	logger := telemetry.Logger.WithFields(map[string]interface{}{
		"input":     ie.config.InputPath,
		"output":    ie.config.OutputPath,
		"scheme":    ie.config.Scheme,
		"sig_mode":  ie.config.SignatureMode,
		"paper":     ie.config.PaperSize.Name,
	})

	logger.Info("Starting imposition process")

	// Step 1: Initialize PDF processor and load document
	if err := ie.initializeProcessor(); err != nil {
		return nil, err
	}

	// Step 2: Create signature plan
	plan, err := ie.createSignaturePlan()
	if err != nil {
		return nil, err
	}

	logger.WithFields(map[string]interface{}{
		"signatures": plan.SignatureCount,
		"total_sheets": plan.TotalSheets,
		"blank_pages": plan.TotalBlankPages,
	}).Info("Signature plan created")

	// Step 3: Process each signature
	signatureResults, err := ie.processSignatures(plan)
	if err != nil {
		return nil, err
	}

	// Step 4: Generate final output based on output type
	outputFiles, err := ie.generateOutput(plan, signatureResults)
	if err != nil {
		return nil, err
	}

	result := &ImpositionResult{
		InputPath:        ie.config.InputPath,
		OutputFiles:      outputFiles,
		SignaturePlan:    plan,
		SignatureResults: signatureResults,
		ProcessingTime:   "calculated later", // TODO: Add actual timing
	}

	logger.Info("Imposition process completed successfully")
	return result, nil
}

// initializeProcessor sets up the PDF processor
func (ie *ImpositionEngine) initializeProcessor() error {
	finish := telemetry.StartOperation("imposition.init_processor")
	defer finish()

	ie.processor = pdf.NewPDFProcessor(ie.config.InputPath, ie.config.OutputPath)
	
	if err := ie.processor.Load(); err != nil {
		return errors.NewImpositionError("init", ie.config.InputPath, "failed to load PDF", err)
	}

	return nil
}

// createSignaturePlan creates the signature plan for the document
func (ie *ImpositionEngine) createSignaturePlan() (*SignaturePlan, error) {
	finish := telemetry.StartOperation("signature.plan")
	defer finish()

	pageCount := ie.processor.GetPageCount()
	
	ie.planner = NewSignaturePlanner(
		pageCount,
		ie.config.Scheme,
		ie.config.SignatureMode,
		ie.config.MaxSignatureSize,
	)

	plan, err := ie.planner.CreatePlan()
	if err != nil {
		return nil, errors.NewImpositionError("plan", "", "failed to create signature plan", err)
	}

	// Initialize page calculator with final scheme and paper size
	ie.calculator = NewPageCalculator(plan.Scheme, ie.config.PaperSize, ie.config.Margins)

	return plan, nil
}

// processSignatures processes each signature in the plan
func (ie *ImpositionEngine) processSignatures(plan *SignaturePlan) ([]SignatureResult, error) {
	finish := telemetry.StartOperation("imposition.process_signatures")
	defer finish()

	results := make([]SignatureResult, len(plan.Signatures))

	for i, sigInfo := range plan.Signatures {
		result, err := ie.processSignature(sigInfo, i+1, len(plan.Signatures))
		if err != nil {
			return nil, errors.NewImpositionError("process_signature", sigInfo.ID, 
				fmt.Sprintf("failed to process signature %s", sigInfo.ID), err)
		}
		results[i] = *result
	}

	return results, nil
}

// processSignature processes a single signature
func (ie *ImpositionEngine) processSignature(sigInfo SignatureInfo, sigNum, totalSigs int) (*SignatureResult, error) {
	finish := telemetry.StartOperation(fmt.Sprintf("signature.process.%s", sigInfo.ID))
	defer finish()

	logger := telemetry.Logger.WithFields(map[string]interface{}{
		"signature_id": sigInfo.ID,
		"pages": fmt.Sprintf("%d-%d", sigInfo.StartPage, sigInfo.EndPage),
		"progress": fmt.Sprintf("%d/%d", sigNum, totalSigs),
	})

	logger.Debug("Processing signature")

	// Calculate page mappings for this signature
	mappings, err := ie.calculator.CalculatePageMappings(sigInfo)
	if err != nil {
		return nil, err
	}

	// For now, create a simple output (Phase 3 MVP)
	// Full page rearrangement will be implemented next
	outputPath := ie.generateSignatureOutputPath(sigInfo)
	
	// Extract pages for this signature
	pageRange := make([]int, sigInfo.PageCount)
	for i := 0; i < sigInfo.PageCount; i++ {
		pageRange[i] = sigInfo.StartPage + i
	}

	// Create temporary processor for this signature
	tempProcessor := pdf.NewPDFProcessor(ie.config.InputPath, outputPath)
	if err := tempProcessor.Load(); err != nil {
		return nil, err
	}

	// Create output with selected pages (simplified for now)
	if err := tempProcessor.CreateOutputPDF(pageRange); err != nil {
		return nil, err
	}

	result := &SignatureResult{
		SignatureInfo: sigInfo,
		OutputPath:    outputPath,
		PageMappings:  mappings,
		Success:       true,
	}

	logger.Debug("Signature processed successfully")
	return result, nil
}

// generateOutput creates the final output files based on output type
func (ie *ImpositionEngine) generateOutput(plan *SignaturePlan, sigResults []SignatureResult) ([]string, error) {
	finish := telemetry.StartOperation("imposition.generate_output")
	defer finish()

	var outputFiles []string

	switch ie.config.OutputType {
	case OutputSeparate:
		// Just return the signature files
		for _, result := range sigResults {
			outputFiles = append(outputFiles, result.OutputPath)
		}

	case OutputSingle:
		// Merge all signature files into one
		signatureFiles := make([]string, len(sigResults))
		for i, result := range sigResults {
			signatureFiles[i] = result.OutputPath
		}
		
		if err := pdf.MergePDFs(signatureFiles, ie.config.OutputPath); err != nil {
			return nil, err
		}
		outputFiles = []string{ie.config.OutputPath}
		
		// Clean up temporary signature files
		for _, sigFile := range signatureFiles {
			os.Remove(sigFile)
		}

	case OutputCombined:
		// Create both single and separate files
		signatureFiles := make([]string, len(sigResults))
		for i, result := range sigResults {
			signatureFiles[i] = result.OutputPath
			outputFiles = append(outputFiles, result.OutputPath)
		}
		
		// Create merged file
		if err := pdf.MergePDFs(signatureFiles, ie.config.OutputPath); err != nil {
			return nil, err
		}
		outputFiles = append(outputFiles, ie.config.OutputPath)
	}

	return outputFiles, nil
}

// generateSignatureOutputPath creates the output path for a signature
func (ie *ImpositionEngine) generateSignatureOutputPath(sigInfo SignatureInfo) string {
	if ie.config.OutputType == OutputSingle {
		// For single output, create temp files
		dir := filepath.Dir(ie.config.OutputPath)
		return filepath.Join(dir, fmt.Sprintf("temp-%s.pdf", sigInfo.ID))
	}

	// For separate outputs, create named files
	dir := filepath.Dir(ie.config.OutputPath)
	base := filepath.Base(ie.config.OutputPath)
	ext := filepath.Ext(base)
	name := strings.TrimSuffix(base, ext)
	
	prefix := ie.config.SignaturePrefix
	if prefix == "" {
		prefix = "sig"
	}
	
	return filepath.Join(dir, fmt.Sprintf("%s-%s%s", name, sigInfo.ID, ext))
}

// ImpositionResult contains the results of the imposition process
type ImpositionResult struct {
	InputPath        string            `json:"input_path"`
	OutputFiles      []string          `json:"output_files"`
	SignaturePlan    *SignaturePlan    `json:"signature_plan"`
	SignatureResults []SignatureResult `json:"signature_results"`
	ProcessingTime   string            `json:"processing_time"`
}

// SignatureResult contains the result of processing a single signature
type SignatureResult struct {
	SignatureInfo SignatureInfo  `json:"signature_info"`
	OutputPath    string         `json:"output_path"`
	PageMappings  []PageMapping  `json:"page_mappings"`
	Success       bool           `json:"success"`
	Error         string         `json:"error,omitempty"`
}