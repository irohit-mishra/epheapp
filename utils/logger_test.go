package utils

import (
	"bytes"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestLogLevel_String(t *testing.T) {
	tests := []struct {
		level    LogLevel
		expected string
	}{
		{DEBUG, "DEBUG"},
		{INFO, "INFO"},
		{WARN, "WARN"},
		{ERROR, "ERROR"},
		{FATAL, "FATAL"},
		{LogLevel(999), "UNKNOWN"},
	}

	for _, tt := range tests {
		t.Run(tt.expected, func(t *testing.T) {
			result := tt.level.String()
			if result != tt.expected {
				t.Errorf("String() = %v, expected %v", result, tt.expected)
			}
		})
	}
}

func TestNewLogger(t *testing.T) {
	logger := NewLogger(INFO)

	if logger == nil {
		t.Fatal("NewLogger should return a non-nil logger")
	}

	if logger.level != INFO {
		t.Errorf("Logger level = %v, expected %v", logger.level, INFO)
	}

	if logger.logger == nil {
		t.Error("Logger should have a non-nil internal logger")
	}
}

func TestLogger_LogMessage(t *testing.T) {
	// Capture log output
	var buf bytes.Buffer
	logger := &Logger{
		level:  DEBUG,
		logger: log.New(&buf, "", 0),
	}

	correlationID := "test-correlation-id"
	message := "Test message with %s"
	arg := "argument"

	logger.logMessage(INFO, correlationID, message, arg)

	output := buf.String()

	// Check that output contains expected components
	if !strings.Contains(output, "INFO") {
		t.Error("Output should contain log level")
	}

	if !strings.Contains(output, correlationID) {
		t.Error("Output should contain correlation ID")
	}

	if !strings.Contains(output, "Test message with argument") {
		t.Error("Output should contain formatted message")
	}

	// Check timestamp format (should start with year)
	if !strings.Contains(output, "2024") && !strings.Contains(output, "2025") {
		t.Error("Output should contain timestamp")
	}

	// Check caller information (should contain filename:line)
	if !strings.Contains(output, ".go:") {
		t.Error("Output should contain caller information")
	}
}

func TestLogger_LogLevelFiltering(t *testing.T) {
	var buf bytes.Buffer
	logger := &Logger{
		level:  WARN,
		logger: log.New(&buf, "", 0),
	}

	correlationID := "test-id"

	// These should not be logged (below WARN level)
	logger.Debug(correlationID, "Debug message")
	logger.Info(correlationID, "Info message")

	// These should be logged (WARN level and above)
	logger.Warn(correlationID, "Warn message")
	logger.Error(correlationID, "Error message")

	output := buf.String()

	if strings.Contains(output, "Debug message") {
		t.Error("Debug message should not be logged when level is WARN")
	}

	if strings.Contains(output, "Info message") {
		t.Error("Info message should not be logged when level is WARN")
	}

	if !strings.Contains(output, "Warn message") {
		t.Error("Warn message should be logged when level is WARN")
	}

	if !strings.Contains(output, "Error message") {
		t.Error("Error message should be logged when level is WARN")
	}
}

func TestLogger_LogError(t *testing.T) {
	var buf bytes.Buffer
	logger := &Logger{
		level:  DEBUG,
		logger: log.New(&buf, "", 0),
	}

	appErr := NewAppError("TEST_ERROR", "Test error message", http.StatusBadRequest).
		WithDetails("Additional details").
		WithCorrelationID("test-correlation-id")

	logger.LogError(appErr)

	output := buf.String()

	if !strings.Contains(output, "ERROR") {
		t.Error("Output should contain ERROR level")
	}

	if !strings.Contains(output, "test-correlation-id") {
		t.Error("Output should contain correlation ID")
	}

	if !strings.Contains(output, "TEST_ERROR") {
		t.Error("Output should contain error code")
	}

	if !strings.Contains(output, "Test error message") {
		t.Error("Output should contain error message")
	}
}

func TestLogger_LogPanic(t *testing.T) {
	var buf bytes.Buffer
	logger := &Logger{
		level:  DEBUG,
		logger: log.New(&buf, "", 0),
	}

	correlationID := "panic-correlation-id"
	recovered := "panic: something went wrong"

	logger.LogPanic(correlationID, recovered)

	output := buf.String()

	if !strings.Contains(output, "ERROR") {
		t.Error("Panic should be logged as ERROR level")
	}

	if !strings.Contains(output, correlationID) {
		t.Error("Output should contain correlation ID")
	}

	if !strings.Contains(output, "Panic recovered") {
		t.Error("Output should indicate panic recovery")
	}

	recoveredStr := fmt.Sprintf("%v", recovered)
	if !strings.Contains(output, recoveredStr) {
		t.Error("Output should contain panic details")
	}
}

func TestSetLogLevel(t *testing.T) {
	originalLevel := globalLogger.level

	// Test setting different levels
	SetLogLevel(DEBUG)
	if globalLogger.level != DEBUG {
		t.Errorf("Global logger level = %v, expected %v", globalLogger.level, DEBUG)
	}

	SetLogLevel(ERROR)
	if globalLogger.level != ERROR {
		t.Errorf("Global logger level = %v, expected %v", globalLogger.level, ERROR)
	}

	// Restore original level
	globalLogger.level = originalLevel
}

func TestGlobalLoggerFunctions(t *testing.T) {
	// Save original logger and replace with test logger
	originalLogger := globalLogger
	var buf bytes.Buffer
	globalLogger = &Logger{
		level:  DEBUG,
		logger: log.New(&buf, "", 0),
	}
	defer func() {
		globalLogger = originalLogger
	}()

	correlationID := "global-test-id"

	// Test global logging functions
	LogDebug(correlationID, "Debug message")
	LogInfo(correlationID, "Info message")
	LogWarn(correlationID, "Warn message")
	LogError(correlationID, "Error message")

	// Test LogAppError
	appErr := NewAppError("TEST", "Test error", http.StatusBadRequest).
		WithCorrelationID(correlationID)
	LogAppError(appErr)

	// Test LogPanic
	LogPanic(correlationID, "test panic")

	output := buf.String()

	// Verify output contains expected messages
	if !strings.Contains(output, correlationID) {
		t.Error("Output should contain correlation ID")
	}

	if !strings.Contains(output, "Info message") {
		t.Error("Output should contain info message")
	}
}

func TestLoggerMiddleware(t *testing.T) {
	gin.SetMode(gin.TestMode)

	// Save original logger and replace with test logger
	originalLogger := globalLogger
	var buf bytes.Buffer
	globalLogger = &Logger{
		level:  DEBUG,
		logger: log.New(&buf, "", 0),
	}
	defer func() {
		globalLogger = originalLogger
	}()

	// Create test context
	w := &testResponseWriter{header: make(http.Header)}
	c, _ := gin.CreateTestContext(w)
	c.Request = &http.Request{
		Method: "GET",
		URL:    &url.URL{Path: "/test"},
		Header: make(http.Header),
	}

	// Create middleware
	middleware := LoggerMiddleware()

	// Execute middleware
	middleware(c)

	output := buf.String()

	// Verify correlation ID was set
	correlationID, exists := c.Get("correlation_id")
	if !exists {
		t.Error("Correlation ID should be set in context")
	}

	if correlationID == "" {
		t.Error("Correlation ID should not be empty")
	}

	// Verify header was set
	if header := w.Header().Get("X-Correlation-ID"); header == "" {
		t.Error("X-Correlation-ID header should be set")
	}

	// Verify logging occurred
	if !strings.Contains(output, "Request started") {
		t.Error("Should log request start")
	}

	if !strings.Contains(output, "Request completed") {
		t.Error("Should log request completion")
	}

	if !strings.Contains(output, "GET /test") {
		t.Error("Should log request method and path")
	}
}

func TestLoggerMiddleware_WithError(t *testing.T) {
	gin.SetMode(gin.TestMode)

	// Save original logger and replace with test logger
	originalLogger := globalLogger
	var buf bytes.Buffer
	globalLogger = &Logger{
		level:  DEBUG,
		logger: log.New(&buf, "", 0),
	}
	defer func() {
		globalLogger = originalLogger
	}()

	// Create test context with error status
	w := &testResponseWriter{header: make(http.Header)}
	c, _ := gin.CreateTestContext(w)
	c.Request = &http.Request{
		Method: "POST",
		URL:    &url.URL{Path: "/error"},
		Header: make(http.Header),
	}

	// Create middleware
	middleware := LoggerMiddleware()

	// Set status before executing middleware to simulate error
	c.Status(http.StatusInternalServerError)
	
	// Execute middleware
	middleware(c)

	output := buf.String()

	// Verify logging occurred
	if !strings.Contains(output, "Request started") {
		t.Error("Should log request start")
	}

	if !strings.Contains(output, "Request completed") {
		t.Error("Should log request completion")
	}

	// Verify status was set
	if c.Writer.Status() != http.StatusInternalServerError {
		t.Errorf("Status = %v, expected %v", c.Writer.Status(), http.StatusInternalServerError)
	}
}

func TestLoggerMiddleware_WithCorrelationIDHeader(t *testing.T) {
	gin.SetMode(gin.TestMode)

	// Create test context
	w := &testResponseWriter{header: make(http.Header)}
	c, _ := gin.CreateTestContext(w)
	c.Request = &http.Request{
		Method: "GET",
		URL:    &url.URL{Path: "/test"},
		Header: make(http.Header),
	}

	// Create and execute middleware
	middleware := LoggerMiddleware()
	middleware(c)

	// Verify correlation ID was set
	correlationID, exists := c.Get("correlation_id")
	if !exists {
		t.Error("Correlation ID should be set in context")
	}

	if correlationID == "" {
		t.Error("Correlation ID should not be empty")
	}

	// Verify header was set
	if header := w.Header().Get("X-Correlation-ID"); header == "" {
		t.Error("X-Correlation-ID header should be set")
	}
}

// Benchmark tests
func BenchmarkLogger_Info(b *testing.B) {
	logger := NewLogger(INFO)
	correlationID := "benchmark-id"

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		logger.Info(correlationID, "Benchmark message %d", i)
	}
}

func BenchmarkLoggerMiddleware(b *testing.B) {
	gin.SetMode(gin.TestMode)
	middleware := LoggerMiddleware()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		w := &testResponseWriter{header: make(http.Header)}
		c, _ := gin.CreateTestContext(w)
		c.Request = &http.Request{
			Method: "GET",
			URL:    &url.URL{Path: "/benchmark"},
			Header: make(http.Header),
		}
		middleware(c)
	}
}

