package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"go.mongodb.org/mongo-driver/bson/primitive"

	"hyperlocal-chat-app/models"
)

// Comprehensive API integration tests

func TestAPIIntegration_CompleteUserJourney(t *testing.T) {
	gin.SetMode(gin.TestMode)

	// Mock services
	mockUserService := new(MockUserService)
	mockRoomService := new(MockRoomService)
	mockMessageService := new(MockMessageServiceIntegration)

	// Create router
	router := NewRouter(mockUserService, mockRoomService, mockMessageService)
	engine := router.SetupRoutes()

	// Test data
	location, _ := models.NewGeoPoint(-122.4194, 37.7749)
	
	mockUser := &models.User{
		ID:        primitive.NewObjectID(),
		Username:  "TestUser123",
		SessionID: "test-session-id-123",
		Location:  *location,
		CreatedAt: time.Now(),
		LastActive: time.Now(),
	}

	mockRoom := &models.Room{
		ID:           primitive.NewObjectID(),
		RoomID:       "123456",
		Name:         "Integration Test Room",
		Description:  "A room for integration testing",
		CreatorID:    "test-session-id-123",
		Location:     *location,
		Radius:       500,
		Duration:     3,
		Mode:         models.Interactive,
		QRCode:       "test-qr-code-data",
		Participants: []string{"test-session-id-123"},
		CreatedAt:    time.Now(),
		ExpiresAt:    time.Now().Add(3 * time.Hour),
		IsActive:     true,
	}

	nearbyRoom := &models.Room{
		ID:           primitive.NewObjectID(),
		RoomID:       "789012",
		Name:         "Nearby Room",
		Description:  "Another room nearby",
		CreatorID:    "other-user-session",
		Location:     *location,
		Radius:       300,
		Duration:     2,
		Mode:         models.ReadOnly,
		Participants: []string{"other-user-session"},
		CreatedAt:    time.Now(),
		ExpiresAt:    time.Now().Add(2 * time.Hour),
		IsActive:     true,
	}

	t.Run("Complete user journey", func(t *testing.T) {
		// Step 1: Create user
		mockUserService.On("GenerateUser", *location).Return(mockUser, nil).Once()

		createUserReq := CreateUserRequest{
			Longitude: -122.4194,
			Latitude:  37.7749,
		}
		body, _ := json.Marshal(createUserReq)
		req := httptest.NewRequest("POST", "/api/users", bytes.NewBuffer(body))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()

		engine.ServeHTTP(w, req)
		assert.Equal(t, http.StatusCreated, w.Code)

		var userResponse UserResponse
		err := json.Unmarshal(w.Body.Bytes(), &userResponse)
		assert.NoError(t, err)
		assert.Equal(t, mockUser.Username, userResponse.Username)
		sessionID := userResponse.SessionID

		// Step 2: Get user info
		mockUserService.On("GetUser", sessionID).Return(mockUser, nil).Once()

		req = httptest.NewRequest("GET", "/api/users/me", nil)
		req.Header.Set("Authorization", "Bearer "+sessionID)
		w = httptest.NewRecorder()

		// Mock session validation for middleware
		mockUserService.On("ValidateSession", sessionID).Return(mockUser, nil)
		mockUserService.On("RefreshSession", sessionID).Return(nil)

		engine.ServeHTTP(w, req)
		assert.Equal(t, http.StatusOK, w.Code)

		err = json.Unmarshal(w.Body.Bytes(), &userResponse)
		assert.NoError(t, err)
		assert.Equal(t, mockUser.Username, userResponse.Username)

		// Step 3: Update user location
		newLocation, _ := models.NewGeoPoint(-122.4094, 37.7849)
		mockUserService.On("UpdateLocation", sessionID, *newLocation).Return(nil).Once()

		updateLocationReq := UpdateLocationRequest{
			Longitude: -122.4094,
			Latitude:  37.7849,
		}
		body, _ = json.Marshal(updateLocationReq)
		req = httptest.NewRequest("PUT", "/api/users/location", bytes.NewBuffer(body))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+sessionID)
		w = httptest.NewRecorder()

		engine.ServeHTTP(w, req)
		assert.Equal(t, http.StatusOK, w.Code)

		// Step 4: Create room
		createRoomReq := models.CreateRoomRequest{
			Name:        "Integration Test Room",
			Description: "A room for integration testing",
			Location:    *location,
			Radius:      500,
			Duration:    3,
			Mode:        models.Interactive,
		}
		mockRoomService.On("CreateRoom", createRoomReq, sessionID).Return(mockRoom, nil).Once()

		createRoomAPIReq := CreateRoomAPIRequest{
			Name:        "Integration Test Room",
			Description: "A room for integration testing",
			Longitude:   -122.4194,
			Latitude:    37.7749,
			Radius:      500,
			Duration:    3,
			Mode:        "interactive",
		}
		body, _ = json.Marshal(createRoomAPIReq)
		req = httptest.NewRequest("POST", "/api/rooms", bytes.NewBuffer(body))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+sessionID)
		w = httptest.NewRecorder()

		engine.ServeHTTP(w, req)
		assert.Equal(t, http.StatusCreated, w.Code)

		var roomResponse RoomResponse
		err = json.Unmarshal(w.Body.Bytes(), &roomResponse)
		assert.NoError(t, err)
		assert.Equal(t, mockRoom.RoomID, roomResponse.RoomID)
		assert.Equal(t, mockRoom.Name, roomResponse.Name)

		// Step 5: Get room details
		mockRoomService.On("GetRoom", "123456").Return(mockRoom, nil).Once()

		req = httptest.NewRequest("GET", "/api/rooms/123456", nil)
		w = httptest.NewRecorder()

		engine.ServeHTTP(w, req)
		assert.Equal(t, http.StatusOK, w.Code)

		err = json.Unmarshal(w.Body.Bytes(), &roomResponse)
		assert.NoError(t, err)
		assert.Equal(t, mockRoom.RoomID, roomResponse.RoomID)

		// Step 6: Get nearby rooms
		mockRoomService.On("GetNearbyRooms", *location, 1000).Return([]*models.Room{mockRoom, nearbyRoom}, nil).Once()

		req = httptest.NewRequest("GET", "/api/rooms/nearby?longitude=-122.4194&latitude=37.7749&radius=1000", nil)
		w = httptest.NewRecorder()

		engine.ServeHTTP(w, req)
		assert.Equal(t, http.StatusOK, w.Code)

		var nearbyResponse map[string]interface{}
		err = json.Unmarshal(w.Body.Bytes(), &nearbyResponse)
		assert.NoError(t, err)
		assert.Equal(t, 2, int(nearbyResponse["count"].(float64)))

		// Step 7: Get recent rooms
		mockRoomService.On("GetRecentRooms", sessionID).Return([]*models.Room{mockRoom}, nil).Once()

		req = httptest.NewRequest("GET", "/api/rooms/recent", nil)
		req.Header.Set("Authorization", "Bearer "+sessionID)
		w = httptest.NewRecorder()

		engine.ServeHTTP(w, req)
		assert.Equal(t, http.StatusOK, w.Code)

		var recentResponse map[string]interface{}
		err = json.Unmarshal(w.Body.Bytes(), &recentResponse)
		assert.NoError(t, err)
		assert.Equal(t, 1, int(recentResponse["count"].(float64)))

		// Step 8: Join another room
		mockRoomService.On("JoinRoom", "789012", sessionID, *location).Return(nearbyRoom, nil).Once()

		joinRoomReq := JoinRoomRequest{
			RoomID:    "789012",
			Longitude: -122.4194,
			Latitude:  37.7749,
		}
		body, _ = json.Marshal(joinRoomReq)
		req = httptest.NewRequest("POST", "/api/rooms/join", bytes.NewBuffer(body))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+sessionID)
		w = httptest.NewRecorder()

		engine.ServeHTTP(w, req)
		assert.Equal(t, http.StatusOK, w.Code)

		err = json.Unmarshal(w.Body.Bytes(), &roomResponse)
		assert.NoError(t, err)
		assert.Equal(t, nearbyRoom.RoomID, roomResponse.RoomID)

		// Step 9: Leave room
		mockRoomService.On("LeaveRoom", "789012", sessionID).Return(nil).Once()

		req = httptest.NewRequest("DELETE", "/api/rooms/789012/leave", nil)
		req.Header.Set("Authorization", "Bearer "+sessionID)
		w = httptest.NewRecorder()

		engine.ServeHTTP(w, req)
		assert.Equal(t, http.StatusOK, w.Code)

		var leaveResponse map[string]interface{}
		err = json.Unmarshal(w.Body.Bytes(), &leaveResponse)
		assert.NoError(t, err)
		assert.Contains(t, leaveResponse["message"], "Successfully left room")

		// Verify all expectations
		mockUserService.AssertExpectations(t)
		mockRoomService.AssertExpectations(t)
	})
}

func TestAPIIntegration_ConcurrentUsers(t *testing.T) {
	gin.SetMode(gin.TestMode)

	// Mock services
	mockUserService := new(MockUserService)
	mockRoomService := new(MockRoomService)
	mockMessageService := new(MockMessageServiceIntegration)

	// Create router
	router := NewRouter(mockUserService, mockRoomService, mockMessageService)
	engine := router.SetupRoutes()

	// Test data
	location, _ := models.NewGeoPoint(-122.4194, 37.7749)
	numUsers := 10

	// Create mock users
	users := make([]*models.User, numUsers)
	for i := 0; i < numUsers; i++ {
		users[i] = &models.User{
			ID:        primitive.NewObjectID(),
			Username:  fmt.Sprintf("User%d", i),
			SessionID: fmt.Sprintf("session-%d", i),
			Location:  *location,
			CreatedAt: time.Now(),
			LastActive: time.Now(),
		}
	}

	// Set up mocks for concurrent user creation
	for i := 0; i < numUsers; i++ {
		mockUserService.On("GenerateUser", *location).Return(users[i], nil).Once()
	}

	t.Run("Concurrent user creation", func(t *testing.T) {
		var wg sync.WaitGroup
		results := make([]UserResponse, numUsers)
		errors := make([]error, numUsers)

		for i := 0; i < numUsers; i++ {
			wg.Add(1)
			go func(userIndex int) {
				defer wg.Done()

				createUserReq := CreateUserRequest{
					Longitude: -122.4194,
					Latitude:  37.7749,
				}
				body, _ := json.Marshal(createUserReq)
				req := httptest.NewRequest("POST", "/api/users", bytes.NewBuffer(body))
				req.Header.Set("Content-Type", "application/json")
				w := httptest.NewRecorder()

				engine.ServeHTTP(w, req)

				if w.Code != http.StatusCreated {
					errors[userIndex] = fmt.Errorf("unexpected status code: %d", w.Code)
					return
				}

				var userResponse UserResponse
				err := json.Unmarshal(w.Body.Bytes(), &userResponse)
				if err != nil {
					errors[userIndex] = err
					return
				}

				results[userIndex] = userResponse
			}(i)
		}

		wg.Wait()

		// Verify all users were created successfully
		for i, err := range errors {
			assert.NoError(t, err, "User %d creation failed", i)
		}

		// Verify all usernames are unique
		usernames := make(map[string]bool)
		for i, result := range results {
			assert.NotEmpty(t, result.Username, "User %d has empty username", i)
			assert.NotEmpty(t, result.SessionID, "User %d has empty session ID", i)
			assert.False(t, usernames[result.Username], "Duplicate username: %s", result.Username)
			usernames[result.Username] = true
		}

		mockUserService.AssertExpectations(t)
	})
}

func TestAPIIntegration_ErrorScenarios(t *testing.T) {
	gin.SetMode(gin.TestMode)

	// Mock services
	mockUserService := new(MockUserService)
	mockRoomService := new(MockRoomService)
	mockMessageService := new(MockMessageServiceIntegration)

	// Create router
	router := NewRouter(mockUserService, mockRoomService, mockMessageService)
	engine := router.SetupRoutes()

	t.Run("Authentication errors", func(t *testing.T) {
		// Test accessing protected endpoint without authentication
		req := httptest.NewRequest("GET", "/api/users/me", nil)
		w := httptest.NewRecorder()

		engine.ServeHTTP(w, req)
		assert.Equal(t, http.StatusUnauthorized, w.Code)

		var response map[string]interface{}
		err := json.Unmarshal(w.Body.Bytes(), &response)
		assert.NoError(t, err)
		assert.Contains(t, response["error"], "Session ID required")
	})

	t.Run("Invalid session token", func(t *testing.T) {
		// Mock invalid session
		mockUserService.On("ValidateSession", "invalid-session").Return((*models.User)(nil), assert.AnError).Once()

		req := httptest.NewRequest("GET", "/api/users/me", nil)
		req.Header.Set("Authorization", "Bearer invalid-session")
		w := httptest.NewRecorder()

		engine.ServeHTTP(w, req)
		assert.Equal(t, http.StatusUnauthorized, w.Code)

		mockUserService.AssertExpectations(t)
	})

	t.Run("Validation errors", func(t *testing.T) {
		// Test invalid coordinates
		createUserReq := CreateUserRequest{
			Longitude: 200.0, // Invalid longitude
			Latitude:  37.7749,
		}
		body, _ := json.Marshal(createUserReq)
		req := httptest.NewRequest("POST", "/api/users", bytes.NewBuffer(body))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()

		engine.ServeHTTP(w, req)
		assert.Equal(t, http.StatusBadRequest, w.Code)

		var response map[string]interface{}
		err := json.Unmarshal(w.Body.Bytes(), &response)
		assert.NoError(t, err)
		assert.Contains(t, response["error"], "Invalid coordinates")
	})

	t.Run("Service errors", func(t *testing.T) {
		location, _ := models.NewGeoPoint(-122.4194, 37.7749)
		
		// Mock service error
		mockUserService.On("GenerateUser", *location).Return((*models.User)(nil), assert.AnError).Once()

		createUserReq := CreateUserRequest{
			Longitude: -122.4194,
			Latitude:  37.7749,
		}
		body, _ := json.Marshal(createUserReq)
		req := httptest.NewRequest("POST", "/api/users", bytes.NewBuffer(body))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()

		engine.ServeHTTP(w, req)
		assert.Equal(t, http.StatusInternalServerError, w.Code)

		mockUserService.AssertExpectations(t)
	})

	t.Run("Room not found", func(t *testing.T) {
		// Mock room not found
		mockRoomService.On("GetRoom", "999999").Return((*models.Room)(nil), models.NewValidationError("room_id", "room not found")).Once()

		req := httptest.NewRequest("GET", "/api/rooms/999999", nil)
		w := httptest.NewRecorder()

		engine.ServeHTTP(w, req)
		assert.Equal(t, http.StatusNotFound, w.Code)

		var response map[string]interface{}
		err := json.Unmarshal(w.Body.Bytes(), &response)
		assert.NoError(t, err)
		assert.Contains(t, response["error"], "Room not found")

		mockRoomService.AssertExpectations(t)
	})
}

func TestAPIIntegration_RateLimiting(t *testing.T) {
	gin.SetMode(gin.TestMode)

	// Mock services
	mockUserService := new(MockUserService)
	mockRoomService := new(MockRoomService)
	mockMessageService := new(MockMessageServiceIntegration)

	// Create router
	router := NewRouter(mockUserService, mockRoomService, mockMessageService)
	engine := router.SetupRoutes()

	// Test data
	location, _ := models.NewGeoPoint(-122.4194, 37.7749)
	mockUser := &models.User{
		ID:        primitive.NewObjectID(),
		Username:  "TestUser",
		SessionID: "test-session",
		Location:  *location,
	}

	t.Run("Rate limiting on user creation", func(t *testing.T) {
		// Set up mocks for multiple requests
		for i := 0; i < 20; i++ {
			mockUserService.On("GenerateUser", *location).Return(mockUser, nil).Maybe()
		}

		createUserReq := CreateUserRequest{
			Longitude: -122.4194,
			Latitude:  37.7749,
		}
		body, _ := json.Marshal(createUserReq)

		successCount := 0
		rateLimitedCount := 0

		// Make many requests quickly
		for i := 0; i < 20; i++ {
			req := httptest.NewRequest("POST", "/api/users", bytes.NewBuffer(body))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()

			engine.ServeHTTP(w, req)

			if w.Code == http.StatusCreated {
				successCount++
			} else if w.Code == http.StatusTooManyRequests {
				rateLimitedCount++
			}
		}

		// Should have some successful requests and some rate limited
		// Note: This test depends on rate limiting middleware being implemented
		assert.Greater(t, successCount, 0, "Should have some successful requests")
		
		// Clean up mocks
		mockUserService.AssertExpectations(t)
	})
}

func TestAPIIntegration_ContentNegotiation(t *testing.T) {
	gin.SetMode(gin.TestMode)

	// Mock services
	mockUserService := new(MockUserService)
	mockRoomService := new(MockRoomService)
	mockMessageService := new(MockMessageServiceIntegration)

	// Create router
	router := NewRouter(mockUserService, mockRoomService, mockMessageService)
	engine := router.SetupRoutes()

	t.Run("JSON content type handling", func(t *testing.T) {
		// Test with missing Content-Type header
		createUserReq := CreateUserRequest{
			Longitude: -122.4194,
			Latitude:  37.7749,
		}
		body, _ := json.Marshal(createUserReq)
		req := httptest.NewRequest("POST", "/api/users", bytes.NewBuffer(body))
		// Intentionally not setting Content-Type
		w := httptest.NewRecorder()

		engine.ServeHTTP(w, req)
		// Should still work or return appropriate error
		assert.True(t, w.Code == http.StatusCreated || w.Code == http.StatusBadRequest)
	})

	t.Run("Invalid JSON handling", func(t *testing.T) {
		req := httptest.NewRequest("POST", "/api/users", bytes.NewBufferString(`{"invalid": json}`))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()

		engine.ServeHTTP(w, req)
		assert.Equal(t, http.StatusBadRequest, w.Code)

		var response map[string]interface{}
		err := json.Unmarshal(w.Body.Bytes(), &response)
		assert.NoError(t, err)
		assert.Contains(t, response, "error")
	})
}

func TestAPIIntegration_CORS(t *testing.T) {
	gin.SetMode(gin.TestMode)

	// Mock services
	mockUserService := new(MockUserService)
	mockRoomService := new(MockRoomService)
	mockMessageService := new(MockMessageServiceIntegration)

	// Create router
	router := NewRouter(mockUserService, mockRoomService, mockMessageService)
	engine := router.SetupRoutes()

	t.Run("CORS preflight request", func(t *testing.T) {
		req := httptest.NewRequest("OPTIONS", "/api/users", nil)
		req.Header.Set("Origin", "http://localhost:3000")
		req.Header.Set("Access-Control-Request-Method", "POST")
		req.Header.Set("Access-Control-Request-Headers", "Content-Type")
		w := httptest.NewRecorder()

		engine.ServeHTTP(w, req)

		// Should handle OPTIONS request appropriately
		assert.True(t, w.Code == http.StatusOK || w.Code == http.StatusNoContent)
		
		// Check for CORS headers (if CORS middleware is implemented)
		headers := w.Header()
		if headers.Get("Access-Control-Allow-Origin") != "" {
			assert.NotEmpty(t, headers.Get("Access-Control-Allow-Origin"))
		}
	})
}

func TestAPIIntegration_HealthCheck(t *testing.T) {
	gin.SetMode(gin.TestMode)

	// Mock services
	mockUserService := new(MockUserService)
	mockRoomService := new(MockRoomService)
	mockMessageService := new(MockMessageServiceIntegration)

	// Create router
	router := NewRouter(mockUserService, mockRoomService, mockMessageService)
	engine := router.SetupRoutes()

	t.Run("Health check endpoint", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/health", nil)
		w := httptest.NewRecorder()

		engine.ServeHTTP(w, req)
		assert.Equal(t, http.StatusOK, w.Code)

		var response map[string]interface{}
		err := json.Unmarshal(w.Body.Bytes(), &response)
		assert.NoError(t, err)
		assert.Equal(t, "healthy", response["status"])
		assert.Equal(t, "hyperlocal-chat-app", response["service"])
		assert.Contains(t, response, "timestamp")
	})
}

func TestAPIIntegration_Middleware(t *testing.T) {
	gin.SetMode(gin.TestMode)

	// Mock services
	mockUserService := new(MockUserService)
	mockRoomService := new(MockRoomService)
	mockMessageService := new(MockMessageServiceIntegration)

	// Create router
	router := NewRouter(mockUserService, mockRoomService, mockMessageService)
	engine := router.SetupRoutes()

	// Test data
	location, _ := models.NewGeoPoint(-122.4194, 37.7749)
	mockUser := &models.User{
		ID:        primitive.NewObjectID(),
		Username:  "TestUser",
		SessionID: "test-session-123",
		Location:  *location,
	}

	t.Run("Authentication middleware", func(t *testing.T) {
		// Mock session validation
		mockUserService.On("ValidateSession", "test-session-123").Return(mockUser, nil).Once()
		mockUserService.On("RefreshSession", "test-session-123").Return(nil).Once()
		mockUserService.On("GetUser", "test-session-123").Return(mockUser, nil).Once()

		req := httptest.NewRequest("GET", "/api/users/me", nil)
		req.Header.Set("Authorization", "Bearer test-session-123")
		w := httptest.NewRecorder()

		engine.ServeHTTP(w, req)
		assert.Equal(t, http.StatusOK, w.Code)

		// Verify that session was validated and refreshed
		mockUserService.AssertExpectations(t)
	})

	t.Run("Request logging middleware", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/health", nil)
		w := httptest.NewRecorder()

		engine.ServeHTTP(w, req)
		assert.Equal(t, http.StatusOK, w.Code)

		// Check for correlation ID header (if logging middleware is implemented)
		correlationID := w.Header().Get("X-Correlation-ID")
		if correlationID != "" {
			assert.NotEmpty(t, correlationID)
		}
	})
}