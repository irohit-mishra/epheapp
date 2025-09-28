package handlers

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"hyperlocal-chat-app/models"
)

// Using existing mock services from other test files

// MockMessageServiceHub for WebSocket hub tests
type MockMessageServiceHub struct {
	mock.Mock
}

func (m *MockMessageServiceHub) SaveMessage(ctx context.Context, roomID, userID, username, content string) (*models.Message, error) {
	args := m.Called(ctx, roomID, userID, username, content)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.Message), args.Error(1)
}

func (m *MockMessageServiceHub) GetRoomMessages(ctx context.Context, roomID string, limit int) ([]*models.Message, error) {
	args := m.Called(ctx, roomID, limit)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*models.Message), args.Error(1)
}

func (m *MockMessageServiceHub) GetRecentMessages(ctx context.Context, roomID string, since time.Time, limit int) ([]*models.Message, error) {
	args := m.Called(ctx, roomID, since, limit)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*models.Message), args.Error(1)
}

func (m *MockMessageServiceHub) GetMessageHistory(ctx context.Context, roomID, userSessionID string, limit int) ([]*models.Message, error) {
	args := m.Called(ctx, roomID, userSessionID, limit)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*models.Message), args.Error(1)
}

func (m *MockMessageServiceHub) GetMessageHistoryForJoiner(ctx context.Context, roomID, userSessionID string, limit int) ([]*models.Message, error) {
	args := m.Called(ctx, roomID, userSessionID, limit)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*models.Message), args.Error(1)
}

func (m *MockMessageServiceHub) DeleteRoomMessages(ctx context.Context, roomID string) error {
	args := m.Called(ctx, roomID)
	return args.Error(0)
}

func (m *MockMessageServiceHub) CleanupExpiredMessages(ctx context.Context) (int64, error) {
	args := m.Called(ctx)
	return args.Get(0).(int64), args.Error(1)
}

func (m *MockMessageServiceHub) ValidateMessagePermissions(ctx context.Context, roomID, userSessionID string) error {
	args := m.Called(ctx, roomID, userSessionID)
	return args.Error(0)
}

func TestNewWebSocketHub(t *testing.T) {
	mockUserService := &MockUserService{}
	mockRoomService := &MockRoomService{}
	mockMessageService := &MockMessageServiceHub{}

	hub := NewWebSocketHub(mockUserService, mockRoomService, mockMessageService)

	assert.NotNil(t, hub)
	assert.NotNil(t, hub.clients)
	assert.NotNil(t, hub.rooms)
	assert.NotNil(t, hub.register)
	assert.NotNil(t, hub.unregister)
	assert.NotNil(t, hub.broadcast)
	assert.Equal(t, mockUserService, hub.userService)
	assert.Equal(t, mockRoomService, hub.roomService)
}

func TestWebSocketHub_RegisterClient(t *testing.T) {
	mockUserService := &MockUserService{}
	mockRoomService := &MockRoomService{}
	mockMessageService := &MockMessageServiceHub{}

	hub := NewWebSocketHub(mockUserService, mockRoomService, mockMessageService)

	// Create a mock client
	client := &Client{
		hub:      hub,
		userID:   "user123",
		username: "testuser",
		send:     make(chan []byte, 256),
	}

	// Register client
	hub.registerClient(client)

	// Verify client is registered
	assert.Equal(t, client, hub.clients["user123"])
}

func TestWebSocketHub_UnregisterClient(t *testing.T) {
	mockUserService := &MockUserService{}
	mockRoomService := &MockRoomService{}
	mockMessageService := &MockMessageServiceHub{}

	hub := NewWebSocketHub(mockUserService, mockRoomService, mockMessageService)

	// Create and register a mock client
	client := &Client{
		hub:      hub,
		userID:   "user123",
		username: "testuser",
		send:     make(chan []byte, 256),
	}

	hub.clients["user123"] = client

	// Unregister client
	hub.unregisterClient(client)

	// Verify client is unregistered
	_, exists := hub.clients["user123"]
	assert.False(t, exists)
}

func TestWebSocketHub_JoinRoom(t *testing.T) {
	mockUserService := &MockUserService{}
	mockRoomService := &MockRoomService{}
	mockMessageService := &MockMessageServiceHub{}

	hub := NewWebSocketHub(mockUserService, mockRoomService, mockMessageService)

	// Start a goroutine to consume broadcast messages to prevent hanging
	go func() {
		for range hub.broadcast {
			// Consume broadcast messages
		}
	}()

	// Create a mock room
	room := &models.Room{
		RoomID: "123456",
		Name:   "Test Room",
		Mode:   models.Interactive,
	}

	// Mock room service
	mockRoomService.On("GetRoom", "123456").Return(room, nil)
	
	// Mock message service for history
	mockMessageService.On("GetMessageHistoryForJoiner", mock.Anything, "123456", "session123", 50).Return([]*models.Message{}, nil)

	// Create a mock client
	client := &Client{
		hub:       hub,
		userID:    "user123",
		username:  "testuser",
		sessionID: "session123",
		send:      make(chan []byte, 256),
	}

	// Join room
	err := hub.JoinRoom(client, "123456")

	assert.NoError(t, err)
	assert.Equal(t, "123456", client.roomID)
	assert.Equal(t, client, hub.rooms["123456"]["user123"])

	mockRoomService.AssertExpectations(t)
	mockMessageService.AssertExpectations(t)
}

func TestWebSocketHub_LeaveRoom(t *testing.T) {
	mockUserService := &MockUserService{}
	mockRoomService := &MockRoomService{}
	mockMessageService := &MockMessageServiceHub{}

	hub := NewWebSocketHub(mockUserService, mockRoomService, mockMessageService)

	// Start a goroutine to consume broadcast messages to prevent hanging
	go func() {
		for range hub.broadcast {
			// Consume broadcast messages
		}
	}()

	// Create a mock client in a room
	client := &Client{
		hub:      hub,
		userID:   "user123",
		username: "testuser",
		roomID:   "123456",
		send:     make(chan []byte, 256),
	}

	// Set up room
	hub.rooms["123456"] = make(map[string]*Client)
	hub.rooms["123456"]["user123"] = client

	// Leave room
	hub.LeaveRoom(client)

	assert.Equal(t, "", client.roomID)
	_, exists := hub.rooms["123456"]["user123"]
	assert.False(t, exists)
}

func TestWebSocketHub_BroadcastToRoom(t *testing.T) {
	mockUserService := &MockUserService{}
	mockRoomService := &MockRoomService{}
	mockMessageService := &MockMessageServiceHub{}

	hub := NewWebSocketHub(mockUserService, mockRoomService, mockMessageService)

	// Create mock clients
	client1 := &Client{
		hub:      hub,
		userID:   "user1",
		username: "user1",
		roomID:   "123456",
		send:     make(chan []byte, 256),
	}

	client2 := &Client{
		hub:      hub,
		userID:   "user2",
		username: "user2",
		roomID:   "123456",
		send:     make(chan []byte, 256),
	}

	// Set up room
	hub.rooms["123456"] = make(map[string]*Client)
	hub.rooms["123456"]["user1"] = client1
	hub.rooms["123456"]["user2"] = client2

	// Broadcast message
	message := []byte(`{"type":"test","data":"hello"}`)
	broadcastMsg := BroadcastMessage{
		RoomID:  "123456",
		Message: message,
	}

	hub.broadcastToRoom(broadcastMsg)

	// Verify both clients received the message
	select {
	case receivedMsg := <-client1.send:
		assert.Equal(t, message, receivedMsg)
	case <-time.After(100 * time.Millisecond):
		t.Fatal("Client1 did not receive message")
	}

	select {
	case receivedMsg := <-client2.send:
		assert.Equal(t, message, receivedMsg)
	case <-time.After(100 * time.Millisecond):
		t.Fatal("Client2 did not receive message")
	}
}

func TestWebSocketHub_GetRoomParticipants(t *testing.T) {
	mockUserService := &MockUserService{}
	mockRoomService := &MockRoomService{}
	mockMessageService := &MockMessageServiceHub{}

	hub := NewWebSocketHub(mockUserService, mockRoomService, mockMessageService)

	// Create mock clients
	client1 := &Client{
		userID:   "user1",
		username: "user1",
	}

	client2 := &Client{
		userID:   "user2",
		username: "user2",
	}

	// Set up room
	hub.rooms["123456"] = make(map[string]*Client)
	hub.rooms["123456"]["user1"] = client1
	hub.rooms["123456"]["user2"] = client2

	// Get participants
	participants := hub.getRoomParticipants("123456")

	assert.Len(t, participants, 2)
	
	// Check that both users are in participants
	usernames := make([]string, len(participants))
	for i, p := range participants {
		usernames[i] = p["username"].(string)
	}
	
	assert.Contains(t, usernames, "user1")
	assert.Contains(t, usernames, "user2")
}

func TestWebSocketHub_GetRoomClients(t *testing.T) {
	mockUserService := &MockUserService{}
	mockRoomService := &MockRoomService{}
	mockMessageService := &MockMessageServiceHub{}

	hub := NewWebSocketHub(mockUserService, mockRoomService, mockMessageService)

	// Test empty room
	count := hub.GetRoomClients("nonexistent")
	assert.Equal(t, 0, count)

	// Create mock clients
	client1 := &Client{userID: "user1"}
	client2 := &Client{userID: "user2"}

	// Set up room
	hub.rooms["123456"] = make(map[string]*Client)
	hub.rooms["123456"]["user1"] = client1
	hub.rooms["123456"]["user2"] = client2

	// Test room with clients
	count = hub.GetRoomClients("123456")
	assert.Equal(t, 2, count)
}

func TestClient_HandleChatMessage(t *testing.T) {
	mockUserService := &MockUserService{}
	mockRoomService := &MockRoomService{}
	mockMessageService := &MockMessageServiceHub{}

	hub := NewWebSocketHub(mockUserService, mockRoomService, mockMessageService)

	// Start a goroutine to consume broadcast messages to prevent hanging
	go func() {
		for range hub.broadcast {
			// Consume broadcast messages
		}
	}()

	// Create a mock room
	room := &models.Room{
		RoomID: "123456",
		Name:   "Test Room",
		Mode:   models.Interactive,
	}

	mockRoomService.On("GetRoom", "123456").Return(room, nil)

	// Create a mock client in a room
	client := &Client{
		hub:      hub,
		userID:   "user123",
		username: "testuser",
		roomID:   "123456",
		send:     make(chan []byte, 256),
	}

	// Create chat message
	chatData := ChatMessageData{
		Content: "Hello, world!",
	}
	data, _ := json.Marshal(chatData)

	msg := IncomingMessage{
		Type: MessageTypeChat,
		Data: data,
	}

	// Handle chat message
	client.handleChatMessage(msg)

	mockRoomService.AssertExpectations(t)
}

func TestClient_HandleJoinRoom(t *testing.T) {
	mockUserService := &MockUserService{}
	mockRoomService := &MockRoomService{}
	mockMessageService := &MockMessageServiceHub{}

	hub := NewWebSocketHub(mockUserService, mockRoomService, mockMessageService)

	// Start a goroutine to consume broadcast messages to prevent hanging
	go func() {
		for range hub.broadcast {
			// Consume broadcast messages
		}
	}()

	// Create mock user
	location, _ := models.NewGeoPoint(-122.4194, 37.7749)
	user := &models.User{
		Username:  "testuser",
		SessionID: "session123",
		Location:  *location,
	}

	// Create mock room
	room := &models.Room{
		RoomID: "123456",
		Name:   "Test Room",
		Mode:   models.Interactive,
	}

	// Mock services
	mockUserService.On("GetUser", "session123").Return(user, nil)
	mockRoomService.On("JoinRoom", "123456", "session123", user.Location).Return(room, nil)
	mockRoomService.On("GetRoom", "123456").Return(room, nil)

	// Create a mock client
	client := &Client{
		hub:       hub,
		userID:    "user123",
		username:  "testuser",
		sessionID: "session123",
		send:      make(chan []byte, 256),
	}

	// Create join room message
	joinData := JoinRoomData{
		RoomID: "123456",
	}
	data, _ := json.Marshal(joinData)

	msg := IncomingMessage{
		Type: MessageTypeJoin,
		Data: data,
	}

	// Handle join room message
	client.handleJoinRoom(msg)

	assert.Equal(t, "123456", client.roomID)
	mockUserService.AssertExpectations(t)
	mockRoomService.AssertExpectations(t)
}

func TestClient_SendError(t *testing.T) {
	client := &Client{
		send: make(chan []byte, 256),
	}

	client.sendError("Test error message")

	select {
	case msgBytes := <-client.send:
		var msg WebSocketMessage
		err := json.Unmarshal(msgBytes, &msg)
		assert.NoError(t, err)
		assert.Equal(t, MessageTypeError, msg.Type)
		
		data := msg.Data.(map[string]interface{})
		assert.Equal(t, "Test error message", data["error"])
	case <-time.After(100 * time.Millisecond):
		t.Fatal("No error message received")
	}
}

func TestWebSocketHandler_HandleConnection_NoSessionID(t *testing.T) {
	gin.SetMode(gin.TestMode)

	mockUserService := &MockUserService{}
	mockRoomService := &MockRoomService{}
	mockMessageService := &MockMessageServiceHub{}

	handler := NewWebSocketHandler(mockUserService, mockRoomService, mockMessageService)

	// Create test request without session ID
	req := httptest.NewRequest("GET", "/ws/connect", nil)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = req

	handler.HandleConnection(c)

	assert.Equal(t, http.StatusUnauthorized, w.Code)
}

func TestWebSocketHandler_GetConnectionStats(t *testing.T) {
	gin.SetMode(gin.TestMode)

	mockUserService := &MockUserService{}
	mockRoomService := &MockRoomService{}
	mockMessageService := &MockMessageServiceHub{}

	handler := NewWebSocketHandler(mockUserService, mockRoomService, mockMessageService)

	req := httptest.NewRequest("GET", "/ws/stats", nil)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = req

	handler.GetConnectionStats(c)

	assert.Equal(t, http.StatusOK, w.Code)

	var response map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)
	assert.Contains(t, response, "total_clients")
	assert.Contains(t, response, "total_rooms")
}