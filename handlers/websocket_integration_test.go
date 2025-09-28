package handlers

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"go.mongodb.org/mongo-driver/bson/primitive"

	"hyperlocal-chat-app/models"
	"hyperlocal-chat-app/services"
)

// MockMessageService for testing
type MockMessageService struct {
	mock.Mock
}

func (m *MockMessageService) SaveMessage(ctx context.Context, roomID, userID, username, content string) (*models.Message, error) {
	args := m.Called(ctx, roomID, userID, username, content)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.Message), args.Error(1)
}

func (m *MockMessageService) GetRoomMessages(ctx context.Context, roomID string, limit int) ([]*models.Message, error) {
	args := m.Called(ctx, roomID, limit)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*models.Message), args.Error(1)
}

func (m *MockMessageService) GetRecentMessages(ctx context.Context, roomID string, since time.Time, limit int) ([]*models.Message, error) {
	args := m.Called(ctx, roomID, since, limit)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*models.Message), args.Error(1)
}

func (m *MockMessageService) GetMessageHistory(ctx context.Context, roomID, userSessionID string, limit int) ([]*models.Message, error) {
	args := m.Called(ctx, roomID, userSessionID, limit)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*models.Message), args.Error(1)
}

func (m *MockMessageService) GetMessageHistoryForJoiner(ctx context.Context, roomID, userSessionID string, limit int) ([]*models.Message, error) {
	args := m.Called(ctx, roomID, userSessionID, limit)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*models.Message), args.Error(1)
}

func (m *MockMessageService) DeleteRoomMessages(ctx context.Context, roomID string) error {
	args := m.Called(ctx, roomID)
	return args.Error(0)
}

func (m *MockMessageService) CleanupExpiredMessages(ctx context.Context) (int64, error) {
	args := m.Called(ctx)
	return args.Get(0).(int64), args.Error(1)
}

func (m *MockMessageService) ValidateMessagePermissions(ctx context.Context, roomID, userSessionID string) error {
	args := m.Called(ctx, roomID, userSessionID)
	return args.Error(0)
}

// WebSocket test helper functions
func setupWebSocketTestServer(t *testing.T, userService services.UserService, roomService services.RoomServiceInterface, messageService services.MessageServiceInterface) (*httptest.Server, *WebSocketHandler) {
	gin.SetMode(gin.TestMode)
	
	handler := &WebSocketHandler{
		hub: NewWebSocketHub(userService, roomService, messageService),
	}
	
	// Start the hub
	go handler.hub.Run()
	
	router := gin.New()
	router.GET("/ws", handler.HandleConnection)
	
	server := httptest.NewServer(router)
	return server, handler
}

func connectWebSocketClient(t *testing.T, serverURL, sessionID string) (*websocket.Conn, error) {
	// Convert HTTP URL to WebSocket URL
	wsURL := strings.Replace(serverURL, "http://", "ws://", 1) + "/ws?session_id=" + sessionID
	
	conn, _, err := websocket.DefaultDialer.Dial(wsURL, nil)
	return conn, err
}

func readWebSocketMessage(t *testing.T, conn *websocket.Conn, timeout time.Duration) (*WebSocketMessage, error) {
	conn.SetReadDeadline(time.Now().Add(timeout))
	
	_, messageBytes, err := conn.ReadMessage()
	if err != nil {
		return nil, err
	}
	
	var msg WebSocketMessage
	err = json.Unmarshal(messageBytes, &msg)
	if err != nil {
		return nil, err
	}
	
	return &msg, nil
}

func sendWebSocketMessage(t *testing.T, conn *websocket.Conn, msgType string, data interface{}) error {
	msg := map[string]interface{}{
		"type": msgType,
		"data": data,
	}
	
	return conn.WriteJSON(msg)
}

// Integration Tests

func TestWebSocketIntegration_MessageHistoryOnJoin(t *testing.T) {
	// Test the message history functionality by mocking the message service directly
	mockUserService := &MockUserService{}
	mockRoomService := &MockRoomService{}
	mockMessageService := &MockMessageService{}
	
	// Create test data
	location, _ := models.NewGeoPoint(-122.4194, 37.7749)
	user := &models.User{
		ID:        primitive.NewObjectID(),
		Username:  "TestUser",
		SessionID: "test-session-123",
		Location:  *location,
	}
	
	// Create test messages
	messages := []*models.Message{
		{
			ID:        primitive.NewObjectID(),
			RoomID:    "123456",
			UserID:    "user1",
			Username:  "User1",
			Content:   "Hello everyone!",
			Timestamp: time.Now().Add(-10 * time.Minute),
		},
		{
			ID:        primitive.NewObjectID(),
			RoomID:    "123456",
			UserID:    "user2",
			Username:  "User2",
			Content:   "How is everyone doing?",
			Timestamp: time.Now().Add(-5 * time.Minute),
		},
	}
	
	// Setup mock expectations - the message service is mocked so it returns messages directly
	mockMessageService.On("GetMessageHistoryForJoiner", mock.Anything, "123456", "test-session-123", 50).Return(messages, nil)
	
	// Create hub and start it
	hub := NewWebSocketHub(mockUserService, mockRoomService, mockMessageService)
	go hub.Run()
	
	// Create a mock client
	client := &Client{
		hub:       hub,
		userID:    user.ID.Hex(),
		username:  user.Username,
		sessionID: user.SessionID,
		send:      make(chan []byte, 256),
	}
	
	// Register client first to clear welcome message
	hub.register <- client
	time.Sleep(50 * time.Millisecond)
	
	// Clear welcome message
	select {
	case <-client.send:
		// Welcome message consumed
	case <-time.After(100 * time.Millisecond):
		// No welcome message, that's fine
	}
	
	// Test sendMessageHistory directly
	hub.sendMessageHistory(client, "123456")
	
	// Verify message was sent to client
	select {
	case msgBytes := <-client.send:
		var msg WebSocketMessage
		err := json.Unmarshal(msgBytes, &msg)
		assert.NoError(t, err)
		assert.Equal(t, MessageTypeHistory, msg.Type)
		assert.Equal(t, "123456", msg.RoomID)
		
		data := msg.Data.(map[string]interface{})
		assert.Equal(t, float64(2), data["count"])
		
		messageList := data["messages"].([]interface{})
		assert.Len(t, messageList, 2)
		
		// Verify first message
		firstMsg := messageList[0].(map[string]interface{})
		assert.Equal(t, "Hello everyone!", firstMsg["content"])
		assert.Equal(t, "User1", firstMsg["username"])
		
	case <-time.After(1 * time.Second):
		t.Fatal("No message received")
	}
	
	// Verify all expectations
	mockMessageService.AssertExpectations(t)
}

func TestWebSocketIntegration_ParticipantListSynchronization(t *testing.T) {
	// Test participant synchronization by testing the getRoomParticipants functionality
	mockUserService := &MockUserService{}
	mockRoomService := &MockRoomService{}
	mockMessageService := &MockMessageService{}
	
	// Create hub (no need to start it for this test)
	hub := NewWebSocketHub(mockUserService, mockRoomService, mockMessageService)
	
	// Create mock clients
	client1 := &Client{
		hub:       hub,
		userID:    "user1",
		username:  "User1",
		sessionID: "session-1",
		send:      make(chan []byte, 256),
	}
	
	client2 := &Client{
		hub:       hub,
		userID:    "user2",
		username:  "User2",
		sessionID: "session-2",
		send:      make(chan []byte, 256),
	}
	
	// Test empty room
	participants := hub.getRoomParticipants("123456")
	assert.Len(t, participants, 0)
	
	// Add client1 to room
	hub.rooms = make(map[string]map[string]*Client)
	hub.rooms["123456"] = make(map[string]*Client)
	hub.rooms["123456"]["user1"] = client1
	client1.roomID = "123456"
	
	// Test with one participant
	participants = hub.getRoomParticipants("123456")
	assert.Len(t, participants, 1)
	assert.Equal(t, "User1", participants[0]["username"])
	assert.Equal(t, "user1", participants[0]["user_id"])
	
	// Add second client to room
	hub.rooms["123456"]["user2"] = client2
	client2.roomID = "123456"
	
	// Test with two participants
	participants = hub.getRoomParticipants("123456")
	assert.Len(t, participants, 2)
	
	// Verify both participants are present
	usernames := make([]string, len(participants))
	for i, p := range participants {
		usernames[i] = p["username"].(string)
	}
	assert.Contains(t, usernames, "User1")
	assert.Contains(t, usernames, "User2")
	
	// Test removing a participant
	delete(hub.rooms["123456"], "user1")
	participants = hub.getRoomParticipants("123456")
	assert.Len(t, participants, 1)
	assert.Equal(t, "User2", participants[0]["username"])
}

func TestWebSocketIntegration_RoomStateBroadcast(t *testing.T) {
	// Test room state functionality by testing sendRoomState directly
	mockUserService := &MockUserService{}
	mockRoomService := &MockRoomService{}
	mockMessageService := &MockMessageService{}
	
	// Create test data
	location, _ := models.NewGeoPoint(-122.4194, 37.7749)
	room := &models.Room{
		RoomID:      "123456",
		Name:        "Test Room",
		Description: "A test room for integration testing",
		Mode:        models.Interactive,
		Location:    *location,
		Radius:      100,
		IsActive:    true,
		ExpiresAt:   time.Now().Add(2 * time.Hour),
	}
	
	// Setup mock expectations
	mockRoomService.On("GetRoom", "123456").Return(room, nil)
	
	// Create hub
	hub := NewWebSocketHub(mockUserService, mockRoomService, mockMessageService)
	
	// Create mock client
	client := &Client{
		hub:       hub,
		userID:    "user1",
		username:  "User1",
		sessionID: "session-1",
		send:      make(chan []byte, 256),
	}
	
	// Set up room with client
	hub.rooms = make(map[string]map[string]*Client)
	hub.rooms["123456"] = make(map[string]*Client)
	hub.rooms["123456"]["user1"] = client
	client.roomID = "123456"
	
	// Test sendRoomState directly
	hub.sendRoomState(client, "123456")
	
	// Verify room state message was sent
	select {
	case msgBytes := <-client.send:
		var msg WebSocketMessage
		err := json.Unmarshal(msgBytes, &msg)
		assert.NoError(t, err)
		assert.Equal(t, MessageTypeRoomState, msg.Type)
		assert.Equal(t, "123456", msg.RoomID)
		
		data := msg.Data.(map[string]interface{})
		assert.Equal(t, "Test Room", data["room_name"])
		assert.Equal(t, "A test room for integration testing", data["room_description"])
		assert.Equal(t, string(models.Interactive), data["room_mode"])
		assert.Equal(t, float64(1), data["participant_count"])
		assert.Equal(t, true, data["is_active"])
		
		// Verify participants list
		participants := data["participants"].([]interface{})
		assert.Len(t, participants, 1)
		participant := participants[0].(map[string]interface{})
		assert.Equal(t, "User1", participant["username"])
		assert.Equal(t, "user1", participant["user_id"])
		
	case <-time.After(1 * time.Second):
		t.Fatal("No room state message received")
	}
	
	// Verify expectations
	mockRoomService.AssertExpectations(t)
}

func TestWebSocketIntegration_MessageHistoryError(t *testing.T) {
	// Test error handling in message history functionality
	mockUserService := &MockUserService{}
	mockRoomService := &MockRoomService{}
	mockMessageService := &MockMessageService{}
	
	// Setup mock expectations for error scenario
	mockMessageService.On("GetMessageHistoryForJoiner", mock.Anything, "123456", "test-session-123", 50).Return(nil, models.NewValidationError("location", "User is outside room radius"))
	
	// Create hub and start it
	hub := NewWebSocketHub(mockUserService, mockRoomService, mockMessageService)
	go hub.Run()
	
	// Create a mock client
	client := &Client{
		hub:       hub,
		userID:    "user123",
		username:  "TestUser",
		sessionID: "test-session-123",
		send:      make(chan []byte, 256),
	}
	
	// Test sendMessageHistory with error
	hub.sendMessageHistory(client, "123456")
	
	// Verify error message was sent to client
	select {
	case msgBytes := <-client.send:
		var msg WebSocketMessage
		err := json.Unmarshal(msgBytes, &msg)
		assert.NoError(t, err)
		assert.Equal(t, MessageTypeError, msg.Type)
		
		data := msg.Data.(map[string]interface{})
		assert.Contains(t, data["error"], "Failed to load message history")
		assert.Equal(t, "message_history", data["context"])
		
	case <-time.After(1 * time.Second):
		t.Fatal("No error message received")
	}
	
	// Verify expectations
	mockMessageService.AssertExpectations(t)
}

func TestWebSocketIntegration_JoinRoomFlow(t *testing.T) {
	// Test basic join room flow with message history and room state
	mockUserService := &MockUserService{}
	mockRoomService := &MockRoomService{}
	mockMessageService := &MockMessageService{}
	
	// Create test data
	location, _ := models.NewGeoPoint(-122.4194, 37.7749)
	room := &models.Room{
		RoomID:      "123456",
		Name:        "Test Room",
		Description: "A test room",
		Mode:        models.Interactive,
		Location:    *location,
		Radius:      100,
		IsActive:    true,
		ExpiresAt:   time.Now().Add(2 * time.Hour),
	}
	
	// Create existing messages
	messages := []*models.Message{
		{
			ID:        primitive.NewObjectID(),
			RoomID:    "123456",
			UserID:    "existing-user",
			Username:  "ExistingUser",
			Content:   "Welcome to the room!",
			Timestamp: time.Now().Add(-5 * time.Minute),
		},
	}
	
	// Setup mock expectations - only for the methods we actually call
	mockRoomService.On("GetRoom", "123456").Return(room, nil)
	mockMessageService.On("GetMessageHistoryForJoiner", mock.Anything, "123456", "new-session-123", 50).Return(messages, nil)
	
	// Create hub and start it
	hub := NewWebSocketHub(mockUserService, mockRoomService, mockMessageService)
	go hub.Run()
	
	// Create new client
	newClient := &Client{
		hub:       hub,
		userID:    "new-user-id",
		username:  "NewUser",
		sessionID: "new-session-123",
		send:      make(chan []byte, 256),
	}
	
	// Initialize rooms map
	hub.rooms = make(map[string]map[string]*Client)
	
	// Test JoinRoom directly (this tests the core functionality)
	err := hub.JoinRoom(newClient, "123456")
	assert.NoError(t, err)
	
	// Verify client was added to room
	assert.Equal(t, "123456", newClient.roomID)
	assert.Equal(t, 1, hub.GetRoomClientCount("123456"))
	assert.True(t, hub.IsClientInRoom("new-user-id", "123456"))
	
	// Verify room state and message history were sent (check that messages were queued)
	// We expect at least 2 messages: room state and message history
	messageCount := 0
	timeout := time.After(500 * time.Millisecond)
	
	for messageCount < 2 {
		select {
		case msgBytes := <-newClient.send:
			var msg WebSocketMessage
			err := json.Unmarshal(msgBytes, &msg)
			assert.NoError(t, err)
			
			// Verify message types are what we expect
			assert.Contains(t, []string{MessageTypeRoomState, MessageTypeHistory, MessageTypeParticipants}, msg.Type)
			messageCount++
			
		case <-timeout:
			break
		}
	}
	
	// Should have received at least room state and message history
	assert.GreaterOrEqual(t, messageCount, 2, "Should receive room state and message history")
	
	// Verify expectations
	mockRoomService.AssertExpectations(t)
	mockMessageService.AssertExpectations(t)
}

func TestWebSocketIntegration_ParticipantCountTracking(t *testing.T) {
	// Test participant count tracking functionality
	mockUserService := &MockUserService{}
	mockRoomService := &MockRoomService{}
	mockMessageService := &MockMessageService{}
	
	// Create hub
	hub := NewWebSocketHub(mockUserService, mockRoomService, mockMessageService)
	
	// Create multiple clients
	clients := make([]*Client, 3)
	for i := 0; i < 3; i++ {
		clients[i] = &Client{
			hub:       hub,
			userID:    fmt.Sprintf("user%d", i),
			username:  fmt.Sprintf("User%d", i),
			sessionID: fmt.Sprintf("session-%d", i),
			send:      make(chan []byte, 256),
		}
	}
	
	// Initialize room
	hub.rooms = make(map[string]map[string]*Client)
	hub.rooms["123456"] = make(map[string]*Client)
	
	// Test empty room
	assert.Equal(t, 0, hub.GetRoomClientCount("123456"))
	assert.False(t, hub.IsClientInRoom("user0", "123456"))
	
	// Add clients to room sequentially
	for i, client := range clients {
		hub.rooms["123456"][client.userID] = client
		client.roomID = "123456"
		
		// Verify count increases
		assert.Equal(t, i+1, hub.GetRoomClientCount("123456"))
		assert.True(t, hub.IsClientInRoom(client.userID, "123456"))
	}
	
	// Verify final participant count and list
	participants := hub.getRoomParticipants("123456")
	assert.Len(t, participants, 3)
	
	// Verify all usernames are present
	usernames := make(map[string]bool)
	for _, p := range participants {
		usernames[p["username"].(string)] = true
	}
	
	for i := 0; i < 3; i++ {
		assert.True(t, usernames[fmt.Sprintf("User%d", i)], "User%d should be in participants", i)
	}
	
	// Remove clients sequentially
	for i := 0; i < 2; i++ {
		delete(hub.rooms["123456"], clients[i].userID)
		clients[i].roomID = ""
		
		// Verify count decreases
		assert.Equal(t, 3-i-1, hub.GetRoomClientCount("123456"))
		assert.False(t, hub.IsClientInRoom(clients[i].userID, "123456"))
	}
	
	// Verify final state
	assert.Equal(t, 1, hub.GetRoomClientCount("123456"))
	assert.True(t, hub.IsClientInRoom("user2", "123456"))
}

func TestWebSocketIntegration_EmptyMessageHistory(t *testing.T) {
	// Test handling of empty message history for new rooms
	mockUserService := &MockUserService{}
	mockRoomService := &MockRoomService{}
	mockMessageService := &MockMessageService{}
	
	// Setup mock expectations for empty history
	mockMessageService.On("GetMessageHistoryForJoiner", mock.Anything, "123456", "test-session-123", 50).Return([]*models.Message{}, nil)
	
	// Create hub
	hub := NewWebSocketHub(mockUserService, mockRoomService, mockMessageService)
	
	// Create a mock client
	client := &Client{
		hub:       hub,
		userID:    "user123",
		username:  "TestUser",
		sessionID: "test-session-123",
		send:      make(chan []byte, 256),
	}
	
	// Test sendMessageHistory with empty result
	hub.sendMessageHistory(client, "123456")
	
	// Verify empty history message was sent to client
	select {
	case msgBytes := <-client.send:
		var msg WebSocketMessage
		err := json.Unmarshal(msgBytes, &msg)
		assert.NoError(t, err)
		assert.Equal(t, MessageTypeHistory, msg.Type)
		assert.Equal(t, "123456", msg.RoomID)
		
		data := msg.Data.(map[string]interface{})
		assert.Equal(t, float64(0), data["count"])
		
		messageList := data["messages"].([]interface{})
		assert.Len(t, messageList, 0)
		
	case <-time.After(1 * time.Second):
		t.Fatal("No message received")
	}
	
	// Verify expectations
	mockMessageService.AssertExpectations(t)
}

func TestWebSocketIntegration_RoomExpiration(t *testing.T) {
	// Test room expiration notification and client disconnection
	mockUserService := &MockUserService{}
	mockRoomService := &MockRoomService{}
	mockMessageService := &MockMessageService{}
	
	// Create hub and start it
	hub := NewWebSocketHub(mockUserService, mockRoomService, mockMessageService)
	go hub.Run()
	
	// Create clients in room
	client1 := &Client{
		hub:       hub,
		userID:    "user1",
		username:  "User1",
		sessionID: "session-1",
		send:      make(chan []byte, 256),
	}
	
	client2 := &Client{
		hub:       hub,
		userID:    "user2",
		username:  "User2",
		sessionID: "session-2",
		send:      make(chan []byte, 256),
	}
	
	// Set up room with clients
	hub.rooms = make(map[string]map[string]*Client)
	hub.rooms["123456"] = make(map[string]*Client)
	hub.rooms["123456"]["user1"] = client1
	hub.rooms["123456"]["user2"] = client2
	client1.roomID = "123456"
	client2.roomID = "123456"
	
	// Verify initial room state
	assert.Equal(t, 2, hub.GetRoomClientCount("123456"))
	assert.True(t, hub.IsClientInRoom("user1", "123456"))
	assert.True(t, hub.IsClientInRoom("user2", "123456"))
	
	// Notify room expiration
	hub.NotifyRoomExpiration("123456")
	
	// Verify expiration messages were sent to both clients
	for _, client := range []*Client{client1, client2} {
		select {
		case msgBytes := <-client.send:
			var msg WebSocketMessage
			err := json.Unmarshal(msgBytes, &msg)
			assert.NoError(t, err)
			assert.Equal(t, "room_expired", msg.Type)
			assert.Equal(t, "123456", msg.RoomID)
			
			data := msg.Data.(map[string]interface{})
			assert.Contains(t, data["message"], "expired")
			
		case <-time.After(1 * time.Second):
			t.Fatal("No expiration message received")
		}
	}
	
	// Wait for disconnection (should happen after 5 seconds, but we'll trigger it manually for testing)
	hub.DisconnectRoomClients("123456")
	
	// Verify clients were disconnected
	assert.Equal(t, 0, hub.GetRoomClientCount("123456"))
	assert.False(t, hub.IsClientInRoom("user1", "123456"))
	assert.False(t, hub.IsClientInRoom("user2", "123456"))
	
	// Verify disconnection messages were sent
	for _, client := range []*Client{client1, client2} {
		select {
		case msgBytes := <-client.send:
			var msg WebSocketMessage
			err := json.Unmarshal(msgBytes, &msg)
			assert.NoError(t, err)
			assert.Equal(t, "room_closed", msg.Type)
			
			data := msg.Data.(map[string]interface{})
			assert.Contains(t, data["message"], "disconnected")
			
		case <-time.After(1 * time.Second):
			t.Fatal("No disconnection message received")
		}
	}
}

func TestWebSocketIntegration_RoomStateUpdateToSpecificClient(t *testing.T) {
	// Test sending room state update to a specific client
	mockUserService := &MockUserService{}
	mockRoomService := &MockRoomService{}
	mockMessageService := &MockMessageService{}
	
	// Create test data
	location, _ := models.NewGeoPoint(-122.4194, 37.7749)
	room := &models.Room{
		RoomID:      "123456",
		Name:        "Test Room",
		Description: "A test room",
		Mode:        models.Interactive,
		Location:    *location,
		Radius:      100,
		IsActive:    true,
		ExpiresAt:   time.Now().Add(2 * time.Hour),
	}
	
	// Setup mock expectations
	mockRoomService.On("GetRoom", "123456").Return(room, nil)
	
	// Create hub
	hub := NewWebSocketHub(mockUserService, mockRoomService, mockMessageService)
	
	// Create clients
	client1 := &Client{
		hub:       hub,
		userID:    "user1",
		username:  "User1",
		sessionID: "session-1",
		send:      make(chan []byte, 256),
	}
	
	client2 := &Client{
		hub:       hub,
		userID:    "user2",
		username:  "User2",
		sessionID: "session-2",
		send:      make(chan []byte, 256),
	}
	
	// Set up hub state
	hub.clients = make(map[string]*Client)
	hub.clients["user1"] = client1
	hub.clients["user2"] = client2
	
	hub.rooms = make(map[string]map[string]*Client)
	hub.rooms["123456"] = make(map[string]*Client)
	hub.rooms["123456"]["user1"] = client1
	client1.roomID = "123456"
	
	// Client2 is not in the room
	client2.roomID = ""
	
	// Send room state update to specific client
	hub.SendRoomStateUpdateToClient("user1", "123456")
	
	// Verify client1 received room state update
	select {
	case msgBytes := <-client1.send:
		var msg WebSocketMessage
		err := json.Unmarshal(msgBytes, &msg)
		assert.NoError(t, err)
		assert.Equal(t, MessageTypeRoomState, msg.Type)
		assert.Equal(t, "123456", msg.RoomID)
		
	case <-time.After(1 * time.Second):
		t.Fatal("Client1 did not receive room state update")
	}
	
	// Send room state update to client not in room
	hub.SendRoomStateUpdateToClient("user2", "123456")
	
	// Verify client2 did not receive room state update
	select {
	case <-client2.send:
		t.Fatal("Client2 should not have received room state update")
	case <-time.After(100 * time.Millisecond):
		// Expected - client2 should not receive the message
	}
	
	// Verify expectations
	mockRoomService.AssertExpectations(t)
}