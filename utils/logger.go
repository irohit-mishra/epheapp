package utils

import (
	"fmt"
	"log"
	"os"
	"runtime"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

// LogLevel represents different log levels
type LogLevel int

const (
	DEBUG LogLevel = iota
	INFO
	WARN
	ERROR
	FATAL
)

// String returns the string representation of LogLevel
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

// Logger provides structured logging with correlation IDs
type Logger struct {
	level  LogLevel
	logger *log.Logger
}

// NewLogger creates a new logger instance
func NewLogger(level LogLevel) *Logger {
	return &Logger{
		level:  level,
		logger: log.New(os.Stdout, "", 0),
	}
}

// logMessage formats and logs a message with correlation ID
func (l *Logger) logMessage(level LogLevel, correlationID, message string, args ...interface{}) {
	if level < l.level {
		return
	}

	timestamp := time.Now().Format("2006-01-02T15:04:05.000Z")
	
	// Get caller information
	_, file, line, ok := runtime.Caller(2)
	caller := "unknown"
	if ok {
		// Extract just the filename from the full path
		parts := strings.Split(file, "/")
		if len(parts) > 0 {
			caller = fmt.Sprintf("%s:%d", parts[len(parts)-1], line)
		}
	}

	formattedMessage := fmt.Sprintf(message, args...)
	
	logEntry := fmt.Sprintf("[%s] %s [%s] [%s] %s",
		timestamp,
		level.String(),
		correlationID,
		caller,
		formattedMessage,
	)

	l.logger.Println(logEntry)
}

// Debug logs a debug message
func (l *Logger) Debug(correlationID, message string, args ...interface{}) {
	l.logMessage(DEBUG, correlationID, message, args...)
}

// Info logs an info message
func (l *Logger) Info(correlationID, message string, args ...interface{}) {
	l.logMessage(INFO, correlationID, message, args...)
}

// Warn logs a warning message
func (l *Logger) Warn(correlationID, message string, args ...interface{}) {
	l.logMessage(WARN, correlationID, message, args...)
}

// Error logs an error message
func (l *Logger) Error(correlationID, message string, args ...interface{}) {
	l.logMessage(ERROR, correlationID, message, args...)
}

// Fatal logs a fatal message and exits
func (l *Logger) Fatal(correlationID, message string, args ...interface{}) {
	l.logMessage(FATAL, correlationID, message, args...)
	os.Exit(1)
}

// LogError logs an AppError with full context
func (l *Logger) LogError(err *AppError) {
	l.Error(err.CorrelationID, "Application error: %s - %s", err.Code, err.Error())
}

// LogPanic logs panic recovery information
func (l *Logger) LogPanic(correlationID string, recovered interface{}) {
	l.Error(correlationID, "Panic recovered: %v", recovered)
}

// Global logger instance
var globalLogger = NewLogger(INFO)

// SetLogLevel sets the global log level
func SetLogLevel(level LogLevel) {
	globalLogger.level = level
}

// Convenience functions using global logger
func LogDebug(correlationID, message string, args ...interface{}) {
	globalLogger.Debug(correlationID, message, args...)
}

func LogInfo(correlationID, message string, args ...interface{}) {
	globalLogger.Info(correlationID, message, args...)
}

func LogWarn(correlationID, message string, args ...interface{}) {
	globalLogger.Warn(correlationID, message, args...)
}

func LogError(correlationID, message string, args ...interface{}) {
	globalLogger.Error(correlationID, message, args...)
}

func LogFatal(correlationID, message string, args ...interface{}) {
	globalLogger.Fatal(correlationID, message, args...)
}

func LogAppError(err *AppError) {
	globalLogger.LogError(err)
}

func LogPanic(correlationID string, recovered interface{}) {
	globalLogger.LogPanic(correlationID, recovered)
}

// LoggerMiddleware adds correlation ID and request logging
func LoggerMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		correlationID := GetCorrelationID(c)
		SetCorrelationID(c, correlationID)

		// Log request start
		LogInfo(correlationID, "Request started: %s %s", c.Request.Method, c.Request.URL.Path)

		c.Next()

		// Log request completion
		duration := time.Since(start)
		status := c.Writer.Status()
		
		if status >= 400 {
			LogError(correlationID, "Request completed: %s %s - Status: %d, Duration: %v",
				c.Request.Method, c.Request.URL.Path, status, duration)
		} else {
			LogInfo(correlationID, "Request completed: %s %s - Status: %d, Duration: %v",
				c.Request.Method, c.Request.URL.Path, status, duration)
		}
	}
}