package handlers

import (
	"bytes"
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

// MockRoomService is a mock implementation of RoomService
type MockRoomService struct {
	mock.Mock
}

func (m *MockRoomService) CreateRoom(req models.CreateRoomRequest, creatorSessionID string) (*models.Room, error) {
	args := m.Called(req, creatorSessionID)
	return args.Get(0).(*models.Room), args.Error(1)
}

func (m *MockRoomService) JoinRoom(roomID, userSessionID string, userLocation models.GeoPoint) (*models.Room, error) {
	args := m.Called(roomID, userSessionID, userLocation)
	return args.Get(0).(*models.Room), args.Error(1)
}

func (m *MockRoomService) LeaveRoom(roomID, userSessionID string) error {
	args := m.Called(roomID, userSessionID)
	return args.Error(0)
}

func (m *MockRoomService) GetRoom(roomID string) (*models.Room, error) {
	args := m.Called(roomID)
	return args.Get(0).(*models.Room), args.Error(1)
}

func (m *MockRoomService) GetNearbyRooms(location models.GeoPoint, radiusMeters int) ([]*models.Room, error) {
	args := m.Called(location, radiusMeters)
	return args.Get(0).([]*models.Room), args.Error(1)
}

func (m *MockRoomService) GetRecentRooms(userSessionID string) ([]*models.Room, error) {
	args := m.Called(userSessionID)
	return args.Get(0).([]*models.Room), args.Error(1)
}

func (m *MockRoomService) ExpireRoom(roomID string) error {
	args := m.Called(roomID)
	return args.Error(0)
}

func (m *MockRoomService) GetExpiredRooms() ([]*models.Room, error) {
	args := m.Called()
	return args.Get(0).([]*models.Room), args.Error(1)
}

func (m *MockRoomService) ProcessExpiredRooms() error {
	args := m.Called()
	return args.Error(0)
}

func TestRoomHandler_CreateRoom(t *testing.T) {
	gin.SetMode(gin.TestMode)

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

	tests := []struct {
		name           string
		sessionID      string
		requestBody    CreateRoomAPIRequest
		mockRoom       *models.Room
		mockError      error
		expectedStatus int
		expectedError  string
	}{
		{
			name:      "successful room creation",
			sessionID: "test-session-id",
			requestBody: CreateRoomAPIRequest{
				Name:        "Test Room",
				Description: "A test room",
				Longitude:   -122.4194,
				Latitude:    37.7749,
				Radius:      100,
				Duration:    2,
				Mode:        "interactive",
			},
			mockRoom:       mockRoom,
			mockError:      nil,
			expectedStatus: http.StatusCreated,
		},
		{
			name:           "missing session ID",
			sessionID:      "",
			expectedStatus: http.StatusUnauthorized,
			expectedError:  "Session ID required",
		},
		{
			name:      "invalid coordinates",
			sessionID: "test-session-id",
			requestBody: CreateRoomAPIRequest{
				Name:      "Test Room",
				Longitude: 200.0,
				Latitude:  37.7749,
				Radius:    100,
				Duration:  2,
				Mode:      "interactive",
			},
			expectedStatus: http.StatusBadRequest,
			expectedError:  "Invalid coordinates",
		},
		{
			name:      "invalid room mode",
			sessionID: "test-session-id",
			requestBody: CreateRoomAPIRequest{
				Name:      "Test Room",
				Longitude: -122.4194,
				Latitude:  37.7749,
				Radius:    100,
				Duration:  2,
				Mode:      "invalid_mode",
			},
			expectedStatus: http.StatusBadRequest,
			expectedError:  "Invalid room mode",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockService := new(MockRoomService)
			handler := NewRoomHandler(mockService)

			// Set up mock expectations if we expect a successful call
			if tt.mockRoom != nil && tt.sessionID != "" {
				location, _ := models.NewGeoPoint(tt.requestBody.Longitude, tt.requestBody.Latitude)
				createReq := models.CreateRoomRequest{
					Name:        tt.requestBody.Name,
					Description: tt.requestBody.Description,
					Location:    *location,
					Radius:      tt.requestBody.Radius,
					Duration:    tt.requestBody.Duration,
					Mode:        models.RoomMode(tt.requestBody.Mode),
				}
				mockService.On("CreateRoom", createReq, tt.sessionID).Return(tt.mockRoom, tt.mockError)
			}

			// Create request
			body, _ := json.Marshal(tt.requestBody)
			req, _ := http.NewRequest("POST", "/api/rooms", bytes.NewBuffer(body))
			req.Header.Set("Content-Type", "application/json")

			// Create response recorder
			w := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(w)
			c.Request = req

			// Set session ID in context if provided
			if tt.sessionID != "" {
				c.Set("session_id", tt.sessionID)
			}

			// Call handler
			handler.CreateRoom(c)

			// Assert response
			assert.Equal(t, tt.expectedStatus, w.Code)

			if tt.expectedError != "" {
				var response map[string]interface{}
				err := json.Unmarshal(w.Body.Bytes(), &response)
				assert.NoError(t, err)
				assert.Contains(t, response["error"], tt.expectedError)
			} else if tt.mockRoom != nil {
				var response RoomResponse
				err := json.Unmarshal(w.Body.Bytes(), &response)
				assert.NoError(t, err)
				assert.Equal(t, tt.mockRoom.RoomID, response.RoomID)
				assert.Equal(t, tt.mockRoom.Name, response.Name)
			}

			mockService.AssertExpectations(t)
		})
	}
}

func TestRoomHandler_JoinRoom(t *testing.T) {
	gin.SetMode(gin.TestMode)

	mockRoom := &models.Room{
		ID:       primitive.NewObjectID(),
		RoomID:   "123456",
		Name:     "Test Room",
		CreatorID: "creator-session-id",
		Location: models.GeoPoint{
			Type:        "Point",
			Coordinates: [2]float64{-122.4194, 37.7749},
		},
		Radius:       100,
		Duration:     2,
		Mode:         models.Interactive,
		QRCode:       "test-qr-code",
		Participants: []string{"creator-session-id", "test-session-id"},
		CreatedAt:    time.Now(),
		ExpiresAt:    time.Now().Add(2 * time.Hour),
		IsActive:     true,
	}

	tests := []struct {
		name           string
		sessionID      string
		requestBody    JoinRoomRequest
		mockRoom       *models.Room
		mockError      error
		expectedStatus int
		expectedError  string
	}{
		{
			name:      "successful room join",
			sessionID: "test-session-id",
			requestBody: JoinRoomRequest{
				RoomID:    "123456",
				Longitude: -122.4194,
				Latitude:  37.7749,
			},
			mockRoom:       mockRoom,
			mockError:      nil,
			expectedStatus: http.StatusOK,
		},
		{
			name:           "missing session ID",
			sessionID:      "",
			expectedStatus: http.StatusUnauthorized,
			expectedError:  "Session ID required",
		},
		{
			name:      "invalid coordinates",
			sessionID: "test-session-id",
			requestBody: JoinRoomRequest{
				RoomID:    "123456",
				Longitude: 200.0,
				Latitude:  37.7749,
			},
			expectedStatus: http.StatusBadRequest,
			expectedError:  "Invalid coordinates",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockService := new(MockRoomService)
			handler := NewRoomHandler(mockService)

			// Set up mock expectations if we expect a successful call
			if tt.mockRoom != nil && tt.sessionID != "" && tt.requestBody.Longitude >= -180 && tt.requestBody.Longitude <= 180 {
				location, _ := models.NewGeoPoint(tt.requestBody.Longitude, tt.requestBody.Latitude)
				mockService.On("JoinRoom", tt.requestBody.RoomID, tt.sessionID, *location).Return(tt.mockRoom, tt.mockError)
			}

			// Create request
			body, _ := json.Marshal(tt.requestBody)
			req, _ := http.NewRequest("POST", "/api/rooms/join", bytes.NewBuffer(body))
			req.Header.Set("Content-Type", "application/json")

			// Create response recorder
			w := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(w)
			c.Request = req

			// Set session ID in context if provided
			if tt.sessionID != "" {
				c.Set("session_id", tt.sessionID)
			}

			// Call handler
			handler.JoinRoom(c)

			// Assert response
			assert.Equal(t, tt.expectedStatus, w.Code)

			if tt.expectedError != "" {
				var response map[string]interface{}
				err := json.Unmarshal(w.Body.Bytes(), &response)
				assert.NoError(t, err)
				assert.Contains(t, response["error"], tt.expectedError)
			} else if tt.mockRoom != nil {
				var response RoomResponse
				err := json.Unmarshal(w.Body.Bytes(), &response)
				assert.NoError(t, err)
				assert.Equal(t, tt.mockRoom.RoomID, response.RoomID)
				assert.Equal(t, len(tt.mockRoom.Participants), response.ParticipantCount)
			}

			mockService.AssertExpectations(t)
		})
	}
}

func TestRoomHandler_GetNearbyRooms(t *testing.T) {
	gin.SetMode(gin.TestMode)

	mockRooms := []*models.Room{
		{
			ID:       primitive.NewObjectID(),
			RoomID:   "123456",
			Name:     "Test Room 1",
			CreatorID: "creator1",
			Location: models.GeoPoint{
				Type:        "Point",
				Coordinates: [2]float64{-122.4194, 37.7749},
			},
			Radius:       100,
			Duration:     2,
			Mode:         models.Interactive,
			Participants: []string{"creator1"},
			CreatedAt:    time.Now(),
			ExpiresAt:    time.Now().Add(2 * time.Hour),
			IsActive:     true,
		},
	}

	tests := []struct {
		name           string
		queryParams    string
		mockRooms      []*models.Room
		mockError      error
		expectedStatus int
		expectedError  string
	}{
		{
			name:           "successful nearby rooms retrieval",
			queryParams:    "longitude=-122.4194&latitude=37.7749&radius=1000",
			mockRooms:      mockRooms,
			mockError:      nil,
			expectedStatus: http.StatusOK,
		},
		{
			name:           "missing longitude parameter",
			queryParams:    "latitude=37.7749&radius=1000",
			expectedStatus: http.StatusBadRequest,
			expectedError:  "Invalid query parameters",
		},
		{
			name:           "invalid coordinates",
			queryParams:    "longitude=200.0&latitude=37.7749&radius=1000",
			expectedStatus: http.StatusBadRequest,
			expectedError:  "Invalid coordinates",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockService := new(MockRoomService)
			handler := NewRoomHandler(mockService)

			// Set up mock expectations if we expect a successful call
			if tt.mockRooms != nil {
				location, _ := models.NewGeoPoint(-122.4194, 37.7749)
				mockService.On("GetNearbyRooms", *location, 1000).Return(tt.mockRooms, tt.mockError)
			}

			// Create request
			req, _ := http.NewRequest("GET", "/api/rooms/nearby?"+tt.queryParams, nil)

			// Create response recorder
			w := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(w)
			c.Request = req

			// Call handler
			handler.GetNearbyRooms(c)

			// Assert response
			assert.Equal(t, tt.expectedStatus, w.Code)

			if tt.expectedError != "" {
				var response map[string]interface{}
				err := json.Unmarshal(w.Body.Bytes(), &response)
				assert.NoError(t, err)
				assert.Contains(t, response["error"], tt.expectedError)
			} else if tt.mockRooms != nil {
				var response map[string]interface{}
				err := json.Unmarshal(w.Body.Bytes(), &response)
				assert.NoError(t, err)
				assert.Equal(t, len(tt.mockRooms), int(response["count"].(float64)))
			}

			mockService.AssertExpectations(t)
		})
	}
}

func TestRoomHandler_GetRecentRooms(t *testing.T) {
	gin.SetMode(gin.TestMode)

	mockRooms := []*models.Room{
		{
			ID:       primitive.NewObjectID(),
			RoomID:   "123456",
			Name:     "Recent Room",
			CreatorID: "creator1",
			Location: models.GeoPoint{
				Type:        "Point",
				Coordinates: [2]float64{-122.4194, 37.7749},
			},
			Radius:       100,
			Duration:     2,
			Mode:         models.Interactive,
			Participants: []string{"creator1", "test-session-id"},
			CreatedAt:    time.Now(),
			ExpiresAt:    time.Now().Add(2 * time.Hour),
			IsActive:     true,
		},
	}

	tests := []struct {
		name           string
		sessionID      string
		mockRooms      []*models.Room
		mockError      error
		expectedStatus int
		expectedError  string
	}{
		{
			name:           "successful recent rooms retrieval",
			sessionID:      "test-session-id",
			mockRooms:      mockRooms,
			mockError:      nil,
			expectedStatus: http.StatusOK,
		},
		{
			name:           "missing session ID",
			sessionID:      "",
			expectedStatus: http.StatusUnauthorized,
			expectedError:  "Session ID required",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockService := new(MockRoomService)
			handler := NewRoomHandler(mockService)

			// Set up mock expectations if we expect a service call
			if tt.sessionID != "" {
				mockService.On("GetRecentRooms", tt.sessionID).Return(tt.mockRooms, tt.mockError)
			}

			// Create request
			req, _ := http.NewRequest("GET", "/api/rooms/recent", nil)

			// Create response recorder
			w := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(w)
			c.Request = req

			// Set session ID in context if provided
			if tt.sessionID != "" {
				c.Set("session_id", tt.sessionID)
			}

			// Call handler
			handler.GetRecentRooms(c)

			// Assert response
			assert.Equal(t, tt.expectedStatus, w.Code)

			if tt.expectedError != "" {
				var response map[string]interface{}
				err := json.Unmarshal(w.Body.Bytes(), &response)
				assert.NoError(t, err)
				assert.Contains(t, response["error"], tt.expectedError)
			} else if tt.mockRooms != nil {
				var response map[string]interface{}
				err := json.Unmarshal(w.Body.Bytes(), &response)
				assert.NoError(t, err)
				assert.Equal(t, len(tt.mockRooms), int(response["count"].(float64)))
			}

			mockService.AssertExpectations(t)
		})
	}
}

func TestRoomHandler_GetRoom(t *testing.T) {
	gin.SetMode(gin.TestMode)

	mockRoom := &models.Room{
		ID:       primitive.NewObjectID(),
		RoomID:   "123456",
		Name:     "Test Room",
		CreatorID: "creator-session-id",
		Location: models.GeoPoint{
			Type:        "Point",
			Coordinates: [2]float64{-122.4194, 37.7749},
		},
		Radius:       100,
		Duration:     2,
		Mode:         models.Interactive,
		QRCode:       "test-qr-code",
		Participants: []string{"creator-session-id"},
		CreatedAt:    time.Now(),
		ExpiresAt:    time.Now().Add(2 * time.Hour),
		IsActive:     true,
	}

	tests := []struct {
		name           string
		roomID         string
		mockRoom       *models.Room
		mockError      error
		expectedStatus int
		expectedError  string
	}{
		{
			name:           "successful room retrieval",
			roomID:         "123456",
			mockRoom:       mockRoom,
			mockError:      nil,
			expectedStatus: http.StatusOK,
		},
		{
			name:           "empty room ID",
			roomID:         "",
			expectedStatus: http.StatusBadRequest,
			expectedError:  "Room ID required",
		},
		{
			name:           "room not found",
			roomID:         "999999",
			mockRoom:       nil,
			mockError:      models.NewValidationError("room_id", "room not found"),
			expectedStatus: http.StatusNotFound,
			expectedError:  "Room not found",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockService := new(MockRoomService)
			handler := NewRoomHandler(mockService)

			// Set up mock expectations if we expect a service call
			if tt.roomID != "" {
				mockService.On("GetRoom", tt.roomID).Return(tt.mockRoom, tt.mockError)
			}

			// Create request
			req, _ := http.NewRequest("GET", "/api/rooms/"+tt.roomID, nil)

			// Create response recorder
			w := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(w)
			c.Request = req
			c.Params = []gin.Param{{Key: "id", Value: tt.roomID}}

			// Call handler
			handler.GetRoom(c)

			// Assert response
			assert.Equal(t, tt.expectedStatus, w.Code)

			if tt.expectedError != "" {
				var response map[string]interface{}
				err := json.Unmarshal(w.Body.Bytes(), &response)
				assert.NoError(t, err)
				assert.Contains(t, response["error"], tt.expectedError)
			} else if tt.mockRoom != nil {
				var response RoomResponse
				err := json.Unmarshal(w.Body.Bytes(), &response)
				assert.NoError(t, err)
				assert.Equal(t, tt.mockRoom.RoomID, response.RoomID)
				assert.Equal(t, tt.mockRoom.Name, response.Name)
			}

			mockService.AssertExpectations(t)
		})
	}
}

func TestRoomHandler_LeaveRoom(t *testing.T) {
	gin.SetMode(gin.TestMode)

	tests := []struct {
		name           string
		sessionID      string
		roomID         string
		mockError      error
		expectedStatus int
		expectedError  string
	}{
		{
			name:           "successful room leave",
			sessionID:      "test-session-id",
			roomID:         "123456",
			mockError:      nil,
			expectedStatus: http.StatusOK,
		},
		{
			name:           "missing session ID",
			sessionID:      "",
			roomID:         "123456",
			expectedStatus: http.StatusUnauthorized,
			expectedError:  "Session ID required",
		},
		{
			name:           "empty room ID",
			sessionID:      "test-session-id",
			roomID:         "",
			expectedStatus: http.StatusBadRequest,
			expectedError:  "Room ID required",
		},
		{
			name:           "room not found",
			sessionID:      "test-session-id",
			roomID:         "999999",
			mockError:      models.NewValidationError("room_id", "room not found"),
			expectedStatus: http.StatusNotFound,
			expectedError:  "Room not found",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockService := new(MockRoomService)
			handler := NewRoomHandler(mockService)

			// Set up mock expectations if we expect a service call
			if tt.sessionID != "" && tt.roomID != "" {
				mockService.On("LeaveRoom", tt.roomID, tt.sessionID).Return(tt.mockError)
			}

			// Create request
			req, _ := http.NewRequest("DELETE", "/api/rooms/"+tt.roomID+"/leave", nil)

			// Create response recorder
			w := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(w)
			c.Request = req
			c.Params = []gin.Param{{Key: "id", Value: tt.roomID}}

			// Set session ID in context if provided
			if tt.sessionID != "" {
				c.Set("session_id", tt.sessionID)
			}

			// Call handler
			handler.LeaveRoom(c)

			// Assert response
			assert.Equal(t, tt.expectedStatus, w.Code)

			if tt.expectedError != "" {
				var response map[string]interface{}
				err := json.Unmarshal(w.Body.Bytes(), &response)
				assert.NoError(t, err)
				assert.Contains(t, response["error"], tt.expectedError)
			} else {
				var response map[string]interface{}
				err := json.Unmarshal(w.Body.Bytes(), &response)
				assert.NoError(t, err)
				assert.Contains(t, response["message"], "Successfully left room")
			}

			mockService.AssertExpectations(t)
		})
	}
}