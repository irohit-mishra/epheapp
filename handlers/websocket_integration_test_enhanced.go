package handlers

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"go.mongodb.org/mongo-driver/bson/primitive"

	"hyperlocal-chat-app/models"
)

// Enhanced WebSocket integration tests

func TestWebSocketIntegration_CompleteRoomFlow(t *testing.T) {
	gin.SetMode(gin.TestMode)

	// Mock services
	mockUserService := &MockUserService{}
	mockRoomService := &MockRoomService{}
	mockMessageService := &MockMessageServiceHub{}

	// Create WebSocket handler
	handler := NewWebSocketHandler(mockUserService, mockRoomService, mockMessageService)

	// Create test server
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c, _ := gin.CreateTestContext(w)
		c.Request = r
		c.Set("session_id", "test-session-123")
		handler.HandleConnection(c)
	}))
	defer server.Close()

	// Convert http URL to ws URL
	wsURL := "ws" + strings.TrimPrefix(server.URL, "http")

	// Test data
	location, _ := models.NewGeoPoint(-122.4194, 37.7749)
	testUser := &models.User{
		ID:        primitive.NewObjectID(),
		Username:  "TestUser",
		SessionID: "test-session-123",
		Location:  *location,
	}

	testRoom := &models.Room{
		ID:           primitive.NewObjectID(),
		RoomID:       "123456",
		Name:         "Test Room",
		Mode:         models.Interactive,
		Location:     *location,
		Participants: []string{"test-session-123"},
		IsActive:     true,
		ExpiresAt:    time.Now().Add(2 * time.Hour),
	}

	testMessage := &models.Message{
		ID:        primitive.NewObjectID(),
		RoomID:    "123456",
		UserID:    testUser.ID.Hex(),
		Username:  testUser.Username,
		Content:   "Hello, world!",
		Timestamp: time.Now(),
	}

	// Set up mocks
	mockUserService.On("ValidateSession", "test-session-123").Return(testUser, nil)
	mockUserService.On("GetUser", "test-session-123").Return(testUser, nil)
	mockRoomService.On("JoinRoom", "123456", "test-session-123", testUser.Location).Return(testRoom, nil)
	mockRoomService.On("GetRoom", "123456").Return(testRoom, nil)
	mockMessageService.On("GetMessageHistoryForJoiner", mock.Anything, "123456", "test-session-123", 50).Return([]*models.Message{}, nil)
	mockMessageService.On("SaveMessage", mock.Anything, "123456", testUser.ID.Hex(), testUser.Username, "Hello, world!").Return(testMessage, nil)

	// Connect to WebSocket
	conn, _, err := websocket.DefaultDialer.Dial(wsURL, nil)
	assert.NoError(t, err)
	defer conn.Close()

	// Test 1: Join room
	joinMsg := IncomingMessage{
		Type: MessageTypeJoin,
		Data: json.RawMessage(`{"room_id": "123456"}`),
	}
	err = conn.WriteJSON(joinMsg)
	assert.NoError(t, err)

	// Read join response
	var joinResponse WebSocketMessage
	err = conn.ReadJSON(&joinResponse)
	assert.NoError(t, err)
	assert.Equal(t, MessageTypeJoinSuccess, joinResponse.Type)

	// Test 2: Send chat message
	chatMsg := IncomingMessage{
		Type: MessageTypeChat,
		Data: json.RawMessage(`{"content": "Hello, world!"}`),
	}
	err = conn.WriteJSON(chatMsg)
	assert.NoError(t, err)

	// Read chat message broadcast
	var chatResponse WebSocketMessage
	err = conn.ReadJSON(&chatResponse)
	assert.NoError(t, err)
	assert.Equal(t, MessageTypeMessage, chatResponse.Type)

	// Verify message content
	messageData := chatResponse.Data.(map[string]interface{})
	assert.Equal(t, "Hello, world!", messageData["content"])
	assert.Equal(t, testUser.Username, messageData["username"])

	// Verify all mocks were called
	mockUserService.AssertExpectations(t)
	mockRoomService.AssertExpectations(t)
	mockMessageService.AssertExpectations(t)
}

func TestWebSocketIntegration_MultipleClients(t *testing.T) {
	gin.SetMode(gin.TestMode)

	// Mock services
	mockUserService := &MockUserService{}
	mockRoomService := &MockRoomService{}
	mockMessageService := &MockMessageServiceHub{}

	// Create WebSocket handler
	handler := NewWebSocketHandler(mockUserService, mockRoomService, mockMessageService)

	// Create test server
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c, _ := gin.CreateTestContext(w)
		c.Request = r
		
		// Extract session ID from query parameter for this test
		sessionID := r.URL.Query().Get("session_id")
		if sessionID == "" {
			sessionID = "default-session"
		}
		c.Set("session_id", sessionID)
		
		handler.HandleConnection(c)
	}))
	defer server.Close()

	// Convert http URL to ws URL
	wsURL := "ws" + strings.TrimPrefix(server.URL, "http")

	// Test data
	location, _ := models.NewGeoPoint(-122.4194, 37.7749)
	
	user1 := &models.User{
		ID:        primitive.NewObjectID(),
		Username:  "User1",
		SessionID: "session-1",
		Location:  *location,
	}

	user2 := &models.User{
		ID:        primitive.NewObjectID(),
		Username:  "User2",
		SessionID: "session-2",
		Location:  *location,
	}

	testRoom := &models.Room{
		ID:           primitive.NewObjectID(),
		RoomID:       "123456",
		Name:         "Test Room",
		Mode:         models.Interactive,
		Location:     *location,
		Participants: []string{"session-1", "session-2"},
		IsActive:     true,
		ExpiresAt:    time.Now().Add(2 * time.Hour),
	}

	// Set up mocks for both users
	mockUserService.On("ValidateSession", "session-1").Return(user1, nil)
	mockUserService.On("ValidateSession", "session-2").Return(user2, nil)
	mockUserService.On("GetUser", "session-1").Return(user1, nil)
	mockUserService.On("GetUser", "session-2").Return(user2, nil)
	
	mockRoomService.On("JoinRoom", "123456", "session-1", user1.Location).Return(testRoom, nil)
	mockRoomService.On("JoinRoom", "123456", "session-2", user2.Location).Return(testRoom, nil)
	mockRoomService.On("GetRoom", "123456").Return(testRoom, nil)
	
	mockMessageService.On("GetMessageHistoryForJoiner", mock.Anything, "123456", "session-1", 50).Return([]*models.Message{}, nil)
	mockMessageService.On("GetMessageHistoryForJoiner", mock.Anything, "123456", "session-2", 50).Return([]*models.Message{}, nil)

	// Connect first client
	conn1, _, err := websocket.DefaultDialer.Dial(wsURL+"?session_id=session-1", nil)
	assert.NoError(t, err)
	defer conn1.Close()

	// Connect second client
	conn2, _, err := websocket.DefaultDialer.Dial(wsURL+"?session_id=session-2", nil)
	assert.NoError(t, err)
	defer conn2.Close()

	// Both clients join the same room
	joinMsg := IncomingMessage{
		Type: MessageTypeJoin,
		Data: json.RawMessage(`{"room_id": "123456"}`),
	}

	// Client 1 joins
	err = conn1.WriteJSON(joinMsg)
	assert.NoError(t, err)

	// Client 2 joins
	err = conn2.WriteJSON(joinMsg)
	assert.NoError(t, err)

	// Read join responses
	var joinResponse1, joinResponse2 WebSocketMessage
	err = conn1.ReadJSON(&joinResponse1)
	assert.NoError(t, err)
	assert.Equal(t, MessageTypeJoinSuccess, joinResponse1.Type)

	err = conn2.ReadJSON(&joinResponse2)
	assert.NoError(t, err)
	assert.Equal(t, MessageTypeJoinSuccess, joinResponse2.Type)

	// Test message broadcasting between clients
	testMessage := &models.Message{
		ID:        primitive.NewObjectID(),
		RoomID:    "123456",
		UserID:    user1.ID.Hex(),
		Username:  user1.Username,
		Content:   "Hello from User1!",
		Timestamp: time.Now(),
	}

	mockMessageService.On("SaveMessage", mock.Anything, "123456", user1.ID.Hex(), user1.Username, "Hello from User1!").Return(testMessage, nil)

	// Client 1 sends message
	chatMsg := IncomingMessage{
		Type: MessageTypeChat,
		Data: json.RawMessage(`{"content": "Hello from User1!"}`),
	}
	err = conn1.WriteJSON(chatMsg)
	assert.NoError(t, err)

	// Both clients should receive the message
	var msg1, msg2 WebSocketMessage
	
	// Use goroutines to read from both connections simultaneously
	var wg sync.WaitGroup
	wg.Add(2)

	go func() {
		defer wg.Done()
		conn1.ReadJSON(&msg1)
	}()

	go func() {
		defer wg.Done()
		conn2.ReadJSON(&msg2)
	}()

	// Wait for both reads to complete
	done := make(chan struct{})
	go func() {
		wg.Wait()
		close(done)
	}()

	select {
	case <-done:
		// Success
	case <-time.After(5 * time.Second):
		t.Fatal("Timeout waiting for WebSocket messages")
	}

	// Verify both clients received the message
	assert.Equal(t, MessageTypeMessage, msg1.Type)
	assert.Equal(t, MessageTypeMessage, msg2.Type)

	// Verify message content
	messageData1 := msg1.Data.(map[string]interface{})
	messageData2 := msg2.Data.(map[string]interface{})
	
	assert.Equal(t, "Hello from User1!", messageData1["content"])
	assert.Equal(t, "Hello from User1!", messageData2["content"])
	assert.Equal(t, user1.Username, messageData1["username"])
	assert.Equal(t, user1.Username, messageData2["username"])

	mockUserService.AssertExpectations(t)
	mockRoomService.AssertExpectations(t)
	mockMessageService.AssertExpectations(t)
}

func TestWebSocketIntegration_ErrorHandling(t *testing.T) {
	gin.SetMode(gin.TestMode)

	// Mock services
	mockUserService := &MockUserService{}
	mockRoomService := &MockRoomService{}
	mockMessageService := &MockMessageServiceHub{}

	// Create WebSocket handler
	handler := NewWebSocketHandler(mockUserService, mockRoomService, mockMessageService)

	// Create test server
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c, _ := gin.CreateTestContext(w)
		c.Request = r
		c.Set("session_id", "test-session-123")
		handler.HandleConnection(c)
	}))
	defer server.Close()

	// Convert http URL to ws URL
	wsURL := "ws" + strings.TrimPrefix(server.URL, "http")

	// Test data
	location, _ := models.NewGeoPoint(-122.4194, 37.7749)
	testUser := &models.User{
		ID:        primitive.NewObjectID(),
		Username:  "TestUser",
		SessionID: "test-session-123",
		Location:  *location,
	}

	// Set up mocks for error scenarios
	mockUserService.On("ValidateSession", "test-session-123").Return(testUser, nil)
	mockUserService.On("GetUser", "test-session-123").Return(testUser, nil)
	mockRoomService.On("JoinRoom", "999999", "test-session-123", testUser.Location).Return((*models.Room)(nil), assert.AnError)

	// Connect to WebSocket
	conn, _, err := websocket.DefaultDialer.Dial(wsURL, nil)
	assert.NoError(t, err)
	defer conn.Close()

	// Test 1: Try to join non-existent room
	joinMsg := IncomingMessage{
		Type: MessageTypeJoin,
		Data: json.RawMessage(`{"room_id": "999999"}`),
	}
	err = conn.WriteJSON(joinMsg)
	assert.NoError(t, err)

	// Read error response
	var errorResponse WebSocketMessage
	err = conn.ReadJSON(&errorResponse)
	assert.NoError(t, err)
	assert.Equal(t, MessageTypeError, errorResponse.Type)

	// Test 2: Send invalid JSON
	err = conn.WriteMessage(websocket.TextMessage, []byte(`{"invalid": json}`))
	assert.NoError(t, err)

	// Read error response
	err = conn.ReadJSON(&errorResponse)
	assert.NoError(t, err)
	assert.Equal(t, MessageTypeError, errorResponse.Type)

	// Test 3: Send chat message without being in a room
	chatMsg := IncomingMessage{
		Type: MessageTypeChat,
		Data: json.RawMessage(`{"content": "Hello, world!"}`),
	}
	err = conn.WriteJSON(chatMsg)
	assert.NoError(t, err)

	// Read error response
	err = conn.ReadJSON(&errorResponse)
	assert.NoError(t, err)
	assert.Equal(t, MessageTypeError, errorResponse.Type)

	mockUserService.AssertExpectations(t)
	mockRoomService.AssertExpectations(t)
}

func TestWebSocketIntegration_ConnectionLifecycle(t *testing.T) {
	gin.SetMode(gin.TestMode)

	// Mock services
	mockUserService := &MockUserService{}
	mockRoomService := &MockRoomService{}
	mockMessageService := &MockMessageServiceHub{}

	// Create WebSocket handler
	handler := NewWebSocketHandler(mockUserService, mockRoomService, mockMessageService)

	// Create test server
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c, _ := gin.CreateTestContext(w)
		c.Request = r
		c.Set("session_id", "test-session-123")
		handler.HandleConnection(c)
	}))
	defer server.Close()

	// Convert http URL to ws URL
	wsURL := "ws" + strings.TrimPrefix(server.URL, "http")

	// Test data
	location, _ := models.NewGeoPoint(-122.4194, 37.7749)
	testUser := &models.User{
		ID:        primitive.NewObjectID(),
		Username:  "TestUser",
		SessionID: "test-session-123",
		Location:  *location,
	}

	testRoom := &models.Room{
		ID:           primitive.NewObjectID(),
		RoomID:       "123456",
		Name:         "Test Room",
		Mode:         models.Interactive,
		Location:     *location,
		Participants: []string{"test-session-123"},
		IsActive:     true,
		ExpiresAt:    time.Now().Add(2 * time.Hour),
	}

	// Set up mocks
	mockUserService.On("ValidateSession", "test-session-123").Return(testUser, nil)
	mockUserService.On("GetUser", "test-session-123").Return(testUser, nil)
	mockRoomService.On("JoinRoom", "123456", "test-session-123", testUser.Location).Return(testRoom, nil)
	mockRoomService.On("GetRoom", "123456").Return(testRoom, nil)
	mockRoomService.On("LeaveRoom", "123456", "test-session-123").Return(nil)
	mockMessageService.On("GetMessageHistoryForJoiner", mock.Anything, "123456", "test-session-123", 50).Return([]*models.Message{}, nil)

	// Test connection and disconnection
	conn, _, err := websocket.DefaultDialer.Dial(wsURL, nil)
	assert.NoError(t, err)

	// Join room
	joinMsg := IncomingMessage{
		Type: MessageTypeJoin,
		Data: json.RawMessage(`{"room_id": "123456"}`),
	}
	err = conn.WriteJSON(joinMsg)
	assert.NoError(t, err)

	// Read join response
	var joinResponse WebSocketMessage
	err = conn.ReadJSON(&joinResponse)
	assert.NoError(t, err)
	assert.Equal(t, MessageTypeJoinSuccess, joinResponse.Type)

	// Leave room
	leaveMsg := IncomingMessage{
		Type: MessageTypeLeave,
		Data: json.RawMessage(`{}`),
	}
	err = conn.WriteJSON(leaveMsg)
	assert.NoError(t, err)

	// Read leave response
	var leaveResponse WebSocketMessage
	err = conn.ReadJSON(&leaveResponse)
	assert.NoError(t, err)
	assert.Equal(t, MessageTypeLeaveSuccess, leaveResponse.Type)

	// Close connection
	conn.Close()

	// Verify mocks were called
	mockUserService.AssertExpectations(t)
	mockRoomService.AssertExpectations(t)
	mockMessageService.AssertExpectations(t)
}

func TestWebSocketIntegration_RoomExpiration(t *testing.T) {
	gin.SetMode(gin.TestMode)

	// Mock services
	mockUserService := &MockUserService{}
	mockRoomService := &MockRoomService{}
	mockMessageService := &MockMessageServiceHub{}

	// Create WebSocket handler and hub
	handler := NewWebSocketHandler(mockUserService, mockRoomService, mockMessageService)
	hub := handler.hub

	// Create test server
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c, _ := gin.CreateTestContext(w)
		c.Request = r
		c.Set("session_id", "test-session-123")
		handler.HandleConnection(c)
	}))
	defer server.Close()

	// Convert http URL to ws URL
	wsURL := "ws" + strings.TrimPrefix(server.URL, "http")

	// Test data
	location, _ := models.NewGeoPoint(-122.4194, 37.7749)
	testUser := &models.User{
		ID:        primitive.NewObjectID(),
		Username:  "TestUser",
		SessionID: "test-session-123",
		Location:  *location,
	}

	testRoom := &models.Room{
		ID:           primitive.NewObjectID(),
		RoomID:       "123456",
		Name:         "Test Room",
		Mode:         models.Interactive,
		Location:     *location,
		Participants: []string{"test-session-123"},
		IsActive:     true,
		ExpiresAt:    time.Now().Add(2 * time.Hour),
	}

	// Set up mocks
	mockUserService.On("ValidateSession", "test-session-123").Return(testUser, nil)
	mockUserService.On("GetUser", "test-session-123").Return(testUser, nil)
	mockRoomService.On("JoinRoom", "123456", "test-session-123", testUser.Location).Return(testRoom, nil)
	mockRoomService.On("GetRoom", "123456").Return(testRoom, nil)
	mockMessageService.On("GetMessageHistoryForJoiner", mock.Anything, "123456", "test-session-123", 50).Return([]*models.Message{}, nil)

	// Connect to WebSocket
	conn, _, err := websocket.DefaultDialer.Dial(wsURL, nil)
	assert.NoError(t, err)
	defer conn.Close()

	// Join room
	joinMsg := IncomingMessage{
		Type: MessageTypeJoin,
		Data: json.RawMessage(`{"room_id": "123456"}`),
	}
	err = conn.WriteJSON(joinMsg)
	assert.NoError(t, err)

	// Read join response
	var joinResponse WebSocketMessage
	err = conn.ReadJSON(&joinResponse)
	assert.NoError(t, err)
	assert.Equal(t, MessageTypeJoinSuccess, joinResponse.Type)

	// Simulate room expiration notification
	hub.NotifyRoomExpiration("123456")

	// Read expiration notification
	var expirationResponse WebSocketMessage
	err = conn.ReadJSON(&expirationResponse)
	assert.NoError(t, err)
	assert.Equal(t, MessageTypeRoomExpired, expirationResponse.Type)

	// Simulate disconnecting clients from expired room
	hub.DisconnectRoomClients("123456")

	// Connection should be closed by server
	// Try to read - should get close message or error
	conn.SetReadDeadline(time.Now().Add(1 * time.Second))
	_, _, err = conn.ReadMessage()
	assert.Error(t, err) // Should error because connection was closed

	mockUserService.AssertExpectations(t)
	mockRoomService.AssertExpectations(t)
	mockMessageService.AssertExpectations(t)
}

func TestWebSocketIntegration_ConcurrentConnections(t *testing.T) {
	gin.SetMode(gin.TestMode)

	// Mock services
	mockUserService := &MockUserService{}
	mockRoomService := &MockRoomService{}
	mockMessageService := &MockMessageServiceHub{}

	// Create WebSocket handler
	handler := NewWebSocketHandler(mockUserService, mockRoomService, mockMessageService)

	// Create test server
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c, _ := gin.CreateTestContext(w)
		c.Request = r
		
		// Extract session ID from query parameter
		sessionID := r.URL.Query().Get("session_id")
		if sessionID == "" {
			sessionID = "default-session"
		}
		c.Set("session_id", sessionID)
		
		handler.HandleConnection(c)
	}))
	defer server.Close()

	// Convert http URL to ws URL
	wsURL := "ws" + strings.TrimPrefix(server.URL, "http")

	// Test data
	location, _ := models.NewGeoPoint(-122.4194, 37.7749)
	testRoom := &models.Room{
		ID:           primitive.NewObjectID(),
		RoomID:       "123456",
		Name:         "Test Room",
		Mode:         models.Interactive,
		Location:     *location,
		Participants: []string{},
		IsActive:     true,
		ExpiresAt:    time.Now().Add(2 * time.Hour),
	}

	// Set up mocks for multiple users
	numClients := 5
	for i := 0; i < numClients; i++ {
		sessionID := fmt.Sprintf("session-%d", i)
		user := &models.User{
			ID:        primitive.NewObjectID(),
			Username:  fmt.Sprintf("User%d", i),
			SessionID: sessionID,
			Location:  *location,
		}

		mockUserService.On("ValidateSession", sessionID).Return(user, nil)
		mockUserService.On("GetUser", sessionID).Return(user, nil)
		mockRoomService.On("JoinRoom", "123456", sessionID, user.Location).Return(testRoom, nil)
		mockMessageService.On("GetMessageHistoryForJoiner", mock.Anything, "123456", sessionID, 50).Return([]*models.Message{}, nil)
	}

	mockRoomService.On("GetRoom", "123456").Return(testRoom, nil)

	// Create multiple concurrent connections
	var wg sync.WaitGroup
	connections := make([]*websocket.Conn, numClients)

	for i := 0; i < numClients; i++ {
		wg.Add(1)
		go func(clientID int) {
			defer wg.Done()

			sessionID := fmt.Sprintf("session-%d", clientID)
			conn, _, err := websocket.DefaultDialer.Dial(wsURL+"?session_id="+sessionID, nil)
			assert.NoError(t, err)
			connections[clientID] = conn

			// Join room
			joinMsg := IncomingMessage{
				Type: MessageTypeJoin,
				Data: json.RawMessage(`{"room_id": "123456"}`),
			}
			err = conn.WriteJSON(joinMsg)
			assert.NoError(t, err)

			// Read join response
			var joinResponse WebSocketMessage
			err = conn.ReadJSON(&joinResponse)
			assert.NoError(t, err)
			assert.Equal(t, MessageTypeJoinSuccess, joinResponse.Type)
		}(i)
	}

	// Wait for all connections to complete
	wg.Wait()

	// Clean up connections
	for _, conn := range connections {
		if conn != nil {
			conn.Close()
		}
	}

	// Verify that all mocks were called
	mockUserService.AssertExpectations(t)
	mockRoomService.AssertExpectations(t)
	mockMessageService.AssertExpectations(t)
}

// Helper function for fmt.Sprintf
import "fmt"