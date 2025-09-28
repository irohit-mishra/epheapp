package utils

import (
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// AppError represents a structured application error
type AppError struct {
	Code         string    `json:"code"`
	Message      string    `json:"message"`
	Details      string    `json:"details,omitempty"`
	HTTPStatus   int       `json:"-"`
	CorrelationID string   `json:"correlation_id,omitempty"`
	Timestamp    time.Time `json:"timestamp"`
}

// Error implements the error interface
func (ae *AppError) Error() string {
	if ae.Details != "" {
		return fmt.Sprintf("%s: %s - %s", ae.Code, ae.Message, ae.Details)
	}
	return fmt.Sprintf("%s: %s", ae.Code, ae.Message)
}

// NewAppError creates a new AppError with correlation ID
func NewAppError(code, message string, httpStatus int) *AppError {
	return &AppError{
		Code:         code,
		Message:      message,
		HTTPStatus:   httpStatus,
		CorrelationID: uuid.New().String(),
		Timestamp:    time.Now(),
	}
}

// WithDetails adds details to an AppError
func (ae *AppError) WithDetails(details string) *AppError {
	ae.Details = details
	return ae
}

// WithCorrelationID sets a specific correlation ID
func (ae *AppError) WithCorrelationID(correlationID string) *AppError {
	ae.CorrelationID = correlationID
	return ae
}

// Error codes constants
const (
	ErrRoomNotFound     = "ROOM_NOT_FOUND"
	ErrRoomExpired      = "ROOM_EXPIRED"
	ErrOutsideRadius    = "OUTSIDE_RADIUS"
	ErrRoomFull         = "ROOM_FULL"
	ErrInvalidLocation  = "INVALID_LOCATION"
	ErrPermissionDenied = "PERMISSION_DENIED"
	ErrInvalidRoomID    = "INVALID_ROOM_ID"
	ErrDatabaseError    = "DATABASE_ERROR"
	ErrWebSocketError   = "WEBSOCKET_ERROR"
	ErrValidationError  = "VALIDATION_ERROR"
	ErrUserNotFound     = "USER_NOT_FOUND"
	ErrInvalidSession   = "INVALID_SESSION"
	ErrRateLimitExceeded = "RATE_LIMIT_EXCEEDED"
	ErrInternalError    = "INTERNAL_ERROR"
	ErrBadRequest       = "BAD_REQUEST"
	ErrUnauthorized     = "UNAUTHORIZED"
	ErrForbidden        = "FORBIDDEN"
	ErrConflict         = "CONFLICT"
)

// Predefined error constructors
func ErrRoomNotFoundError(roomID string) *AppError {
	return NewAppError(ErrRoomNotFound, "Room not found", http.StatusNotFound).
		WithDetails(fmt.Sprintf("Room with ID '%s' does not exist", roomID))
}

func ErrRoomExpiredError(roomID string) *AppError {
	return NewAppError(ErrRoomExpired, "Room has expired", http.StatusGone).
		WithDetails(fmt.Sprintf("Room '%s' is no longer active", roomID))
}

func ErrOutsideRadiusError(distance float64, maxRadius int) *AppError {
	return NewAppError(ErrOutsideRadius, "User is outside room radius", http.StatusForbidden).
		WithDetails(fmt.Sprintf("Distance %.2fm exceeds room radius %dm", distance, maxRadius))
}

func ErrInvalidLocationError(details string) *AppError {
	return NewAppError(ErrInvalidLocation, "Invalid location coordinates", http.StatusBadRequest).
		WithDetails(details)
}

func ErrPermissionDeniedError(action string) *AppError {
	return NewAppError(ErrPermissionDenied, "Permission denied", http.StatusForbidden).
		WithDetails(fmt.Sprintf("Not authorized to perform action: %s", action))
}

func ErrInvalidRoomIDError(roomID string) *AppError {
	return NewAppError(ErrInvalidRoomID, "Invalid room ID format", http.StatusBadRequest).
		WithDetails(fmt.Sprintf("Room ID '%s' must be a 6-digit code", roomID))
}

func NewDatabaseError(operation string, err error) *AppError {
	return NewAppError(ErrDatabaseError, "Database operation failed", http.StatusInternalServerError).
		WithDetails(fmt.Sprintf("Operation '%s' failed: %v", operation, err))
}

func NewWebSocketError(details string) *AppError {
	return NewAppError(ErrWebSocketError, "WebSocket connection error", http.StatusInternalServerError).
		WithDetails(details)
}

func NewValidationError(field, message string) *AppError {
	return NewAppError(ErrValidationError, "Validation failed", http.StatusBadRequest).
		WithDetails(fmt.Sprintf("Field '%s': %s", field, message))
}

func ErrUserNotFoundError(sessionID string) *AppError {
	return NewAppError(ErrUserNotFound, "User not found", http.StatusNotFound).
		WithDetails(fmt.Sprintf("User with session ID '%s' does not exist", sessionID))
}

func ErrInvalidSessionError() *AppError {
	return NewAppError(ErrInvalidSession, "Invalid or expired session", http.StatusUnauthorized).
		WithDetails("Please create a new user session")
}

func ErrRateLimitExceededError(limit string) *AppError {
	return NewAppError(ErrRateLimitExceeded, "Rate limit exceeded", http.StatusTooManyRequests).
		WithDetails(fmt.Sprintf("Exceeded rate limit: %s", limit))
}

func NewInternalError(details string) *AppError {
	return NewAppError(ErrInternalError, "Internal server error", http.StatusInternalServerError).
		WithDetails(details)
}

func ErrBadRequestError(details string) *AppError {
	return NewAppError(ErrBadRequest, "Bad request", http.StatusBadRequest).
		WithDetails(details)
}

// GetCorrelationID extracts correlation ID from gin context or generates a new one
func GetCorrelationID(c *gin.Context) string {
	if correlationID := c.GetHeader("X-Correlation-ID"); correlationID != "" {
		return correlationID
	}
	if correlationID, exists := c.Get("correlation_id"); exists {
		if id, ok := correlationID.(string); ok {
			return id
		}
	}
	return uuid.New().String()
}

// SetCorrelationID sets correlation ID in gin context
func SetCorrelationID(c *gin.Context, correlationID string) {
	c.Set("correlation_id", correlationID)
	c.Header("X-Correlation-ID", correlationID)
}