package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
	"github.com/samdwyer/imposition-cli/internal/telemetry"
)

var (
	cfgFile         string
	verbose         bool
	quiet           bool
	otelEndpoint    string
	otelProtocol    string
	otelDisabled    bool
	otelInsecure    bool
)

// rootCmd represents the base command when called without any subcommands
var rootCmd = &cobra.Command{
	Use:   "imposition-cli",
	Short: "A PDF imposition tool for bookbinding",
	Long: `A command-line tool that takes PDF documents and imposes them 
for bookbinding by rearranging pages in the correct order for folding and cutting.

Supports multiple imposition schemes (2-up, 4-up, 8-up, 16-up, 32-up) and 
multi-signature handling for larger books. Includes comprehensive telemetry 
using OpenTelemetry for observability.`,
	Version: "0.1.0",
}

// Execute adds all child commands to the root command and sets flags appropriately.
// This is called by main.main(). It only needs to happen once to the rootCmd.
func Execute() {
	err := rootCmd.Execute()
	if err != nil {
		os.Exit(1)
	}
}

func init() {
	cobra.OnInitialize(initConfig)
	cobra.OnInitialize(telemetry.InitLogger)

	// Global flags
	rootCmd.PersistentFlags().StringVar(&cfgFile, "config", "", "config file (default is $HOME/.imposition-cli.yaml)")
	rootCmd.PersistentFlags().BoolVarP(&verbose, "verbose", "v", false, "verbose output")
	rootCmd.PersistentFlags().BoolVarP(&quiet, "quiet", "q", false, "suppress non-error output")
	
	// OpenTelemetry flags
	rootCmd.PersistentFlags().StringVar(&otelEndpoint, "otel-endpoint", "http://localhost:4318", "OTLP collector endpoint")
	rootCmd.PersistentFlags().StringVar(&otelProtocol, "otel-protocol", "http", "OTLP protocol (http, grpc)")
	rootCmd.PersistentFlags().BoolVar(&otelDisabled, "otel-disabled", false, "disable telemetry export (stdout only)")
	rootCmd.PersistentFlags().BoolVar(&otelInsecure, "otel-insecure", false, "use insecure connection to collector")

	// Bind flags to viper
	viper.BindPFlag("verbose", rootCmd.PersistentFlags().Lookup("verbose"))
	viper.BindPFlag("quiet", rootCmd.PersistentFlags().Lookup("quiet"))
	viper.BindPFlag("otel.endpoint", rootCmd.PersistentFlags().Lookup("otel-endpoint"))
	viper.BindPFlag("otel.protocol", rootCmd.PersistentFlags().Lookup("otel-protocol"))
	viper.BindPFlag("otel.disabled", rootCmd.PersistentFlags().Lookup("otel-disabled"))
	viper.BindPFlag("otel.insecure", rootCmd.PersistentFlags().Lookup("otel-insecure"))
}

// initConfig reads in config file and ENV variables if set.
func initConfig() {
	if cfgFile != "" {
		// Use config file from the flag.
		viper.SetConfigFile(cfgFile)
	} else {
		// Find home directory.
		home, err := os.UserHomeDir()
		cobra.CheckErr(err)

		// Search config in home directory with name ".imposition-cli" (without extension).
		viper.AddConfigPath(home)
		viper.AddConfigPath(".")
		viper.SetConfigType("yaml")
		viper.SetConfigName(".imposition-cli")
	}

	// Read in environment variables that match
	viper.AutomaticEnv()
	
	// Support standard OpenTelemetry environment variables
	viper.BindEnv("otel.endpoint", "OTEL_EXPORTER_OTLP_ENDPOINT")
	viper.BindEnv("otel.protocol", "OTEL_EXPORTER_OTLP_PROTOCOL") 
	viper.BindEnv("service.name", "OTEL_SERVICE_NAME")
	viper.BindEnv("resource.attributes", "OTEL_RESOURCE_ATTRIBUTES")

	// If a config file is found, read it in.
	if err := viper.ReadInConfig(); err == nil && verbose {
		fmt.Fprintln(os.Stderr, "Using config file:", viper.ConfigFileUsed())
	}
}