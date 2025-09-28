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

// MockUserService is a mock implementation of UserService
type MockUserService struct {
	mock.Mock
}

func (m *MockUserService) GenerateUser(location models.GeoPoint) (*models.User, error) {
	args := m.Called(location)
	return args.Get(0).(*models.User), args.Error(1)
}

func (m *MockUserService) UpdateLocation(sessionID string, location models.GeoPoint) error {
	args := m.Called(sessionID, location)
	return args.Error(0)
}

func (m *MockUserService) GetUser(sessionID string) (*models.User, error) {
	args := m.Called(sessionID)
	return args.Get(0).(*models.User), args.Error(1)
}

func (m *MockUserService) ValidateSession(sessionID string) (*models.User, error) {
	args := m.Called(sessionID)
	return args.Get(0).(*models.User), args.Error(1)
}

func (m *MockUserService) RefreshSession(sessionID string) error {
	args := m.Called(sessionID)
	return args.Error(0)
}

func TestUserHandler_CreateUser(t *testing.T) {
	gin.SetMode(gin.TestMode)

	tests := []struct {
		name           string
		requestBody    CreateUserRequest
		mockUser       *models.User
		mockError      error
		expectedStatus int
		expectedError  string
	}{
		{
			name: "successful user creation",
			requestBody: CreateUserRequest{
				Longitude: -122.4194,
				Latitude:  37.7749,
			},
			mockUser: &models.User{
				ID:        primitive.NewObjectID(),
				Username:  "TestUser123",
				SessionID: "test-session-id",
				Location: models.GeoPoint{
					Type:        "Point",
					Coordinates: [2]float64{-122.4194, 37.7749},
				},
				CreatedAt:  time.Now(),
				LastActive: time.Now(),
			},
			mockError:      nil,
			expectedStatus: http.StatusCreated,
		},
		{
			name: "invalid coordinates - longitude out of range",
			requestBody: CreateUserRequest{
				Longitude: 200.0,
				Latitude:  37.7749,
			},
			expectedStatus: http.StatusBadRequest,
			expectedError:  "Invalid coordinates",
		},
		{
			name: "invalid coordinates - latitude out of range",
			requestBody: CreateUserRequest{
				Longitude: -122.4194,
				Latitude:  100.0,
			},
			expectedStatus: http.StatusBadRequest,
			expectedError:  "Invalid coordinates",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockService := new(MockUserService)
			handler := NewUserHandler(mockService)

			// Set up mock expectations if we expect a successful call
			if tt.mockUser != nil {
				location, _ := models.NewGeoPoint(tt.requestBody.Longitude, tt.requestBody.Latitude)
				mockService.On("GenerateUser", *location).Return(tt.mockUser, tt.mockError)
			}

			// Create request
			body, _ := json.Marshal(tt.requestBody)
			req, _ := http.NewRequest("POST", "/api/users", bytes.NewBuffer(body))
			req.Header.Set("Content-Type", "application/json")

			// Create response recorder
			w := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(w)
			c.Request = req

			// Call handler
			handler.CreateUser(c)

			// Assert response
			assert.Equal(t, tt.expectedStatus, w.Code)

			if tt.expectedError != "" {
				var response map[string]interface{}
				err := json.Unmarshal(w.Body.Bytes(), &response)
				assert.NoError(t, err)
				assert.Contains(t, response["error"], tt.expectedError)
			} else if tt.mockUser != nil {
				var response UserResponse
				err := json.Unmarshal(w.Body.Bytes(), &response)
				assert.NoError(t, err)
				assert.Equal(t, tt.mockUser.Username, response.Username)
				assert.Equal(t, tt.mockUser.SessionID, response.SessionID)
			}

			mockService.AssertExpectations(t)
		})
	}
}

func TestUserHandler_UpdateLocation(t *testing.T) {
	gin.SetMode(gin.TestMode)

	tests := []struct {
		name           string
		sessionID      string
		requestBody    UpdateLocationRequest
		mockError      error
		expectedStatus int
		expectedError  string
	}{
		{
			name:      "successful location update",
			sessionID: "valid-session-id",
			requestBody: UpdateLocationRequest{
				Longitude: -122.4194,
				Latitude:  37.7749,
			},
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
			sessionID: "valid-session-id",
			requestBody: UpdateLocationRequest{
				Longitude: 200.0,
				Latitude:  37.7749,
			},
			expectedStatus: http.StatusBadRequest,
			expectedError:  "Invalid coordinates",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockService := new(MockUserService)
			handler := NewUserHandler(mockService)

			// Set up mock expectations if we expect a successful call
			if tt.sessionID != "" && tt.requestBody.Longitude >= -180 && tt.requestBody.Longitude <= 180 {
				location, _ := models.NewGeoPoint(tt.requestBody.Longitude, tt.requestBody.Latitude)
				mockService.On("UpdateLocation", tt.sessionID, *location).Return(tt.mockError)
			}

			// Create request
			body, _ := json.Marshal(tt.requestBody)
			req, _ := http.NewRequest("PUT", "/api/users/location", bytes.NewBuffer(body))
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
			handler.UpdateLocation(c)

			// Assert response
			assert.Equal(t, tt.expectedStatus, w.Code)

			if tt.expectedError != "" {
				var response map[string]interface{}
				err := json.Unmarshal(w.Body.Bytes(), &response)
				assert.NoError(t, err)
				assert.Contains(t, response["error"], tt.expectedError)
			}

			mockService.AssertExpectations(t)
		})
	}
}

func TestUserHandler_GetMe(t *testing.T) {
	gin.SetMode(gin.TestMode)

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

	tests := []struct {
		name           string
		sessionID      string
		mockUser       *models.User
		mockError      error
		expectedStatus int
		expectedError  string
	}{
		{
			name:           "successful user retrieval",
			sessionID:      "valid-session-id",
			mockUser:       mockUser,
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
			name:           "user not found",
			sessionID:      "invalid-session-id",
			mockUser:       nil,
			mockError:      assert.AnError,
			expectedStatus: http.StatusNotFound,
			expectedError:  "User not found",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockService := new(MockUserService)
			handler := NewUserHandler(mockService)

			// Set up mock expectations if we expect a service call
			if tt.sessionID != "" {
				mockService.On("GetUser", tt.sessionID).Return(tt.mockUser, tt.mockError)
			}

			// Create request
			req, _ := http.NewRequest("GET", "/api/users/me", nil)

			// Create response recorder
			w := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(w)
			c.Request = req

			// Set session ID in context if provided
			if tt.sessionID != "" {
				c.Set("session_id", tt.sessionID)
			}

			// Call handler
			handler.GetMe(c)

			// Assert response
			assert.Equal(t, tt.expectedStatus, w.Code)

			if tt.expectedError != "" {
				var response map[string]interface{}
				err := json.Unmarshal(w.Body.Bytes(), &response)
				assert.NoError(t, err)
				assert.Contains(t, response["error"], tt.expectedError)
			} else if tt.mockUser != nil {
				var response UserResponse
				err := json.Unmarshal(w.Body.Bytes(), &response)
				assert.NoError(t, err)
				assert.Equal(t, tt.mockUser.Username, response.Username)
				assert.Equal(t, tt.mockUser.SessionID, response.SessionID)
			}

			mockService.AssertExpectations(t)
		})
	}
}