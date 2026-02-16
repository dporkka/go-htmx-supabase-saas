package logger

import (
	"fmt"
	"log"
	"os"
	"runtime"
	"strings"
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

func (l LogLevel) String() string {
	switch l {
	case DEBUG:
		return "DEBUG"
	case INFO:
		return "INFO"
	case WARN:
		return "WARN"
	case ERROR:
		return "ERROR"
	case FATAL:
		return "FATAL"
	default:
		return "UNKNOWN"
	}
}

// Logger is a structured logger for the application
type Logger struct {
	mu        sync.RWMutex
	level     LogLevel
	output    *log.Logger
	jsonMode  bool
	service   string
}

// NewLogger creates a new logger instance
func NewLogger() *Logger {
	level := INFO
	if os.Getenv("LOG_LEVEL") == "debug" {
		level = DEBUG
	}

	return &Logger{
		level:   level,
		output:  log.New(os.Stdout, "", 0),
		jsonMode: os.Getenv("LOG_FORMAT") == "json",
		service: "saas-platform",
	}
}

// SetLevel sets the minimum log level
func (l *Logger) SetLevel(level LogLevel) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.level = level
}

// Debug logs a debug message
func (l *Logger) Debug(args ...interface{}) {
	l.log(DEBUG, args...)
}

// Debugf logs a formatted debug message
func (l *Logger) Debugf(format string, args ...interface{}) {
	l.logf(DEBUG, format, args...)
}

// Info logs an info message
func (l *Logger) Info(args ...interface{}) {
	l.log(INFO, args...)
}

// Infof logs a formatted info message
func (l *Logger) Infof(format string, args ...interface{}) {
	l.logf(INFO, format, args...)
}

// Warn logs a warning message
func (l *Logger) Warn(args ...interface{}) {
	l.log(WARN, args...)
}

// Warnf logs a formatted warning message
func (l *Logger) Warnf(format string, args ...interface{}) {
	l.logf(WARN, format, args...)
}

// Error logs an error message
func (l *Logger) Error(args ...interface{}) {
	l.log(ERROR, args...)
}

// Errorf logs a formatted error message
func (l *Logger) Errorf(format string, args ...interface{}) {
	l.logf(ERROR, format, args...)
}

// Fatal logs a fatal message and exits
func (l *Logger) Fatal(args ...interface{}) {
	l.log(FATAL, args...)
	os.Exit(1)
}

// Fatalf logs a formatted fatal message and exits
func (l *Logger) Fatalf(format string, args ...interface{}) {
	l.logf(FATAL, format, args...)
	os.Exit(1)
}

func (l *Logger) log(level LogLevel, args ...interface{}) {
	if level < l.level {
		return
	}

	msg := fmt.Sprint(args...)
	l.output.Println(l.format(level, msg))
}

func (l *Logger) logf(level LogLevel, format string, args ...interface{}) {
	if level < l.level {
		return
	}

	msg := fmt.Sprintf(format, args...)
	l.output.Println(l.format(level, msg))
}

func (l *Logger) format(level LogLevel, msg string) string {
	if l.jsonMode {
		return l.formatJSON(level, msg)
	}
	return l.formatText(level, msg)
}

func (l *Logger) formatText(level LogLevel, msg string) string {
	timestamp := time.Now().Format("2006-01-02 15:04:05.000")
	caller := l.getCaller()
	return fmt.Sprintf("[%s] %s | %s | %s | %s",
		timestamp,
		level.String(),
		l.service,
		caller,
		msg,
	)
}

func (l *Logger) formatJSON(level LogLevel, msg string) string {
	timestamp := time.Now().UTC().Format(time.RFC3339Nano)
	caller := l.getCaller()
	return fmt.Sprintf(`{"timestamp":"%s","level":"%s","service":"%s","caller":"%s","message":"%s"}`,
		timestamp,
		level.String(),
		l.service,
		caller,
		escapeJSON(msg),
	)
}

func (l *Logger) getCaller() string {
	_, file, line, ok := runtime.Caller(4)
	if !ok {
		return "unknown"
	}

	// Get the short file name
	parts := strings.Split(file, "/")
	if len(parts) > 2 {
		file = strings.Join(parts[len(parts)-2:], "/")
	}

	return fmt.Sprintf("%s:%d", file, line)
}

func escapeJSON(s string) string {
	s = strings.ReplaceAll(s, `\`, `\\`)
	s = strings.ReplaceAll(s, `"`, `\"`)
	s = strings.ReplaceAll(s, "\n", `\n`)
	s = strings.ReplaceAll(s, "\r", `\r`)
	s = strings.ReplaceAll(s, "\t", `\t`)
	return s
}
