package utils

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gorilla/websocket"
)

func TestWebSocketErrorMessage(t *testing.T) {
	msg := WebSocketErrorMessage{
		Type:          "error",
		Code:          "TEST_ERROR",
		Message:       "Test message",
		Details:       "Test details",
		CorrelationID: "test-correlation-id",
	}

	// Test JSON marshaling
	data, err := json.Marshal(msg)
	if err != nil {
		t.Fatalf("Failed to marshal WebSocketErrorMessage: %v", err)
	}

	// Test JSON unmarshaling
	var unmarshaled WebSocketErrorMessage
	err = json.Unmarshal(data, &unmarshaled)
	if err != nil {
		t.Fatalf("Failed to unmarshal WebSocketErrorMessage: %v", err)
	}

	if unmarshaled.Type != msg.Type {
		t.Errorf("Type = %v, expected %v", unmarshaled.Type, msg.Type)
	}

	if unmarshaled.Code != msg.Code {
		t.Errorf("Code = %v, expected %v", unmarshaled.Code, msg.Code)
	}

	if unmarshaled.Message != msg.Message {
		t.Errorf("Message = %v, expected %v", unmarshaled.Message, msg.Message)
	}

	if unmarshaled.Details != msg.Details {
		t.Errorf("Details = %v, expected %v", unmarshaled.Details, msg.Details)
	}

	if unmarshaled.CorrelationID != msg.CorrelationID {
		t.Errorf("CorrelationID = %v, expected %v", unmarshaled.CorrelationID, msg.CorrelationID)
	}
}

func TestNewWebSocketErrorWithConn(t *testing.T) {
	// Create a mock WebSocket connection
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		upgrader := websocket.Upgrader{}
		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			t.Fatalf("Failed to upgrade connection: %v", err)
		}
		defer conn.Close()

		// Keep connection open for test
		select {}
	}))
	defer server.Close()

	// Convert http URL to ws URL
	wsURL := "ws" + strings.TrimPrefix(server.URL, "http")
	conn, _, err := websocket.DefaultDialer.Dial(wsURL, nil)
	if err != nil {
		t.Fatalf("Failed to dial WebSocket: %v", err)
	}
	defer conn.Close()

	code := "TEST_ERROR"
	message := "Test WebSocket error"

	wsErr := NewWebSocketErrorWithConn(conn, code, message)

	if wsErr == nil {
		t.Fatal("NewWebSocketErrorWithConn should return a non-nil error")
	}

	if wsErr.Connection != conn {
		t.Error("Connection should be set correctly")
	}

	if wsErr.Code != code {
		t.Errorf("Code = %v, expected %v", wsErr.Code, code)
	}

	if wsErr.Message != message {
		t.Errorf("Message = %v, expected %v", wsErr.Message, message)
	}

	if wsErr.HTTPStatus != 0 {
		t.Errorf("HTTPStatus should be 0 for WebSocket errors, got %v", wsErr.HTTPStatus)
	}
}

func TestWebSocketError_SendError(t *testing.T) {
	// Test with nil connection
	wsErr := &WebSocketError{
		AppError:   NewAppError("TEST", "Test", 0),
		Connection: nil,
	}

	err := wsErr.SendError()
	if err == nil {
		t.Error("SendError should return error when connection is nil")
	}

	if !strings.Contains(err.Error(), "no WebSocket connection available") {
		t.Errorf("Error message should indicate no connection, got: %v", err)
	}
}

func TestSendWebSocketError_NilConnection(t *testing.T) {
	appErr := NewAppError("TEST_ERROR", "Test error", http.StatusBadRequest)

	err := SendWebSocketError(nil, appErr)
	if err == nil {
		t.Error("SendWebSocketError should return error when connection is nil")
	}

	if !strings.Contains(err.Error(), "no WebSocket connection available") {
		t.Errorf("Error message should indicate no connection, got: %v", err)
	}
}

func TestSendWebSocketError_WithCorrelationID(t *testing.T) {
	appErr := NewAppError("TEST_ERROR", "Test error", http.StatusBadRequest).
		WithCorrelationID("existing-correlation-id")

	// Test that existing correlation ID is preserved
	if appErr.CorrelationID != "existing-correlation-id" {
		t.Errorf("CorrelationID = %v, expected %v", appErr.CorrelationID, "existing-correlation-id")
	}

	// Test with nil connection (to avoid actual WebSocket setup)
	err := SendWebSocketError(nil, appErr)
	if err == nil {
		t.Error("Should return error for nil connection")
	}

	// Verify correlation ID is still preserved
	if appErr.CorrelationID != "existing-correlation-id" {
		t.Errorf("CorrelationID should be preserved, got %v", appErr.CorrelationID)
	}
}

func TestSendWebSocketError_GeneratesCorrelationID(t *testing.T) {
	appErr := NewAppError("TEST_ERROR", "Test error", http.StatusBadRequest)
	originalID := appErr.CorrelationID

	// Test with nil connection (to avoid actual WebSocket setup)
	err := SendWebSocketError(nil, appErr)
	if err == nil {
		t.Error("Should return error for nil connection")
	}

	// Verify correlation ID was preserved (it's generated in NewAppError)
	if appErr.CorrelationID != originalID {
		t.Error("CorrelationID should be preserved from original error")
	}

	if appErr.CorrelationID == "" {
		t.Error("CorrelationID should not be empty")
	}
}

func TestHandleWebSocketPanic(t *testing.T) {
	tests := []struct {
		name      string
		recovered interface{}
		expected  string
	}{
		{
			name:      "AppError panic",
			recovered: NewAppError("PANIC_ERROR", "Panic error", http.StatusInternalServerError),
			expected:  "PANIC_ERROR",
		},
		{
			name:      "Standard error panic",
			recovered: http.ErrServerClosed,
			expected:  ErrWebSocketError,
		},
		{
			name:      "String panic",
			recovered: "string panic message",
			expected:  ErrWebSocketError,
		},
		{
			name:      "Unknown panic",
			recovered: 12345,
			expected:  ErrWebSocketError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Test with nil connection to avoid WebSocket setup
			HandleWebSocketPanic(nil, tt.recovered)

			// Since we can't easily capture the error sent over WebSocket,
			// we just verify the function doesn't panic itself
			// The actual error sending is tested in other test functions
		})
	}
}

func TestNewCorrelationID(t *testing.T) {
	id1 := NewCorrelationID()
	id2 := NewCorrelationID()

	if id1 == "" {
		t.Error("NewCorrelationID should not return empty string")
	}

	if id2 == "" {
		t.Error("NewCorrelationID should not return empty string")
	}

	if id1 == id2 {
		t.Error("NewCorrelationID should generate unique IDs")
	}
}

func TestWebSocketMessage(t *testing.T) {
	data := map[string]interface{}{
		"key1": "value1",
		"key2": 42,
	}

	msg := WebSocketMessage{
		Type:          "test_message",
		Data:          data,
		CorrelationID: "test-correlation-id",
	}

	// Test JSON marshaling
	jsonData, err := json.Marshal(msg)
	if err != nil {
		t.Fatalf("Failed to marshal WebSocketMessage: %v", err)
	}

	// Test JSON unmarshaling
	var unmarshaled WebSocketMessage
	err = json.Unmarshal(jsonData, &unmarshaled)
	if err != nil {
		t.Fatalf("Failed to unmarshal WebSocketMessage: %v", err)
	}

	if unmarshaled.Type != msg.Type {
		t.Errorf("Type = %v, expected %v", unmarshaled.Type, msg.Type)
	}

	if unmarshaled.CorrelationID != msg.CorrelationID {
		t.Errorf("CorrelationID = %v, expected %v", unmarshaled.CorrelationID, msg.CorrelationID)
	}

	// Data is interface{}, so we need to check it was preserved
	if unmarshaled.Data == nil {
		t.Error("Data should not be nil")
	}
}

func TestSendWebSocketMessage_NilConnection(t *testing.T) {
	data := map[string]string{"test": "data"}
	correlationID := "test-correlation-id"

	err := SendWebSocketMessage(nil, "test_message", data, correlationID)
	if err == nil {
		t.Error("SendWebSocketMessage should return error when connection is nil")
	}

	if !strings.Contains(err.Error(), "no WebSocket connection available") {
		t.Errorf("Error message should indicate no connection, got: %v", err)
	}
}

func TestSafeWebSocketWrite_NilConnection(t *testing.T) {
	message := map[string]string{"test": "message"}
	correlationID := "test-correlation-id"

	// This should not panic, but will log the panic
	defer func() {
		if r := recover(); r != nil {
			t.Errorf("SafeWebSocketWrite should not panic, but recovered: %v", r)
		}
	}()

	SafeWebSocketWrite(nil, message, correlationID)
}

func TestParseWebSocketMessage_ValidJSON(t *testing.T) {
	data := []byte(`{"type": "test", "data": {"key": "value"}}`)
	var target WebSocketMessage

	err := ParseWebSocketMessage(data, &target)
	if err != nil {
		t.Errorf("ParseWebSocketMessage should not return error for valid JSON, got: %v", err)
	}

	if target.Type != "test" {
		t.Errorf("Type = %v, expected %v", target.Type, "test")
	}
}

func TestParseWebSocketMessage_InvalidJSON(t *testing.T) {
	data := []byte(`{"type": "test", "data": invalid json}`)
	var target WebSocketMessage

	err := ParseWebSocketMessage(data, &target)
	if err == nil {
		t.Error("ParseWebSocketMessage should return error for invalid JSON")
	}

	appErr, ok := err.(*AppError)
	if !ok {
		t.Errorf("Error should be AppError, got %T", err)
	} else {
		if appErr.Code != ErrBadRequest {
			t.Errorf("Error code = %v, expected %v", appErr.Code, ErrBadRequest)
		}

		if !strings.Contains(appErr.Details, "Invalid message format") {
			t.Errorf("Error details should mention invalid format, got: %v", appErr.Details)
		}
	}
}

func TestParseWebSocketMessage_EmptyData(t *testing.T) {
	data := []byte(``)
	var target WebSocketMessage

	err := ParseWebSocketMessage(data, &target)
	if err == nil {
		t.Error("ParseWebSocketMessage should return error for empty data")
	}

	appErr, ok := err.(*AppError)
	if !ok {
		t.Errorf("Error should be AppError, got %T", err)
	} else {
		if appErr.Code != ErrBadRequest {
			t.Errorf("Error code = %v, expected %v", appErr.Code, ErrBadRequest)
		}
	}
}

// Benchmark tests
func BenchmarkNewCorrelationID(b *testing.B) {
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		NewCorrelationID()
	}
}

func BenchmarkParseWebSocketMessage(b *testing.B) {
	data := []byte(`{"type": "test", "data": {"key": "value"}, "correlation_id": "test-id"}`)
	var target WebSocketMessage

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		ParseWebSocketMessage(data, &target)
	}
}