package telemetry

import (
	"io"
	"os"

	"github.com/sirupsen/logrus"
	"github.com/spf13/viper"
)

var Logger *logrus.Logger

// InitLogger initializes the structured logger based on configuration
func InitLogger() {
	Logger = logrus.New()

	// Configure log level
	if viper.GetBool("verbose") {
		Logger.SetLevel(logrus.DebugLevel)
	} else if viper.GetBool("quiet") {
		Logger.SetLevel(logrus.ErrorLevel)
	} else {
		Logger.SetLevel(logrus.InfoLevel)
	}

	// Configure output format
	Logger.SetFormatter(&logrus.JSONFormatter{
		TimestampFormat: "2006-01-02T15:04:05.000Z07:00",
		FieldMap: logrus.FieldMap{
			logrus.FieldKeyTime:  "timestamp",
			logrus.FieldKeyLevel: "level",
			logrus.FieldKeyMsg:   "message",
		},
	})

	// Configure output destination
	if viper.GetBool("quiet") {
		// In quiet mode, only log errors to stderr
		Logger.SetOutput(os.Stderr)
	} else {
		// Normal mode: log to stderr
		Logger.SetOutput(os.Stderr)
	}

	// Add service information
	Logger.WithFields(logrus.Fields{
		"service": "imposition-cli",
		"version": "0.1.0",
	}).Debug("Logger initialized")
}

// SetOutput allows changing the logger output for testing
func SetOutput(output io.Writer) {
	if Logger != nil {
		Logger.SetOutput(output)
	}
}

// WithOperation creates a logger with operation context
func WithOperation(op string) *logrus.Entry {
	if Logger == nil {
		InitLogger()
	}
	return Logger.WithField("operation", op)
}

// WithFile creates a logger with file context
func WithFile(path string) *logrus.Entry {
	if Logger == nil {
		InitLogger()
	}
	return Logger.WithField("file", path)
}

// WithSignature creates a logger with signature context
func WithSignature(id int, size int) *logrus.Entry {
	if Logger == nil {
		InitLogger()
	}
	return Logger.WithFields(logrus.Fields{
		"signature_id":   id,
		"signature_size": size,
	})
}

// WithError creates a logger with error context
func WithError(err error) *logrus.Entry {
	if Logger == nil {
		InitLogger()
	}
	return Logger.WithError(err)
}
