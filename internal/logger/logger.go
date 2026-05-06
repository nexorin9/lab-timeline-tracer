package logger

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"time"
)

// Level represents log level
type Level string

const (
	LevelDebug Level = "debug"
	LevelInfo  Level = "info"
	LevelWarn  Level = "warn"
	LevelError Level = "error"
)

// Logger is a structured logger
type Logger struct {
	output io.Writer
	level  Level
}

// Entry represents a log entry
type Entry struct {
	Time    string `json:"time"`
	Level   string `json:"level"`
	Message string `json:"message"`
}

var defaultLogger *Logger

// Init initializes the global logger with the given output and level
func Init(output io.Writer, level string) {
	defaultLogger = &Logger{
		output: output,
		level:  parseLevel(level),
	}
}

// Debug logs a debug message
func Debug(msg string, args ...interface{}) {
	log(LevelDebug, msg, args...)
}

// Info logs an info message
func Info(msg string, args ...interface{}) {
	log(LevelInfo, msg, args...)
}

// Warn logs a warning message
func Warn(msg string, args ...interface{}) {
	log(LevelWarn, msg, args...)
}

// Error logs an error message
func Error(msg string, args ...interface{}) {
	log(LevelError, msg, args...)
}

func log(level Level, msg string, args ...interface{}) {
	entry := Entry{
		Time:    time.Now().Format(time.RFC3339),
		Level:   string(level),
		Message: fmt.Sprintf(msg, args...),
	}
	data, err := json.Marshal(entry)
	if err != nil {
		return
	}
	defaultLogger.output.Write(data)
	defaultLogger.output.Write([]byte("\n"))
}

func parseLevel(level string) Level {
	switch level {
	case "debug":
		return LevelDebug
	case "warn":
		return LevelWarn
	case "error":
		return LevelError
	default:
		return LevelInfo
	}
}

// SetOutput sets the output writer for the default logger
func SetOutput(output io.Writer) {
	if defaultLogger != nil {
		defaultLogger.output = output
	}
}

// GetOutput returns the current output writer
func GetOutput() io.Writer {
	if defaultLogger != nil {
		return defaultLogger.output
	}
	return os.Stdout
}

// SyncFlush flushes any buffered logs (no-op for this implementation)
func SyncFlush() {
	// no-op for JSON writer
}