package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"go.mongodb.org/mongo-driver/bson/primitive"

	"hyperlocal-chat-app/models"
)

// MockMessageService for integration tests (if not already defined)
type MockMessageServiceIntegration struct {
	mock.Mock
}

func (m *MockMessageServiceIntegration) SaveMessage(ctx context.Context, roomID, userID, username, content string) (*models.Message, error) {
	args := m.Called(ctx, roomID, userID, username, content)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.Message), args.Error(1)
}

func (m *MockMessageServiceIntegration) GetRoomMessages(ctx context.Context, roomID string, limit int) ([]*models.Message, error) {
	args := m.Called(ctx, roomID, limit)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*models.Message), args.Error(1)
}

func (m *MockMessageServiceIntegration) GetRecentMessages(ctx context.Context, roomID string, since time.Time, limit int) ([]*models.Message, error) {
	args := m.Called(ctx, roomID, since, limit)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*models.Message), args.Error(1)
}

func (m *MockMessageServiceIntegration) GetMessageHistory(ctx context.Context, roomID, userSessionID string, limit int) ([]*models.Message, error) {
	args := m.Called(ctx, roomID, userSessionID, limit)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*models.Message), args.Error(1)
}

func (m *MockMessageServiceIntegration) GetMessageHistoryForJoiner(ctx context.Context, roomID, userSessionID string, limit int) ([]*models.Message, error) {
	args := m.Called(ctx, roomID, userSessionID, limit)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*models.Message), args.Error(1)
}

func (m *MockMessageServiceIntegration) DeleteRoomMessages(ctx context.Context, roomID string) error {
	args := m.Called(ctx, roomID)
	return args.Error(0)
}

func (m *MockMessageServiceIntegration) CleanupExpiredMessages(ctx context.Context) (int64, error) {
	args := m.Called(ctx)
	return args.Get(0).(int64), args.Error(1)
}

func (m *MockMessageServiceIntegration) ValidateMessagePermissions(ctx context.Context, roomID, userSessionID string) error {
	args := m.Called(ctx, roomID, userSessionID)
	return args.Error(0)
}

// Integration tests for API endpoints
func TestAPIIntegration_UserAndRoomFlow(t *testing.T) {
	gin.SetMode(gin.TestMode)

	// Mock services
	mockUserService := new(MockUserService)
	mockRoomService := new(MockRoomService)
	mockMessageService := new(MockMessageServiceIntegration)

	// Create router
	router := NewRouter(mockUserService, mockRoomService, mockMessageService)
	engine := router.SetupRoutes()

	// Test data
	mockUser := &models.User{
		ID:        primitive.NewObjectID(),
		Username:  "TestUser123",
		SessionID: "test-session-id",
		Location: models.GeoPoint{
			Type:        "Point",
			Coordinates: [2]float64{-122.4194, 37.7749},
		},
		CreatedAt:  time.Now(),
		LastActive: time.Now(),
	}

	mockRoom := &models.Room{
		ID:       primitive.NewObjectID(),
		RoomID:   "123456",
		Name:     "Test Room",
		CreatorID: "test-session-id",
		Location: models.GeoPoint{
			Type:        "Point",
			Coordinates: [2]float64{-122.4194, 37.7749},
		},
		Radius:       100,
		Duration:     2,
		Mode:         models.Interactive,
		QRCode:       "test-qr-code",
		Participants: []string{"test-session-id"},
		CreatedAt:    time.Now(),
		ExpiresAt:    time.Now().Add(2 * time.Hour),
		IsActive:     true,
	}

	t.Run("Complete user and room workflow", func(t *testing.T) {
		// Step 1: Create user
		location, _ := models.NewGeoPoint(-122.4194, 37.7749)
		mockUserService.On("GenerateUser", *location).Return(mockUser, nil)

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

		// Step 2: Create room (with authentication)
		createRoomReq := models.CreateRoomRequest{
			Name:        "Test Room",
			Description: "A test room",
			Location:    *location,
			Radius:      100,
			Duration:    2,
			Mode:        models.Interactive,
		}
		mockRoomService.On("CreateRoom", createRoomReq, sessionID).Return(mockRoom, nil)

		createRoomAPIReq := CreateRoomAPIRequest{
			Name:        "Test Room",
			Description: "A test room",
			Longitude:   -122.4194,
			Latitude:    37.7749,
			Radius:      100,
			Duration:    2,
			Mode:        "interactive",
		}
		body, _ = json.Marshal(createRoomAPIReq)
		req = httptest.NewRequest("POST", "/api/rooms", bytes.NewBuffer(body))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+sessionID)
		w = httptest.NewRecorder()

		// Mock session validation
		mockUserService.On("ValidateSession", sessionID).Return(mockUser, nil)
		mockUserService.On("RefreshSession", sessionID).Return(nil)

		engine.ServeHTTP(w, req)
		assert.Equal(t, http.StatusCreated, w.Code)

		var roomResponse RoomResponse
		err = json.Unmarshal(w.Body.Bytes(), &roomResponse)
		assert.NoError(t, err)
		assert.Equal(t, mockRoom.RoomID, roomResponse.RoomID)
		assert.Equal(t, mockRoom.Name, roomResponse.Name)

		// Step 3: Get nearby rooms (public endpoint)
		mockRoomService.On("GetNearbyRooms", *location, 1000).Return([]*models.Room{mockRoom}, nil)

		req = httptest.NewRequest("GET", "/api/rooms/nearby?longitude=-122.4194&latitude=37.7749&radius=1000", nil)
		w = httptest.NewRecorder()

		engine.ServeHTTP(w, req)
		assert.Equal(t, http.StatusOK, w.Code)

		var nearbyResponse map[string]interface{}
		err = json.Unmarshal(w.Body.Bytes(), &nearbyResponse)
		assert.NoError(t, err)
		assert.Equal(t, 1, int(nearbyResponse["count"].(float64)))

		// Step 4: Get recent rooms (with authentication)
		mockRoomService.On("GetRecentRooms", sessionID).Return([]*models.Room{mockRoom}, nil)

		req = httptest.NewRequest("GET", "/api/rooms/recent", nil)
		req.Header.Set("Authorization", "Bearer "+sessionID)
		w = httptest.NewRecorder()

		engine.ServeHTTP(w, req)
		assert.Equal(t, http.StatusOK, w.Code)

		var recentResponse map[string]interface{}
		err = json.Unmarshal(w.Body.Bytes(), &recentResponse)
		assert.NoError(t, err)
		assert.Equal(t, 1, int(recentResponse["count"].(float64)))

		// Verify all expectations
		mockUserService.AssertExpectations(t)
		mockRoomService.AssertExpectations(t)
	})
}

func TestAPIIntegration_ErrorHandling(t *testing.T) {
	gin.SetMode(gin.TestMode)

	// Mock services
	mockUserService := new(MockUserService)
	mockRoomService := new(MockRoomService)
	mockMessageService := new(MockMessageServiceIntegration)

	// Create router
	router := NewRouter(mockUserService, mockRoomService, mockMessageService)
	engine := router.SetupRoutes()

	t.Run("Authentication errors", func(t *testing.T) {
		// Test protected endpoint without authentication
		req := httptest.NewRequest("GET", "/api/users/me", nil)
		w := httptest.NewRecorder()

		engine.ServeHTTP(w, req)
		assert.Equal(t, http.StatusUnauthorized, w.Code)

		var response map[string]interface{}
		err := json.Unmarshal(w.Body.Bytes(), &response)
		assert.NoError(t, err)
		assert.Contains(t, response["error"], "Session ID required")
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

	t.Run("Missing parameters", func(t *testing.T) {
		// Test missing query parameters
		req := httptest.NewRequest("GET", "/api/rooms/nearby", nil)
		w := httptest.NewRecorder()

		engine.ServeHTTP(w, req)
		assert.Equal(t, http.StatusBadRequest, w.Code)

		var response map[string]interface{}
		err := json.Unmarshal(w.Body.Bytes(), &response)
		assert.NoError(t, err)
		assert.Contains(t, response["error"], "Invalid query parameters")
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
	})
}