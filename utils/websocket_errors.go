package utils

import (
	"encoding/json"
	"fmt"

	"github.com/gorilla/websocket"
)

// WebSocketErrorMessage represents an error message sent over WebSocket
type WebSocketErrorMessage struct {
	Type          string `json:"type"`
	Code          string `json:"code"`
	Message       string `json:"message"`
	Details       string `json:"details,omitempty"`
	CorrelationID string `json:"correlation_id,omitempty"`
}

// WebSocketError represents a WebSocket-specific error
type WebSocketError struct {
	*AppError
	Connection *websocket.Conn
}

// NewWebSocketErrorWithConn creates a new WebSocket error with connection
func NewWebSocketErrorWithConn(conn *websocket.Conn, code, message string) *WebSocketError {
	return &WebSocketError{
		AppError:   NewAppError(code, message, 0), // HTTP status not relevant for WebSocket
		Connection: conn,
	}
}

// SendError sends an error message over the WebSocket connection
func (wse *WebSocketError) SendError() error {
	if wse.Connection == nil {
		return fmt.Errorf("no WebSocket connection available")
	}

	errorMsg := WebSocketErrorMessage{
		Type:          "error",
		Code:          wse.Code,
		Message:       wse.Message,
		Details:       wse.Details,
		CorrelationID: wse.CorrelationID,
	}

	return wse.Connection.WriteJSON(errorMsg)
}

// SendWebSocketError sends an error message over WebSocket and logs it
func SendWebSocketError(conn *websocket.Conn, appErr *AppError) error {
	correlationID := appErr.CorrelationID
	if correlationID == "" {
		correlationID = NewCorrelationID()
		appErr = appErr.WithCorrelationID(correlationID)
	}

	LogAppError(appErr)

	if conn == nil {
		LogError(correlationID, "Cannot send WebSocket error: connection is nil")
		return fmt.Errorf("no WebSocket connection available")
	}

	errorMsg := WebSocketErrorMessage{
		Type:          "error",
		Code:          appErr.Code,
		Message:       appErr.Message,
		Details:       appErr.Details,
		CorrelationID: correlationID,
	}

	if err := conn.WriteJSON(errorMsg); err != nil {
		LogError(correlationID, "Failed to send WebSocket error message: %v", err)
		return err
	}

	return nil
}

// HandleWebSocketPanic handles panics in WebSocket handlers
func HandleWebSocketPanic(conn *websocket.Conn, recovered interface{}) {
	correlationID := NewCorrelationID()
	LogPanic(correlationID, recovered)

	var appErr *AppError

	switch err := recovered.(type) {
	case *AppError:
		appErr = err.WithCorrelationID(correlationID)
	case error:
		appErr = NewWebSocketError(err.Error()).WithCorrelationID(correlationID)
	case string:
		appErr = NewWebSocketError(err).WithCorrelationID(correlationID)
	default:
		appErr = NewWebSocketError("An unexpected error occurred").WithCorrelationID(correlationID)
	}

	SendWebSocketError(conn, appErr)
}

// NewCorrelationID generates a new correlation ID
func NewCorrelationID() string {
	return NewAppError("", "", 0).CorrelationID
}

// WebSocketMessage represents a generic WebSocket message
type WebSocketMessage struct {
	Type          string      `json:"type"`
	Data          interface{} `json:"data,omitempty"`
	CorrelationID string      `json:"correlation_id,omitempty"`
}

// SendWebSocketMessage sends a message over WebSocket with error handling
func SendWebSocketMessage(conn *websocket.Conn, msgType string, data interface{}, correlationID string) error {
	if conn == nil {
		LogError(correlationID, "Cannot send WebSocket message: connection is nil")
		return fmt.Errorf("no WebSocket connection available")
	}

	message := WebSocketMessage{
		Type:          msgType,
		Data:          data,
		CorrelationID: correlationID,
	}

	if err := conn.WriteJSON(message); err != nil {
		LogError(correlationID, "Failed to send WebSocket message: %v", err)
		return NewWebSocketError(fmt.Sprintf("Failed to send message: %v", err))
	}

	return nil
}

// SafeWebSocketWrite safely writes to WebSocket with panic recovery
func SafeWebSocketWrite(conn *websocket.Conn, message interface{}, correlationID string) {
	defer func() {
		if recovered := recover(); recovered != nil {
			LogPanic(correlationID, recovered)
			// Try to send error message if possible
			if conn != nil {
				errorMsg := WebSocketErrorMessage{
					Type:          "error",
					Code:          ErrWebSocketError,
					Message:       "Failed to send message",
					CorrelationID: correlationID,
				}
				// Best effort - ignore errors here to avoid infinite recursion
				conn.WriteJSON(errorMsg)
			}
		}
	}()

	if err := conn.WriteJSON(message); err != nil {
		LogError(correlationID, "WebSocket write error: %v", err)
		panic(NewWebSocketError(fmt.Sprintf("Write failed: %v", err)))
	}
}

// ParseWebSocketMessage safely parses a WebSocket message
func ParseWebSocketMessage(data []byte, target interface{}) error {
	if err := json.Unmarshal(data, target); err != nil {
		return ErrBadRequestError(fmt.Sprintf("Invalid message format: %v", err))
	}
	return nil
}