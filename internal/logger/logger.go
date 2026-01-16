package logger

import (
	"os"

	"github.com/sirupsen/logrus"
)

// Logger wraps logrus.Logger with USR-specific configuration
type Logger struct {
	*logrus.Logger
}

// New creates a new structured logger with security hardening
func New() *Logger {
	log := logrus.New()

	// Set output to stderr (never stdout to avoid polluting output)
	log.SetOutput(os.Stderr)

	// Use JSON formatter for structured logging (required for production)
	log.SetFormatter(&logrus.JSONFormatter{
		TimestampFormat: "2006-01-02T15:04:05.000Z07:00",
		FieldMap: logrus.FieldMap{
			logrus.FieldKeyTime:  "timestamp",
			logrus.FieldKeyLevel: "level",
			logrus.FieldKeyMsg:   "message",
		},
		// Disable HTML escaping for cleaner logs
		DisableHTMLEscape: true,
	})

	// Default to info level (safe default)
	level := os.Getenv("USR_LOG_LEVEL")
	if level == "" {
		level = "info"
	}

	logLevel, err := logrus.ParseLevel(level)
	if err != nil {
		logLevel = logrus.InfoLevel
	}
	log.SetLevel(logLevel)

	// Add hook to sanitize sensitive data from logs
	log.AddHook(&sanitizeHook{})

	return &Logger{Logger: log}
}

// sanitizeHook removes sensitive data from log entries
type sanitizeHook struct{}

func (h *sanitizeHook) Levels() []logrus.Level {
	return logrus.AllLevels
}

func (h *sanitizeHook) Fire(entry *logrus.Entry) error {
	// Remove potential sensitive data from fields
	sensitiveKeys := []string{"password", "secret", "token", "key", "api_key", "apikey"}
	for _, key := range sensitiveKeys {
		if _, exists := entry.Data[key]; exists {
			entry.Data[key] = "[REDACTED]"
		}
	}
	return nil
}

// WithError adds an error field to the logger
func (l *Logger) WithError(err error) *logrus.Entry {
	return l.Logger.WithError(err)
}

// WithField adds a single field to the logger
func (l *Logger) WithField(key string, value interface{}) *logrus.Entry {
	return l.Logger.WithField(key, value)
}

// WithFields adds multiple fields to the logger
func (l *Logger) WithFields(fields logrus.Fields) *logrus.Entry {
	return l.Logger.WithFields(fields)
}
