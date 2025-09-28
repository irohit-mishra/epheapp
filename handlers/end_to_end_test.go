package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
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

// End-to-end integration tests that simulate real user scenarios

func TestE2E_CompleteUserFlow(t *testing.T) {
	gin.SetMode(gin.TestMode)

	// Mock services
	mockUserService := new(MockUserService)
	mockRoomService := new(MockRoomService)
	mockMessageService := new(MockMessageServiceIntegration)

	// Create router and WebSocket handler
	router := NewRouter(mockUserService, mockRoomService, mockMessageService)
	apiEngine := router.SetupRoutes()

	wsHandler := NewWebSocketHandler(mockUserService, mockRoomService, mockMessageService)

	// Create test servers
	apiServer := httptest.NewServer(apiEngine)
	defer apiServer.Close()

	wsServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c, _ := gin.CreateTestContext(w)
		c.Request = r
		sessionID := r.URL.Query().Get("session_id")
		c.Set("session_id", sessionID)
		wsHandler.HandleConnection(c)
	}))
	defer wsServer.Close()

	// Test data
	location, _ := models.NewGeoPoint(-122.4194, 37.7749)
	
	user1 := &models.User{
		ID:        primitive.NewObjectID(),
		Username:  "Alice",
		SessionID: "alice-session-123",
		Location:  *location,
		CreatedAt: time.Now(),
		LastActive: time.Now(),
	}

	user2 := &models.User{
		ID:        primitive.NewObjectID(),
		Username:  "Bob",
		SessionID: "bob-session-456",
		Location:  *location,
		CreatedAt: time.Now(),
		LastActive: time.Now(),
	}

	testRoom := &models.Room{
		ID:           primitive.NewObjectID(),
		RoomID:       "123456",
		Name:         "Coffee Shop Chat",
		Description:  "Chat for people at the local coffee shop",
		CreatorID:    "alice-session-123",
		Location:     *location,
		Radius:       100,
		Duration:     2,
		Mode:         models.Interactive,
		QRCode:       "test-qr-code",
		Participants: []string{"alice-session-123"},
		CreatedAt:    time.Now(),
		ExpiresAt:    time.Now().Add(2 * time.Hour),
		IsActive:     true,
	}

	testMessage1 := &models.Message{
		ID:        primitive.NewObjectID(),
		RoomID:    "123456",
		UserID:    user1.ID.Hex(),
		Username:  user1.Username,
		Content:   "Hello everyone!",
		Timestamp: time.Now(),
	}

	testMessage2 := &models.Message{
		ID:        primitive.NewObjectID(),
		RoomID:    "123456",
		UserID:    user2.ID.Hex(),
		Username:  user2.Username,
		Content:   "Hi Alice! Great to see you here.",
		Timestamp: time.Now(),
	}

	t.Run("Complete user journey with real-time chat", func(t *testing.T) {
		// Step 1: Alice creates an account
		mockUserService.On("GenerateUser", *location).Return(user1, nil).Once()

		createUserReq := CreateUserRequest{
			Longitude: -122.4194,
			Latitude:  37.7749,
		}
		body, _ := json.Marshal(createUserReq)
		resp, err := http.Post(apiServer.URL+"/api/users", "application/json", bytes.NewBuffer(body))
		assert.NoError(t, err)
		assert.Equal(t, http.StatusCreated, resp.StatusCode)

		var aliceResponse UserResponse
		json.NewDecoder(resp.Body).Decode(&aliceResponse)
		resp.Body.Close()
		assert.Equal(t, user1.Username, aliceResponse.Username)

		// Step 2: Bob creates an account
		mockUserService.On("GenerateUser", *location).Return(user2, nil).Once()

		resp, err = http.Post(apiServer.URL+"/api/users", "application/json", bytes.NewBuffer(body))
		assert.NoError(t, err)
		assert.Equal(t, http.StatusCreated, resp.StatusCode)

		var bobResponse UserResponse
		json.NewDecoder(resp.Body).Decode(&bobResponse)
		resp.Body.Close()
		assert.Equal(t, user2.Username, bobResponse.Username)

		// Step 3: Alice creates a room
		createRoomReq := models.CreateRoomRequest{
			Name:        "Coffee Shop Chat",
			Description: "Chat for people at the local coffee shop",
			Location:    *location,
			Radius:      100,
			Duration:    2,
			Mode:        models.Interactive,
		}
		mockRoomService.On("CreateRoom", createRoomReq, user1.SessionID).Return(testRoom, nil).Once()

		// Mock session validation for Alice
		mockUserService.On("ValidateSession", user1.SessionID).Return(user1, nil)
		mockUserService.On("RefreshSession", user1.SessionID).Return(nil)

		createRoomAPIReq := CreateRoomAPIRequest{
			Name:        "Coffee Shop Chat",
			Description: "Chat for people at the local coffee shop",
			Longitude:   -122.4194,
			Latitude:    37.7749,
			Radius:      100,
			Duration:    2,
			Mode:        "interactive",
		}
		body, _ = json.Marshal(createRoomAPIReq)
		req, _ := http.NewRequest("POST", apiServer.URL+"/api/rooms", bytes.NewBuffer(body))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+user1.SessionID)

		client := &http.Client{}
		resp, err = client.Do(req)
		assert.NoError(t, err)
		assert.Equal(t, http.StatusCreated, resp.StatusCode)

		var roomResponse RoomResponse
		json.NewDecoder(resp.Body).Decode(&roomResponse)
		resp.Body.Close()
		assert.Equal(t, testRoom.RoomID, roomResponse.RoomID)

		// Step 4: Bob discovers nearby rooms
		mockRoomService.On("GetNearbyRooms", *location, 1000).Return([]*models.Room{testRoom}, nil).Once()

		resp, err = http.Get(apiServer.URL + "/api/rooms/nearby?longitude=-122.4194&latitude=37.7749&radius=1000")
		assert.NoError(t, err)
		assert.Equal(t, http.StatusOK, resp.StatusCode)

		var nearbyResponse map[string]interface{}
		json.NewDecoder(resp.Body).Decode(&nearbyResponse)
		resp.Body.Close()
		assert.Equal(t, 1, int(nearbyResponse["count"].(float64)))

		// Step 5: Both users connect to WebSocket
		wsURL := "ws" + strings.TrimPrefix(wsServer.URL, "http")

		// Alice connects
		aliceConn, _, err := websocket.DefaultDialer.Dial(wsURL+"?session_id="+user1.SessionID, nil)
		assert.NoError(t, err)
		defer aliceConn.Close()

		// Bob connects
		bobConn, _, err := websocket.DefaultDialer.Dial(wsURL+"?session_id="+user2.SessionID, nil)
		assert.NoError(t, err)
		defer bobConn.Close()

		// Set up WebSocket mocks
		mockUserService.On("ValidateSession", user1.SessionID).Return(user1, nil)
		mockUserService.On("ValidateSession", user2.SessionID).Return(user2, nil)
		mockUserService.On("GetUser", user1.SessionID).Return(user1, nil)
		mockUserService.On("GetUser", user2.SessionID).Return(user2, nil)

		// Alice is already in the room (creator)
		mockRoomService.On("GetRoom", "123456").Return(testRoom, nil)
		mockMessageService.On("GetMessageHistoryForJoiner", mock.Anything, "123456", user1.SessionID, 50).Return([]*models.Message{}, nil)

		// Alice joins room via WebSocket
		joinMsg := IncomingMessage{
			Type: MessageTypeJoin,
			Data: json.RawMessage(`{"room_id": "123456"}`),
		}
		err = aliceConn.WriteJSON(joinMsg)
		assert.NoError(t, err)

		// Read Alice's join response
		var aliceJoinResponse WebSocketMessage
		err = aliceConn.ReadJSON(&aliceJoinResponse)
		assert.NoError(t, err)
		assert.Equal(t, MessageTypeJoinSuccess, aliceJoinResponse.Type)

		// Step 6: Bob joins the room
		updatedRoom := *testRoom
		updatedRoom.Participants = []string{"alice-session-123", "bob-session-456"}
		
		mockRoomService.On("JoinRoom", "123456", user2.SessionID, user2.Location).Return(&updatedRoom, nil).Once()
		mockMessageService.On("GetMessageHistoryForJoiner", mock.Anything, "123456", user2.SessionID, 50).Return([]*models.Message{}, nil)

		err = bobConn.WriteJSON(joinMsg)
		assert.NoError(t, err)

		// Read Bob's join response
		var bobJoinResponse WebSocketMessage
		err = bobConn.ReadJSON(&bobJoinResponse)
		assert.NoError(t, err)
		assert.Equal(t, MessageTypeJoinSuccess, bobJoinResponse.Type)

		// Step 7: Real-time chat exchange
		mockMessageService.On("SaveMessage", mock.Anything, "123456", user1.ID.Hex(), user1.Username, "Hello everyone!").Return(testMessage1, nil).Once()

		// Alice sends a message
		chatMsg := IncomingMessage{
			Type: MessageTypeChat,
			Data: json.RawMessage(`{"content": "Hello everyone!"}`),
		}
		err = aliceConn.WriteJSON(chatMsg)
		assert.NoError(t, err)

		// Both users should receive the message
		var aliceMsg, bobMsg WebSocketMessage
		var wg sync.WaitGroup
		wg.Add(2)

		go func() {
			defer wg.Done()
			aliceConn.ReadJSON(&aliceMsg)
		}()

		go func() {
			defer wg.Done()
			bobConn.ReadJSON(&bobMsg)
		}()

		// Wait for both reads with timeout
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

		// Verify both received the message
		assert.Equal(t, MessageTypeMessage, aliceMsg.Type)
		assert.Equal(t, MessageTypeMessage, bobMsg.Type)

		aliceMsgData := aliceMsg.Data.(map[string]interface{})
		bobMsgData := bobMsg.Data.(map[string]interface{})
		assert.Equal(t, "Hello everyone!", aliceMsgData["content"])
		assert.Equal(t, "Hello everyone!", bobMsgData["content"])
		assert.Equal(t, user1.Username, aliceMsgData["username"])
		assert.Equal(t, user1.Username, bobMsgData["username"])

		// Step 8: Bob responds
		mockMessageService.On("SaveMessage", mock.Anything, "123456", user2.ID.Hex(), user2.Username, "Hi Alice! Great to see you here.").Return(testMessage2, nil).Once()

		bobChatMsg := IncomingMessage{
			Type: MessageTypeChat,
			Data: json.RawMessage(`{"content": "Hi Alice! Great to see you here."}`),
		}
		err = bobConn.WriteJSON(bobChatMsg)
		assert.NoError(t, err)

		// Both users should receive Bob's message
		wg.Add(2)
		go func() {
			defer wg.Done()
			aliceConn.ReadJSON(&aliceMsg)
		}()

		go func() {
			defer wg.Done()
			bobConn.ReadJSON(&bobMsg)
		}()

		go func() {
			wg.Wait()
			close(done)
		}()

		select {
		case <-done:
			// Success
		case <-time.After(5 * time.Second):
			t.Fatal("Timeout waiting for Bob's message")
		}

		// Verify Bob's message was received
		aliceMsgData = aliceMsg.Data.(map[string]interface{})
		bobMsgData = bobMsg.Data.(map[string]interface{})
		assert.Equal(t, "Hi Alice! Great to see you here.", aliceMsgData["content"])
		assert.Equal(t, "Hi Alice! Great to see you here.", bobMsgData["content"])
		assert.Equal(t, user2.Username, aliceMsgData["username"])
		assert.Equal(t, user2.Username, bobMsgData["username"])

		// Step 9: Bob leaves the room via API
		mockRoomService.On("LeaveRoom", "123456", user2.SessionID).Return(nil).Once()

		req, _ = http.NewRequest("DELETE", apiServer.URL+"/api/rooms/123456/leave", nil)
		req.Header.Set("Authorization", "Bearer "+user2.SessionID)

		resp, err = client.Do(req)
		assert.NoError(t, err)
		assert.Equal(t, http.StatusOK, resp.StatusCode)
		resp.Body.Close()

		// Verify all expectations
		mockUserService.AssertExpectations(t)
		mockRoomService.AssertExpectations(t)
		mockMessageService.AssertExpectations(t)
	})
}

func TestE2E_RoomExpirationFlow(t *testing.T) {
	gin.SetMode(gin.TestMode)

	// Mock services
	mockUserService := new(MockUserService)
	mockRoomService := new(MockRoomService)
	mockMessageService := new(MockMessageServiceIntegration)

	// Create WebSocket handler
	wsHandler := NewWebSocketHandler(mockUserService, mockRoomService, mockMessageService)
	hub := wsHandler.hub

	// Create test server
	wsServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c, _ := gin.CreateTestContext(w)
		c.Request = r
		sessionID := r.URL.Query().Get("session_id")
		c.Set("session_id", sessionID)
		wsHandler.HandleConnection(c)
	}))
	defer wsServer.Close()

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
		Name:         "Expiring Room",
		Mode:         models.Interactive,
		Location:     *location,
		Participants: []string{"test-session-123"},
		IsActive:     true,
		ExpiresAt:    time.Now().Add(1 * time.Second), // Expires very soon
	}

	t.Run("Room expiration notification flow", func(t *testing.T) {
		// Set up mocks
		mockUserService.On("ValidateSession", "test-session-123").Return(testUser, nil)
		mockUserService.On("GetUser", "test-session-123").Return(testUser, nil)
		mockRoomService.On("JoinRoom", "123456", "test-session-123", testUser.Location).Return(testRoom, nil)
		mockRoomService.On("GetRoom", "123456").Return(testRoom, nil)
		mockMessageService.On("GetMessageHistoryForJoiner", mock.Anything, "123456", "test-session-123", 50).Return([]*models.Message{}, nil)

		// Connect to WebSocket
		wsURL := "ws" + strings.TrimPrefix(wsServer.URL, "http")
		conn, _, err := websocket.DefaultDialer.Dial(wsURL+"?session_id=test-session-123", nil)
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

		// Simulate room expiration
		time.Sleep(100 * time.Millisecond) // Give time for connection to stabilize
		hub.NotifyRoomExpiration("123456")

		// Read expiration notification
		var expirationResponse WebSocketMessage
		conn.SetReadDeadline(time.Now().Add(2 * time.Second))
		err = conn.ReadJSON(&expirationResponse)
		assert.NoError(t, err)
		assert.Equal(t, MessageTypeRoomExpired, expirationResponse.Type)

		// Verify expiration message content
		expirationData := expirationResponse.Data.(map[string]interface{})
		assert.Equal(t, "123456", expirationData["room_id"])
		assert.Contains(t, expirationData["message"], "expired")

		mockUserService.AssertExpectations(t)
		mockRoomService.AssertExpectations(t)
		mockMessageService.AssertExpectations(t)
	})
}

func TestE2E_ErrorRecoveryFlow(t *testing.T) {
	gin.SetMode(gin.TestMode)

	// Mock services
	mockUserService := new(MockUserService)
	mockRoomService := new(MockRoomService)
	mockMessageService := new(MockMessageServiceIntegration)

	// Create router
	router := NewRouter(mockUserService, mockRoomService, mockMessageService)
	apiEngine := router.SetupRoutes()

	// Create test server
	apiServer := httptest.NewServer(apiEngine)
	defer apiServer.Close()

	// Test data
	location, _ := models.NewGeoPoint(-122.4194, 37.7749)
	testUser := &models.User{
		ID:        primitive.NewObjectID(),
		Username:  "TestUser",
		SessionID: "test-session-123",
		Location:  *location,
	}

	t.Run("Service failure and recovery", func(t *testing.T) {
		// Step 1: Successful user creation
		mockUserService.On("GenerateUser", *location).Return(testUser, nil).Once()

		createUserReq := CreateUserRequest{
			Longitude: -122.4194,
			Latitude:  37.7749,
		}
		body, _ := json.Marshal(createUserReq)
		resp, err := http.Post(apiServer.URL+"/api/users", "application/json", bytes.NewBuffer(body))
		assert.NoError(t, err)
		assert.Equal(t, http.StatusCreated, resp.StatusCode)
		resp.Body.Close()

		// Step 2: Service failure scenario
		mockUserService.On("GenerateUser", *location).Return((*models.User)(nil), fmt.Errorf("database connection failed")).Once()

		resp, err = http.Post(apiServer.URL+"/api/users", "application/json", bytes.NewBuffer(body))
		assert.NoError(t, err)
		assert.Equal(t, http.StatusInternalServerError, resp.StatusCode)

		var errorResponse map[string]interface{}
		json.NewDecoder(resp.Body).Decode(&errorResponse)
		resp.Body.Close()
		assert.Contains(t, errorResponse, "error")

		// Step 3: Service recovery
		newUser := &models.User{
			ID:        primitive.NewObjectID(),
			Username:  "RecoveredUser",
			SessionID: "recovered-session-456",
			Location:  *location,
		}
		mockUserService.On("GenerateUser", *location).Return(newUser, nil).Once()

		resp, err = http.Post(apiServer.URL+"/api/users", "application/json", bytes.NewBuffer(body))
		assert.NoError(t, err)
		assert.Equal(t, http.StatusCreated, resp.StatusCode)

		var userResponse UserResponse
		json.NewDecoder(resp.Body).Decode(&userResponse)
		resp.Body.Close()
		assert.Equal(t, newUser.Username, userResponse.Username)

		mockUserService.AssertExpectations(t)
	})
}

func TestE2E_HighConcurrencyScenario(t *testing.T) {
	gin.SetMode(gin.TestMode)

	// Mock services
	mockUserService := new(MockUserService)
	mockRoomService := new(MockRoomService)
	mockMessageService := new(MockMessageServiceIntegration)

	// Create router
	router := NewRouter(mockUserService, mockRoomService, mockMessageService)
	apiEngine := router.SetupRoutes()

	// Create test server
	apiServer := httptest.NewServer(apiEngine)
	defer apiServer.Close()

	// Test data
	location, _ := models.NewGeoPoint(-122.4194, 37.7749)
	numConcurrentUsers := 20

	// Create mock users
	users := make([]*models.User, numConcurrentUsers)
	for i := 0; i < numConcurrentUsers; i++ {
		users[i] = &models.User{
			ID:        primitive.NewObjectID(),
			Username:  fmt.Sprintf("ConcurrentUser%d", i),
			SessionID: fmt.Sprintf("concurrent-session-%d", i),
			Location:  *location,
		}
		mockUserService.On("GenerateUser", *location).Return(users[i], nil).Once()
	}

	t.Run("High concurrency user creation", func(t *testing.T) {
		var wg sync.WaitGroup
		results := make([]UserResponse, numConcurrentUsers)
		errors := make([]error, numConcurrentUsers)

		startTime := time.Now()

		for i := 0; i < numConcurrentUsers; i++ {
			wg.Add(1)
			go func(userIndex int) {
				defer wg.Done()

				createUserReq := CreateUserRequest{
					Longitude: -122.4194,
					Latitude:  37.7749,
				}
				body, _ := json.Marshal(createUserReq)
				resp, err := http.Post(apiServer.URL+"/api/users", "application/json", bytes.NewBuffer(body))
				if err != nil {
					errors[userIndex] = err
					return
				}
				defer resp.Body.Close()

				if resp.StatusCode != http.StatusCreated {
					errors[userIndex] = fmt.Errorf("unexpected status code: %d", resp.StatusCode)
					return
				}

				var userResponse UserResponse
				err = json.NewDecoder(resp.Body).Decode(&userResponse)
				if err != nil {
					errors[userIndex] = err
					return
				}

				results[userIndex] = userResponse
			}(i)
		}

		wg.Wait()
		duration := time.Since(startTime)

		t.Logf("Created %d users concurrently in %v", numConcurrentUsers, duration)

		// Verify all users were created successfully
		successCount := 0
		for i, err := range errors {
			if err != nil {
				t.Errorf("User %d creation failed: %v", i, err)
			} else {
				successCount++
				assert.NotEmpty(t, results[i].Username)
				assert.NotEmpty(t, results[i].SessionID)
			}
		}

		assert.Equal(t, numConcurrentUsers, successCount, "All users should be created successfully")

		// Performance assertion
		usersPerSecond := float64(numConcurrentUsers) / duration.Seconds()
		t.Logf("Performance: %.0f users per second", usersPerSecond)
		assert.Greater(t, usersPerSecond, 10.0, "Should create at least 10 users per second")

		mockUserService.AssertExpectations(t)
	})
}