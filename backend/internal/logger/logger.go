package logger

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"sync"
	"time"
)

// LogLevel represents the severity of a log message
type LogLevel int

const (
	DEBUG LogLevel = iota
	INFO
	WARN
	ERROR
	FATAL
)

var levelNames = map[LogLevel]string{
	DEBUG: "debug",
	INFO:  "info",
	WARN:  "warn",
	ERROR: "error",
	FATAL: "fatal",
}

var levelValues = map[string]LogLevel{
	"debug": DEBUG,
	"info":  INFO,
	"warn":  WARN,
	"error": ERROR,
	"fatal": FATAL,
}

// LogEntry represents a structured log entry
type LogEntry struct {
	Timestamp string         `json:"timestamp"`
	Level     string         `json:"level"`
	Message   string         `json:"message"`
	Fields    map[string]any `json:"fields,omitempty"`
}

// Logger provides structured logging with configurable output
type Logger struct {
	level    LogLevel
	filePath string
	file     *os.File
	encoder  *json.Encoder
	mu       sync.Mutex
	writers  []io.Writer
}

// NewLogger creates a new logger instance
func NewLogger(level, filePath string) (*Logger, error) {
	logLevel, ok := levelValues[level]
	if !ok {
		return nil, fmt.Errorf("invalid log level: %s", level)
	}

	l := &Logger{
		level:    logLevel,
		filePath: filePath,
		writers:  []io.Writer{os.Stderr},
	}

	// Set up file logging if path is provided
	if filePath != "" {
		file, err := os.OpenFile(filePath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
		if err != nil {
			return nil, fmt.Errorf("failed to open log file %s: %w", filePath, err)
		}
		l.file = file
		l.writers = append(l.writers, file)
	}

	// Create multi-writer for both outputs
	multiWriter := io.MultiWriter(l.writers...)
	l.encoder = json.NewEncoder(multiWriter)

	return l, nil
}

// Close closes the log file if it was opened
func (l *Logger) Close() error {
	l.mu.Lock()
	defer l.mu.Unlock()

	if l.file != nil {
		return l.file.Close()
	}
	return nil
}

// shouldLog checks if a message should be logged based on the current level
func (l *Logger) shouldLog(level LogLevel) bool {
	return level >= l.level
}

// log is the core logging method
func (l *Logger) log(level LogLevel, msg string, fields map[string]any) error {
	if !l.shouldLog(level) {
		return nil
	}

	l.mu.Lock()
	defer l.mu.Unlock()

	entry := LogEntry{
		Timestamp: time.Now().UTC().Format(time.RFC3339),
		Level:     levelNames[level],
		Message:   msg,
		Fields:    fields,
	}

	return l.encoder.Encode(entry)
}

// Debug logs a debug message
func (l *Logger) Debug(msg string, fields ...map[string]any) error {
	return l.log(DEBUG, msg, mergeFields(fields...))
}

// Info logs an info message
func (l *Logger) Info(msg string, fields ...map[string]any) error {
	return l.log(INFO, msg, mergeFields(fields...))
}

// Warn logs a warning message
func (l *Logger) Warn(msg string, fields ...map[string]any) error {
	return l.log(WARN, msg, mergeFields(fields...))
}

// Error logs an error message
func (l *Logger) Error(msg string, fields ...map[string]any) error {
	return l.log(ERROR, msg, mergeFields(fields...))
}

// Fatal logs a fatal message and exits the program
func (l *Logger) Fatal(msg string, fields ...map[string]any) {
	l.log(FATAL, msg, mergeFields(fields...))
	os.Exit(1)
}

// AddLog provides compatibility with the original API
func (l *Logger) AddLog(logLevel, msg string, args ...any) error {
	level, ok := levelValues[logLevel]
	if !ok {
		return fmt.Errorf("invalid log level: %s", logLevel)
	}

	// Convert args to fields map
	fields := make(map[string]any)
	for i := 0; i < len(args); i += 2 {
		if i+1 < len(args) {
			key := fmt.Sprintf("%v", args[i])
			fields[key] = args[i+1]
		}
	}

	return l.log(level, msg, fields)
}

// mergeFields combines multiple field maps
func mergeFields(fieldMaps ...map[string]any) map[string]any {
	if len(fieldMaps) == 0 {
		return nil
	}

	result := make(map[string]any)
	for _, fields := range fieldMaps {
		for k, v := range fields {
			result[k] = v
		}
	}
	return result
}

// WithFields returns a logger with pre-set fields
func (l *Logger) WithFields(fields map[string]any) *FieldLogger {
	return &FieldLogger{
		logger: l,
		fields: fields,
	}
}

// FieldLogger wraps Logger with pre-set fields
type FieldLogger struct {
	logger *Logger
	fields map[string]any
}

// Debug logs a debug message with pre-set fields
func (fl *FieldLogger) Debug(msg string, additionalFields ...map[string]any) error {
	fields := mergeFields(fl.fields)
	for _, f := range additionalFields {
		for k, v := range f {
			fields[k] = v
		}
	}
	return fl.logger.log(DEBUG, msg, fields)
}

// Info logs an info message with pre-set fields
func (fl *FieldLogger) Info(msg string, additionalFields ...map[string]any) error {
	fields := mergeFields(fl.fields)
	for _, f := range additionalFields {
		for k, v := range f {
			fields[k] = v
		}
	}
	return fl.logger.log(INFO, msg, fields)
}

// Warn logs a warning message with pre-set fields
func (fl *FieldLogger) Warn(msg string, additionalFields ...map[string]any) error {
	fields := mergeFields(fl.fields)
	for _, f := range additionalFields {
		for k, v := range f {
			fields[k] = v
		}
	}
	return fl.logger.log(WARN, msg, fields)
}

// Error logs an error message with pre-set fields
func (fl *FieldLogger) Error(msg string, additionalFields ...map[string]any) error {
	fields := mergeFields(fl.fields)
	for _, f := range additionalFields {
		for k, v := range f {
			fields[k] = v
		}
	}
	return fl.logger.log(ERROR, msg, fields)
}
