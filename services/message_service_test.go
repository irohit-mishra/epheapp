package services

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"hyperlocal-chat-app/models"
)

// MockMessageRepository is a mock implementation of MessageRepository
type MockMessageRepository struct {
	mock.Mock
}

func (m *MockMessageRepository) SaveMessage(ctx context.Context, message *models.Message) error {
	args := m.Called(ctx, message)
	return args.Error(0)
}

func (m *MockMessageRepository) GetMessagesByRoom(ctx context.Context, roomID string, limit int) ([]*models.Message, error) {
	args := m.Called(ctx, roomID, limit)
	return args.Get(0).([]*models.Message), args.Error(1)
}

func (m *MockMessageRepository) GetRecentMessagesByRoom(ctx context.Context, roomID string, since time.Time, limit int) ([]*models.Message, error) {
	args := m.Called(ctx, roomID, since, limit)
	return args.Get(0).([]*models.Message), args.Error(1)
}

func (m *MockMessageRepository) GetMessageByID(ctx context.Context, messageID primitive.ObjectID) (*models.Message, error) {
	args := m.Called(ctx, messageID)
	return args.Get(0).(*models.Message), args.Error(1)
}

func (m *MockMessageRepository) DeleteMessagesByRoom(ctx context.Context, roomID string) error {
	args := m.Called(ctx, roomID)
	return args.Error(0)
}

func (m *MockMessageRepository) DeleteExpiredMessages(ctx context.Context, olderThan time.Time) (int64, error) {
	args := m.Called(ctx, olderThan)
	return args.Get(0).(int64), args.Error(1)
}

func (m *MockMessageRepository) GetMessageCount(ctx context.Context, roomID string) (int64, error) {
	args := m.Called(ctx, roomID)
	return args.Get(0).(int64), args.Error(1)
}

func (m *MockMessageRepository) GetMessagesByUser(ctx context.Context, roomID, userID string, limit int) ([]*models.Message, error) {
	args := m.Called(ctx, roomID, userID, limit)
	return args.Get(0).([]*models.Message), args.Error(1)
}

func (m *MockMessageRepository) UpdateMessage(ctx context.Context, messageID primitive.ObjectID, updates interface{}) error {
	args := m.Called(ctx, messageID, updates)
	return args.Error(0)
}

func (m *MockMessageRepository) GetLatestMessageInRoom(ctx context.Context, roomID string) (*models.Message, error) {
	args := m.Called(ctx, roomID)
	return args.Get(0).(*models.Message), args.Error(1)
}

// MockRoomService is a mock implementation of RoomServiceInterface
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

func TestMessageService(t *testing.T) {
	ctx := context.Background()

	// Create test data
	testRoom := &models.Room{
		ID:        primitive.NewObjectID(),
		RoomID:    "123456",
		Name:      "Test Room",
		Mode:      models.Interactive,
		IsActive:  true,
		ExpiresAt: time.Now().Add(1 * time.Hour),
		Location: models.GeoPoint{
			Type:        "Point",
			Coordinates: [2]float64{-122.4194, 37.7749}, // San Francisco
		},
		Radius: 1000,
	}

	testUser := &models.User{
		ID:        primitive.NewObjectID(),
		Username:  "testuser",
		SessionID: "session123",
		Location: models.GeoPoint{
			Type:        "Point",
			Coordinates: [2]float64{-122.4194, 37.7749}, // Same location as room
		},
	}

	t.Run("SaveMessage_Success", func(t *testing.T) {
		mockRepo := &MockMessageRepository{}
		mockRoomService := &MockRoomService{}
		mockUserService := &MockUserService{}

		service := NewMessageService(mockRepo, mockRoomService, mockUserService)

		// Setup mocks
		mockRoomService.On("GetRoom", "123456").Return(testRoom, nil)
		mockRepo.On("SaveMessage", ctx, mock.AnythingOfType("*models.Message")).Return(nil)

		// Test
		message, err := service.SaveMessage(ctx, "123456", testUser.ID.Hex(), testUser.Username, "Hello, world!")

		// Assertions
		assert.NoError(t, err)
		assert.NotNil(t, message)
		assert.Equal(t, "Hello, world!", message.Content)
		assert.Equal(t, testUser.Username, message.Username)

		mockRepo.AssertExpectations(t)
		mockRoomService.AssertExpectations(t)
	})

	t.Run("SaveMessage_RoomNotFound", func(t *testing.T) {
		mockRepo := &MockMessageRepository{}
		mockRoomService := &MockRoomService{}
		mockUserService := &MockUserService{}

		service := NewMessageService(mockRepo, mockRoomService, mockUserService)

		// Setup mocks
		mockRoomService.On("GetRoom", "nonexistent").Return((*models.Room)(nil), nil)

		// Test
		message, err := service.SaveMessage(ctx, "nonexistent", testUser.ID.Hex(), testUser.Username, "Hello, world!")

		// Assertions
		assert.Error(t, err)
		assert.Nil(t, message)
		assert.Contains(t, err.Error(), "Room not found")

		mockRoomService.AssertExpectations(t)
	})

	t.Run("SaveMessage_ReadOnlyRoom", func(t *testing.T) {
		mockRepo := &MockMessageRepository{}
		mockRoomService := &MockRoomService{}
		mockUserService := &MockUserService{}

		service := NewMessageService(mockRepo, mockRoomService, mockUserService)

		readOnlyRoom := *testRoom
		readOnlyRoom.Mode = models.ReadOnly

		// Setup mocks
		mockRoomService.On("GetRoom", "123456").Return(&readOnlyRoom, nil)

		// Test
		message, err := service.SaveMessage(ctx, "123456", testUser.ID.Hex(), testUser.Username, "Hello, world!")

		// Assertions
		assert.Error(t, err)
		assert.Nil(t, message)
		assert.Contains(t, err.Error(), "read-only")

		mockRoomService.AssertExpectations(t)
	})

	t.Run("SaveMessage_ExpiredRoom", func(t *testing.T) {
		mockRepo := &MockMessageRepository{}
		mockRoomService := &MockRoomService{}
		mockUserService := &MockUserService{}

		service := NewMessageService(mockRepo, mockRoomService, mockUserService)

		expiredRoom := *testRoom
		expiredRoom.ExpiresAt = time.Now().Add(-1 * time.Hour)

		// Setup mocks
		mockRoomService.On("GetRoom", "123456").Return(&expiredRoom, nil)

		// Test
		message, err := service.SaveMessage(ctx, "123456", testUser.ID.Hex(), testUser.Username, "Hello, world!")

		// Assertions
		assert.Error(t, err)
		assert.Nil(t, message)
		assert.Contains(t, err.Error(), "expired")

		mockRoomService.AssertExpectations(t)
	})

	t.Run("GetRoomMessages_Success", func(t *testing.T) {
		mockRepo := &MockMessageRepository{}
		mockRoomService := &MockRoomService{}
		mockUserService := &MockUserService{}

		service := NewMessageService(mockRepo, mockRoomService, mockUserService)

		expectedMessages := []*models.Message{
			{
				ID:       primitive.NewObjectID(),
				RoomID:   "123456",
				UserID:   testUser.ID.Hex(),
				Username: testUser.Username,
				Content:  "Test message",
			},
		}

		// Setup mocks
		mockRoomService.On("GetRoom", "123456").Return(testRoom, nil)
		mockRepo.On("GetMessagesByRoom", ctx, "123456", 50).Return(expectedMessages, nil)

		// Test
		messages, err := service.GetRoomMessages(ctx, "123456", 50)

		// Assertions
		assert.NoError(t, err)
		assert.Len(t, messages, 1)
		assert.Equal(t, "Test message", messages[0].Content)

		mockRepo.AssertExpectations(t)
		mockRoomService.AssertExpectations(t)
	})

	t.Run("GetMessageHistory_Success", func(t *testing.T) {
		mockRepo := &MockMessageRepository{}
		mockRoomService := &MockRoomService{}
		mockUserService := &MockUserService{}

		service := NewMessageService(mockRepo, mockRoomService, mockUserService)

		expectedMessages := []*models.Message{
			{
				ID:       primitive.NewObjectID(),
				RoomID:   "123456",
				UserID:   testUser.ID.Hex(),
				Username: testUser.Username,
				Content:  "History message",
			},
		}

		// Setup mocks
		mockUserService.On("ValidateSession", "session123").Return(testUser, nil)
		mockRoomService.On("GetRoom", "123456").Return(testRoom, nil)
		mockRepo.On("GetMessagesByRoom", ctx, "123456", 50).Return(expectedMessages, nil)

		// Test
		messages, err := service.GetMessageHistory(ctx, "123456", "session123", 50)

		// Assertions
		assert.NoError(t, err)
		assert.Len(t, messages, 1)
		assert.Equal(t, "History message", messages[0].Content)

		mockRepo.AssertExpectations(t)
		mockRoomService.AssertExpectations(t)
		mockUserService.AssertExpectations(t)
	})

	t.Run("ValidateMessagePermissions_Success", func(t *testing.T) {
		mockRepo := &MockMessageRepository{}
		mockRoomService := &MockRoomService{}
		mockUserService := &MockUserService{}

		service := NewMessageService(mockRepo, mockRoomService, mockUserService)

		// Setup mocks
		mockUserService.On("ValidateSession", "session123").Return(testUser, nil)
		mockRoomService.On("GetRoom", "123456").Return(testRoom, nil)

		// Test
		err := service.ValidateMessagePermissions(ctx, "123456", "session123")

		// Assertions
		assert.NoError(t, err)

		mockRoomService.AssertExpectations(t)
		mockUserService.AssertExpectations(t)
	})

	t.Run("ValidateMessagePermissions_OutsideRadius", func(t *testing.T) {
		mockRepo := &MockMessageRepository{}
		mockRoomService := &MockRoomService{}
		mockUserService := &MockUserService{}

		service := NewMessageService(mockRepo, mockRoomService, mockUserService)

		// User far from room
		farUser := *testUser
		farUser.Location = models.GeoPoint{
			Type:        "Point",
			Coordinates: [2]float64{-74.0060, 40.7128}, // New York (far from SF)
		}

		// Setup mocks
		mockUserService.On("ValidateSession", "session123").Return(&farUser, nil)
		mockRoomService.On("GetRoom", "123456").Return(testRoom, nil)

		// Test
		err := service.ValidateMessagePermissions(ctx, "123456", "session123")

		// Assertions
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "outside room radius")

		mockRoomService.AssertExpectations(t)
		mockUserService.AssertExpectations(t)
	})

	t.Run("DeleteRoomMessages_Success", func(t *testing.T) {
		mockRepo := &MockMessageRepository{}
		mockRoomService := &MockRoomService{}
		mockUserService := &MockUserService{}

		service := NewMessageService(mockRepo, mockRoomService, mockUserService)

		// Setup mocks
		mockRoomService.On("GetRoom", "123456").Return(testRoom, nil)
		mockRepo.On("DeleteMessagesByRoom", ctx, "123456").Return(nil)

		// Test
		err := service.DeleteRoomMessages(ctx, "123456")

		// Assertions
		assert.NoError(t, err)

		mockRepo.AssertExpectations(t)
		mockRoomService.AssertExpectations(t)
	})

	t.Run("CleanupExpiredMessages_Success", func(t *testing.T) {
		mockRepo := &MockMessageRepository{}
		mockRoomService := &MockRoomService{}
		mockUserService := &MockUserService{}

		service := NewMessageService(mockRepo, mockRoomService, mockUserService)

		// Setup mocks
		mockRepo.On("DeleteExpiredMessages", ctx, mock.AnythingOfType("time.Time")).Return(int64(5), nil)

		// Test
		deletedCount, err := service.CleanupExpiredMessages(ctx)

		// Assertions
		assert.NoError(t, err)
		assert.Equal(t, int64(5), deletedCount)

		mockRepo.AssertExpectations(t)
	})

	t.Run("GetRecentMessages_Success", func(t *testing.T) {
		mockRepo := &MockMessageRepository{}
		mockRoomService := &MockRoomService{}
		mockUserService := &MockUserService{}

		service := NewMessageService(mockRepo, mockRoomService, mockUserService)

		since := time.Now().Add(-1 * time.Hour)
		expectedMessages := []*models.Message{
			{
				ID:        primitive.NewObjectID(),
				RoomID:    "123456",
				UserID:    testUser.ID.Hex(),
				Username:  testUser.Username,
				Content:   "Recent message",
				Timestamp: time.Now(),
			},
		}

		// Setup mocks
		mockRoomService.On("GetRoom", "123456").Return(testRoom, nil)
		mockRepo.On("GetRecentMessagesByRoom", ctx, "123456", since, 50).Return(expectedMessages, nil)

		// Test
		messages, err := service.GetRecentMessages(ctx, "123456", since, 50)

		// Assertions
		assert.NoError(t, err)
		assert.Len(t, messages, 1)
		assert.Equal(t, "Recent message", messages[0].Content)

		mockRepo.AssertExpectations(t)
		mockRoomService.AssertExpectations(t)
	})
}