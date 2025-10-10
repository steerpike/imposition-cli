package config

import (
	"fmt"
	"strings"

	"github.com/spf13/viper"
	"github.com/samdwyer/imposition-cli/internal/errors"
)

// Config holds all configuration for the application
type Config struct {
	// Global settings
	Verbose bool `mapstructure:"verbose"`
	Quiet   bool `mapstructure:"quiet"`

	// OpenTelemetry configuration
	Telemetry TelemetryConfig `mapstructure:"otel"`

	// PDF processing configuration
	PDF PDFConfig `mapstructure:"pdf"`

	// Imposition configuration
	Imposition ImpositionConfig `mapstructure:"imposition"`
}

// TelemetryConfig holds OpenTelemetry configuration
type TelemetryConfig struct {
	Endpoint         string            `mapstructure:"endpoint"`
	Protocol         string            `mapstructure:"protocol"` // http or grpc
	Disabled         bool              `mapstructure:"disabled"`
	Insecure         bool              `mapstructure:"insecure"`
	ServiceName      string            `mapstructure:"service_name"`
	ResourceAttributes map[string]string `mapstructure:"resource_attributes"`
}

// PDFConfig holds PDF processing configuration
type PDFConfig struct {
	MaxMemoryMB     int `mapstructure:"max_memory_mb"`     // Maximum memory usage in MB
	TempDir         string `mapstructure:"temp_dir"`       // Temporary directory for processing
	ParallelWorkers int `mapstructure:"parallel_workers"` // Number of parallel workers
}

// ImpositionConfig holds imposition-specific configuration
type ImpositionConfig struct {
	DefaultScheme      string `mapstructure:"default_scheme"`       // 2up, 4up, 8up, 16up, 32up
	DefaultPaperSize   string `mapstructure:"default_paper_size"`   // A4, A3, Letter, etc.
	DefaultMargin      string `mapstructure:"default_margin"`       // e.g., "5mm"
	DefaultBindingEdge string `mapstructure:"default_binding_edge"` // left, right, top, bottom
	MaxSignatureSize   int    `mapstructure:"max_signature_size"`   // Maximum pages per signature
	AutoSignatureMode  bool   `mapstructure:"auto_signature_mode"`  // Automatically determine signature handling
}

// LoadConfig loads configuration from file, environment variables, and defaults
func LoadConfig() (*Config, error) {
	// Set defaults
	setDefaults()

	config := &Config{}
	
	// Unmarshal configuration
	if err := viper.Unmarshal(config); err != nil {
		return nil, errors.NewImpositionError("config", "", "failed to unmarshal configuration", err)
	}

	// Validate configuration
	if err := validateConfig(config); err != nil {
		return nil, err
	}

	return config, nil
}

// setDefaults sets default configuration values
func setDefaults() {
	// Global defaults
	viper.SetDefault("verbose", false)
	viper.SetDefault("quiet", false)

	// Telemetry defaults
	viper.SetDefault("otel.endpoint", "http://localhost:4318")
	viper.SetDefault("otel.protocol", "http")
	viper.SetDefault("otel.disabled", false)
	viper.SetDefault("otel.insecure", false)
	viper.SetDefault("otel.service_name", "imposition-cli")

	// PDF processing defaults
	viper.SetDefault("pdf.max_memory_mb", 512)
	viper.SetDefault("pdf.temp_dir", "/tmp")
	viper.SetDefault("pdf.parallel_workers", 4)

	// Imposition defaults
	viper.SetDefault("imposition.default_scheme", "auto")
	viper.SetDefault("imposition.default_paper_size", "A4")
	viper.SetDefault("imposition.default_margin", "5mm")
	viper.SetDefault("imposition.default_binding_edge", "left")
	viper.SetDefault("imposition.max_signature_size", 32)
	viper.SetDefault("imposition.auto_signature_mode", true)
}

// validateConfig validates the loaded configuration
func validateConfig(config *Config) error {
	// Validate telemetry configuration
	if config.Telemetry.Protocol != "http" && config.Telemetry.Protocol != "grpc" {
		return errors.NewValidationError("otel.protocol", config.Telemetry.Protocol, 
			"must be 'http' or 'grpc'")
	}

	// Validate PDF configuration
	if config.PDF.MaxMemoryMB <= 0 {
		return errors.NewValidationError("pdf.max_memory_mb", config.PDF.MaxMemoryMB, 
			"must be greater than 0")
	}

	if config.PDF.ParallelWorkers <= 0 {
		return errors.NewValidationError("pdf.parallel_workers", config.PDF.ParallelWorkers, 
			"must be greater than 0")
	}

	// Validate imposition configuration
	validSchemes := []string{"auto", "2up", "4up", "8up", "16up", "32up"}
	if !contains(validSchemes, config.Imposition.DefaultScheme) {
		return errors.NewValidationError("imposition.default_scheme", config.Imposition.DefaultScheme, 
			fmt.Sprintf("must be one of: %s", strings.Join(validSchemes, ", ")))
	}

	validPaperSizes := []string{"A4", "A3", "Letter", "Legal", "Custom"}
	if !contains(validPaperSizes, config.Imposition.DefaultPaperSize) {
		return errors.NewValidationError("imposition.default_paper_size", config.Imposition.DefaultPaperSize, 
			fmt.Sprintf("must be one of: %s", strings.Join(validPaperSizes, ", ")))
	}

	validBindingEdges := []string{"left", "right", "top", "bottom"}
	if !contains(validBindingEdges, config.Imposition.DefaultBindingEdge) {
		return errors.NewValidationError("imposition.default_binding_edge", config.Imposition.DefaultBindingEdge, 
			fmt.Sprintf("must be one of: %s", strings.Join(validBindingEdges, ", ")))
	}

	if config.Imposition.MaxSignatureSize <= 0 || config.Imposition.MaxSignatureSize%4 != 0 {
		return errors.NewValidationError("imposition.max_signature_size", config.Imposition.MaxSignatureSize, 
			"must be greater than 0 and a multiple of 4")
	}

	return nil
}

// contains checks if a slice contains a string
func contains(slice []string, item string) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}