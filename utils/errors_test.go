package utils

import (
	"net/http"
	"net/url"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
)

func TestAppError_Error(t *testing.T) {
	tests := []struct {
		name     string
		appError *AppError
		expected string
	}{
		{
			name: "Error with details",
			appError: &AppError{
				Code:    "TEST_ERROR",
				Message: "Test message",
				Details: "Additional details",
			},
			expected: "TEST_ERROR: Test message - Additional details",
		},
		{
			name: "Error without details",
			appError: &AppError{
				Code:    "TEST_ERROR",
				Message: "Test message",
			},
			expected: "TEST_ERROR: Test message",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.appError.Error()
			if result != tt.expected {
				t.Errorf("Error() = %v, expected %v", result, tt.expected)
			}
		})
	}
}

func TestNewAppError(t *testing.T) {
	code := "TEST_CODE"
	message := "Test message"
	httpStatus := http.StatusBadRequest

	appErr := NewAppError(code, message, httpStatus)

	if appErr.Code != code {
		t.Errorf("Code = %v, expected %v", appErr.Code, code)
	}

	if appErr.Message != message {
		t.Errorf("Message = %v, expected %v", appErr.Message, message)
	}

	if appErr.HTTPStatus != httpStatus {
		t.Errorf("HTTPStatus = %v, expected %v", appErr.HTTPStatus, httpStatus)
	}

	if appErr.CorrelationID == "" {
		t.Error("CorrelationID should not be empty")
	}

	if appErr.Timestamp.IsZero() {
		t.Error("Timestamp should not be zero")
	}

	// Check timestamp is recent (within last second)
	if time.Since(appErr.Timestamp) > time.Second {
		t.Error("Timestamp should be recent")
	}
}

func TestAppError_WithDetails(t *testing.T) {
	appErr := NewAppError("TEST", "Test", http.StatusBadRequest)
	details := "Additional details"

	result := appErr.WithDetails(details)

	if result.Details != details {
		t.Errorf("Details = %v, expected %v", result.Details, details)
	}

	// Should return the same instance
	if result != appErr {
		t.Error("WithDetails should return the same instance")
	}
}

func TestAppError_WithCorrelationID(t *testing.T) {
	appErr := NewAppError("TEST", "Test", http.StatusBadRequest)
	correlationID := "test-correlation-id"

	result := appErr.WithCorrelationID(correlationID)

	if result.CorrelationID != correlationID {
		t.Errorf("CorrelationID = %v, expected %v", result.CorrelationID, correlationID)
	}

	// Should return the same instance
	if result != appErr {
		t.Error("WithCorrelationID should return the same instance")
	}
}

func TestPredefinedErrorConstructors(t *testing.T) {
	tests := []struct {
		name           string
		errorFunc      func() *AppError
		expectedCode   string
		expectedStatus int
	}{
		{
			name: "ErrRoomNotFoundError",
			errorFunc: func() *AppError {
				return ErrRoomNotFoundError("123456")
			},
			expectedCode:   ErrRoomNotFound,
			expectedStatus: http.StatusNotFound,
		},
		{
			name: "ErrRoomExpiredError",
			errorFunc: func() *AppError {
				return ErrRoomExpiredError("123456")
			},
			expectedCode:   ErrRoomExpired,
			expectedStatus: http.StatusGone,
		},
		{
			name: "ErrOutsideRadiusError",
			errorFunc: func() *AppError {
				return ErrOutsideRadiusError(1500.0, 1000)
			},
			expectedCode:   ErrOutsideRadius,
			expectedStatus: http.StatusForbidden,
		},
		{
			name: "ErrInvalidLocationError",
			errorFunc: func() *AppError {
				return ErrInvalidLocationError("Invalid coordinates")
			},
			expectedCode:   ErrInvalidLocation,
			expectedStatus: http.StatusBadRequest,
		},
		{
			name: "ErrPermissionDeniedError",
			errorFunc: func() *AppError {
				return ErrPermissionDeniedError("delete room")
			},
			expectedCode:   ErrPermissionDenied,
			expectedStatus: http.StatusForbidden,
		},
		{
			name: "ErrInvalidRoomIDError",
			errorFunc: func() *AppError {
				return ErrInvalidRoomIDError("invalid")
			},
			expectedCode:   ErrInvalidRoomID,
			expectedStatus: http.StatusBadRequest,
		},
		{
			name: "ErrUserNotFoundError",
			errorFunc: func() *AppError {
				return ErrUserNotFoundError("session-123")
			},
			expectedCode:   ErrUserNotFound,
			expectedStatus: http.StatusNotFound,
		},
		{
			name: "ErrInvalidSessionError",
			errorFunc: func() *AppError {
				return ErrInvalidSessionError()
			},
			expectedCode:   ErrInvalidSession,
			expectedStatus: http.StatusUnauthorized,
		},
		{
			name: "ErrRateLimitExceededError",
			errorFunc: func() *AppError {
				return ErrRateLimitExceededError("10 requests per minute")
			},
			expectedCode:   ErrRateLimitExceeded,
			expectedStatus: http.StatusTooManyRequests,
		},
		{
			name: "ErrBadRequestError",
			errorFunc: func() *AppError {
				return ErrBadRequestError("Invalid input")
			},
			expectedCode:   ErrBadRequest,
			expectedStatus: http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.errorFunc()

			if err.Code != tt.expectedCode {
				t.Errorf("Code = %v, expected %v", err.Code, tt.expectedCode)
			}

			if err.HTTPStatus != tt.expectedStatus {
				t.Errorf("HTTPStatus = %v, expected %v", err.HTTPStatus, tt.expectedStatus)
			}

			if err.Details == "" {
				t.Error("Details should not be empty for predefined errors")
			}

			if err.CorrelationID == "" {
				t.Error("CorrelationID should not be empty")
			}
		})
	}
}

func TestNewDatabaseError(t *testing.T) {
	operation := "insert user"
	originalErr := &AppError{Code: "ORIGINAL", Message: "Original error"}

	dbErr := NewDatabaseError(operation, originalErr)

	if dbErr.Code != ErrDatabaseError {
		t.Errorf("Code = %v, expected %v", dbErr.Code, ErrDatabaseError)
	}

	if dbErr.HTTPStatus != http.StatusInternalServerError {
		t.Errorf("HTTPStatus = %v, expected %v", dbErr.HTTPStatus, http.StatusInternalServerError)
	}

	if dbErr.Details == "" {
		t.Error("Details should not be empty")
	}

	if dbErr.CorrelationID == "" {
		t.Error("CorrelationID should not be empty")
	}
}

func TestNewWebSocketError(t *testing.T) {
	details := "Connection lost"

	wsErr := NewWebSocketError(details)

	if wsErr.Code != ErrWebSocketError {
		t.Errorf("Code = %v, expected %v", wsErr.Code, ErrWebSocketError)
	}

	if wsErr.HTTPStatus != http.StatusInternalServerError {
		t.Errorf("HTTPStatus = %v, expected %v", wsErr.HTTPStatus, http.StatusInternalServerError)
	}

	if wsErr.Details != details {
		t.Errorf("Details = %v, expected %v", wsErr.Details, details)
	}
}

func TestNewValidationError(t *testing.T) {
	field := "username"
	message := "must be at least 3 characters"

	valErr := NewValidationError(field, message)

	if valErr.Code != ErrValidationError {
		t.Errorf("Code = %v, expected %v", valErr.Code, ErrValidationError)
	}

	if valErr.HTTPStatus != http.StatusBadRequest {
		t.Errorf("HTTPStatus = %v, expected %v", valErr.HTTPStatus, http.StatusBadRequest)
	}

	expectedDetails := "Field 'username': must be at least 3 characters"
	if valErr.Details != expectedDetails {
		t.Errorf("Details = %v, expected %v", valErr.Details, expectedDetails)
	}
}

func TestNewInternalError(t *testing.T) {
	details := "Something went wrong"

	intErr := NewInternalError(details)

	if intErr.Code != ErrInternalError {
		t.Errorf("Code = %v, expected %v", intErr.Code, ErrInternalError)
	}

	if intErr.HTTPStatus != http.StatusInternalServerError {
		t.Errorf("HTTPStatus = %v, expected %v", intErr.HTTPStatus, http.StatusInternalServerError)
	}

	if intErr.Details != details {
		t.Errorf("Details = %v, expected %v", intErr.Details, details)
	}
}

func TestGetCorrelationID(t *testing.T) {
	gin.SetMode(gin.TestMode)

	t.Run("From context", func(t *testing.T) {
		w := &testResponseWriter{header: make(http.Header)}
		c, _ := gin.CreateTestContext(w)
		c.Request = &http.Request{
			Method: "GET",
			URL:    &url.URL{Path: "/test"},
			Header: make(http.Header),
		}
		c.Set("correlation_id", "context-correlation-id")

		correlationID := GetCorrelationID(c)
		if correlationID != "context-correlation-id" {
			t.Errorf("Expected context correlation ID, got %v", correlationID)
		}
	})

	t.Run("Generate new", func(t *testing.T) {
		w := &testResponseWriter{header: make(http.Header)}
		c, _ := gin.CreateTestContext(w)
		c.Request = &http.Request{
			Method: "GET",
			URL:    &url.URL{Path: "/test"},
			Header: make(http.Header),
		}

		correlationID := GetCorrelationID(c)
		if correlationID == "" {
			t.Error("Generated correlation ID should not be empty")
		}
	})
}

func TestSetCorrelationID(t *testing.T) {
	gin.SetMode(gin.TestMode)
	w := &testResponseWriter{header: make(http.Header)}
	c, _ := gin.CreateTestContext(w)
	c.Request = &http.Request{
		Method: "GET",
		URL:    &url.URL{Path: "/test"},
		Header: make(http.Header),
	}
	correlationID := "test-correlation-id"

	SetCorrelationID(c, correlationID)

	// Check context
	if value, exists := c.Get("correlation_id"); !exists || value != correlationID {
		t.Errorf("Context correlation_id = %v, expected %v", value, correlationID)
	}

	// Check header
	if header := w.Header().Get("X-Correlation-ID"); header != correlationID {
		t.Errorf("Header X-Correlation-ID = %v, expected %v", header, correlationID)
	}
}

// testResponseWriter is a simple implementation for testing
type testResponseWriter struct {
	header http.Header
	status int
}

func (w *testResponseWriter) Header() http.Header {
	return w.header
}

func (w *testResponseWriter) Write(data []byte) (int, error) {
	return len(data), nil
}

func (w *testResponseWriter) WriteHeader(statusCode int) {
	w.status = statusCode
}

func TestErrorConstants(t *testing.T) {
	constants := map[string]string{
		ErrRoomNotFound:      "ROOM_NOT_FOUND",
		ErrRoomExpired:       "ROOM_EXPIRED",
		ErrOutsideRadius:     "OUTSIDE_RADIUS",
		ErrRoomFull:          "ROOM_FULL",
		ErrInvalidLocation:   "INVALID_LOCATION",
		ErrPermissionDenied:  "PERMISSION_DENIED",
		ErrInvalidRoomID:     "INVALID_ROOM_ID",
		ErrDatabaseError:     "DATABASE_ERROR",
		ErrWebSocketError:    "WEBSOCKET_ERROR",
		ErrValidationError:   "VALIDATION_ERROR",
		ErrUserNotFound:      "USER_NOT_FOUND",
		ErrInvalidSession:    "INVALID_SESSION",
		ErrRateLimitExceeded: "RATE_LIMIT_EXCEEDED",
		ErrInternalError:     "INTERNAL_ERROR",
		ErrBadRequest:        "BAD_REQUEST",
		ErrUnauthorized:      "UNAUTHORIZED",
		ErrForbidden:         "FORBIDDEN",
		ErrConflict:          "CONFLICT",
	}

	for constant, expected := range constants {
		if constant != expected {
			t.Errorf("Constant %v = %v, expected %v", constant, constant, expected)
		}
	}
}