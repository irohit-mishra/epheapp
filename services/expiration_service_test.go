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

// MockRoomServiceForExpiration is a mock implementation of RoomServiceInterface for testing
type MockRoomServiceForExpiration struct {
	mock.Mock
}

func (m *MockRoomServiceForExpiration) CreateRoom(req models.CreateRoomRequest, creatorSessionID string) (*models.Room, error) {
	args := m.Called(req, creatorSessionID)
	return args.Get(0).(*models.Room), args.Error(1)
}

func (m *MockRoomServiceForExpiration) JoinRoom(roomID, userSessionID string, userLocation models.GeoPoint) (*models.Room, error) {
	args := m.Called(roomID, userSessionID, userLocation)
	return args.Get(0).(*models.Room), args.Error(1)
}

func (m *MockRoomServiceForExpiration) LeaveRoom(roomID, userSessionID string) error {
	args := m.Called(roomID, userSessionID)
	return args.Error(0)
}

func (m *MockRoomServiceForExpiration) GetRoom(roomID string) (*models.Room, error) {
	args := m.Called(roomID)
	return args.Get(0).(*models.Room), args.Error(1)
}

func (m *MockRoomServiceForExpiration) GetNearbyRooms(location models.GeoPoint, radiusMeters int) ([]*models.Room, error) {
	args := m.Called(location, radiusMeters)
	return args.Get(0).([]*models.Room), args.Error(1)
}

func (m *MockRoomServiceForExpiration) GetRecentRooms(userSessionID string) ([]*models.Room, error) {
	args := m.Called(userSessionID)
	return args.Get(0).([]*models.Room), args.Error(1)
}

func (m *MockRoomServiceForExpiration) ExpireRoom(roomID string) error {
	args := m.Called(roomID)
	return args.Error(0)
}

func (m *MockRoomServiceForExpiration) GetExpiredRooms() ([]*models.Room, error) {
	args := m.Called()
	return args.Get(0).([]*models.Room), args.Error(1)
}

func (m *MockRoomServiceForExpiration) ProcessExpiredRooms() error {
	args := m.Called()
	return args.Error(0)
}

// MockMessageServiceForExpiration is a mock implementation of MessageServiceInterface for testing
type MockMessageServiceForExpiration struct {
	mock.Mock
}

func (m *MockMessageServiceForExpiration) SaveMessage(ctx context.Context, roomID, userID, username, content string) (*models.Message, error) {
	args := m.Called(ctx, roomID, userID, username, content)
	return args.Get(0).(*models.Message), args.Error(1)
}

func (m *MockMessageServiceForExpiration) GetRoomMessages(ctx context.Context, roomID string, limit int) ([]*models.Message, error) {
	args := m.Called(ctx, roomID, limit)
	return args.Get(0).([]*models.Message), args.Error(1)
}

func (m *MockMessageServiceForExpiration) GetRecentMessages(ctx context.Context, roomID string, since time.Time, limit int) ([]*models.Message, error) {
	args := m.Called(ctx, roomID, since, limit)
	return args.Get(0).([]*models.Message), args.Error(1)
}

func (m *MockMessageServiceForExpiration) GetMessageHistory(ctx context.Context, roomID, userSessionID string, limit int) ([]*models.Message, error) {
	args := m.Called(ctx, roomID, userSessionID, limit)
	return args.Get(0).([]*models.Message), args.Error(1)
}

func (m *MockMessageServiceForExpiration) GetMessageHistoryForJoiner(ctx context.Context, roomID, userSessionID string, limit int) ([]*models.Message, error) {
	args := m.Called(ctx, roomID, userSessionID, limit)
	return args.Get(0).([]*models.Message), args.Error(1)
}

func (m *MockMessageServiceForExpiration) DeleteRoomMessages(ctx context.Context, roomID string) error {
	args := m.Called(ctx, roomID)
	return args.Error(0)
}

func (m *MockMessageServiceForExpiration) CleanupExpiredMessages(ctx context.Context) (int64, error) {
	args := m.Called(ctx)
	return args.Get(0).(int64), args.Error(1)
}

func (m *MockMessageServiceForExpiration) ValidateMessagePermissions(ctx context.Context, roomID, userSessionID string) error {
	args := m.Called(ctx, roomID, userSessionID)
	return args.Error(0)
}

// MockWebSocketHub is a mock implementation of WebSocketHubInterface for testing
type MockWebSocketHub struct {
	mock.Mock
}

func (m *MockWebSocketHub) NotifyRoomExpiration(roomID string) {
	m.Called(roomID)
}

func (m *MockWebSocketHub) DisconnectRoomClients(roomID string) {
	m.Called(roomID)
}

func (m *MockWebSocketHub) GetRoomClientCount(roomID string) int {
	args := m.Called(roomID)
	return args.Int(0)
}

func TestNewExpirationService(t *testing.T) {
	mockRoomService := &MockRoomServiceForExpiration{}
	mockMessageService := &MockMessageServiceForExpiration{}
	mockHub := &MockWebSocketHub{}
	config := DefaultExpirationConfig()

	service := NewExpirationService(mockRoomService, mockMessageService, mockHub, config)

	assert.NotNil(t, service)
	assert.Equal(t, config.CheckInterval, service.checkInterval)
	assert.Equal(t, config.CleanupDelay, service.cleanupDelay)
	assert.False(t, service.IsRunning())
}

func TestDefaultExpirationConfig(t *testing.T) {
	config := DefaultExpirationConfig()

	assert.Equal(t, 1*time.Minute, config.CheckInterval)
	assert.Equal(t, 5*time.Minute, config.CleanupDelay)
}

func TestExpirationService_StartStop(t *testing.T) {
	mockRoomService := &MockRoomServiceForExpiration{}
	mockMessageService := &MockMessageServiceForExpiration{}
	mockHub := &MockWebSocketHub{}
	config := ExpirationServiceConfig{
		CheckInterval: 100 * time.Millisecond,
		CleanupDelay:  100 * time.Millisecond,
	}

	service := NewExpirationService(mockRoomService, mockMessageService, mockHub, config)

	// Test starting the service
	assert.False(t, service.IsRunning())
	
	// Mock the GetExpiredRooms call that happens during startup
	mockRoomService.On("GetExpiredRooms").Return([]*models.Room{}, nil)
	
	err := service.Start()
	assert.NoError(t, err)
	assert.True(t, service.IsRunning())

	// Test starting already running service
	err = service.Start()
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "already running")

	// Test stopping the service
	err = service.Stop()
	assert.NoError(t, err)
	assert.False(t, service.IsRunning())

	// Test stopping already stopped service
	err = service.Stop()
	assert.NoError(t, err)

	mockRoomService.AssertExpectations(t)
}

func TestExpirationService_ProcessExpiredRooms(t *testing.T) {
	mockRoomService := &MockRoomServiceForExpiration{}
	mockMessageService := &MockMessageServiceForExpiration{}
	mockHub := &MockWebSocketHub{}
	config := DefaultExpirationConfig()

	service := NewExpirationService(mockRoomService, mockMessageService, mockHub, config)

	// Create test expired rooms
	expiredRoom1 := &models.Room{
		ID:        primitive.NewObjectID(),
		RoomID:    "123456",
		Name:      "Test Room 1",
		IsActive:  true,
		ExpiresAt: time.Now().Add(-1 * time.Hour),
	}

	expiredRoom2 := &models.Room{
		ID:        primitive.NewObjectID(),
		RoomID:    "789012",
		Name:      "Test Room 2",
		IsActive:  true,
		ExpiresAt: time.Now().Add(-2 * time.Hour),
	}

	expiredRooms := []*models.Room{expiredRoom1, expiredRoom2}

	// Set up mocks
	mockRoomService.On("GetExpiredRooms").Return(expiredRooms, nil)
	mockRoomService.On("ExpireRoom", "123456").Return(nil)
	mockRoomService.On("ExpireRoom", "789012").Return(nil)
	
	mockHub.On("GetRoomClientCount", "123456").Return(2)
	mockHub.On("GetRoomClientCount", "789012").Return(0)
	mockHub.On("NotifyRoomExpiration", "123456").Return()

	// Test processing expired rooms
	err := service.ProcessExpiredRoomsNow()
	assert.NoError(t, err)

	// Verify all mocks were called
	mockRoomService.AssertExpectations(t)
	mockHub.AssertExpectations(t)
}

func TestExpirationService_ProcessExpiredRoom_WithCleanup(t *testing.T) {
	mockRoomService := &MockRoomServiceForExpiration{}
	mockMessageService := &MockMessageServiceForExpiration{}
	mockHub := &MockWebSocketHub{}
	config := ExpirationServiceConfig{
		CheckInterval: 1 * time.Minute,
		CleanupDelay:  50 * time.Millisecond, // Short delay for testing
	}

	service := NewExpirationService(mockRoomService, mockMessageService, mockHub, config)

	// Create test expired room
	expiredRoom := &models.Room{
		ID:        primitive.NewObjectID(),
		RoomID:    "123456",
		Name:      "Test Room",
		IsActive:  true,
		ExpiresAt: time.Now().Add(-1 * time.Hour),
	}

	// Set up mocks
	mockRoomService.On("GetExpiredRooms").Return([]*models.Room{expiredRoom}, nil)
	mockRoomService.On("ExpireRoom", "123456").Return(nil)
	
	mockHub.On("GetRoomClientCount", "123456").Return(1)
	mockHub.On("NotifyRoomExpiration", "123456").Return()
	mockHub.On("DisconnectRoomClients", "123456").Return()
	
	mockMessageService.On("DeleteRoomMessages", mock.Anything, "123456").Return(nil)

	// Process expired rooms
	err := service.ProcessExpiredRoomsNow()
	assert.NoError(t, err)

	// Wait for cleanup to complete
	time.Sleep(100 * time.Millisecond)

	// Verify all mocks were called
	mockRoomService.AssertExpectations(t)
	mockHub.AssertExpectations(t)
	mockMessageService.AssertExpectations(t)
}

func TestExpirationService_GetStats(t *testing.T) {
	mockRoomService := &MockRoomServiceForExpiration{}
	mockMessageService := &MockMessageServiceForExpiration{}
	mockHub := &MockWebSocketHub{}
	config := DefaultExpirationConfig()

	service := NewExpirationService(mockRoomService, mockMessageService, mockHub, config)

	stats := service.GetStats()

	assert.Equal(t, false, stats["is_running"])
	assert.Equal(t, config.CheckInterval.String(), stats["check_interval"])
	assert.Equal(t, config.CleanupDelay.String(), stats["cleanup_delay"])
}

func TestExpirationService_HealthCheck(t *testing.T) {
	mockRoomService := &MockRoomServiceForExpiration{}
	mockMessageService := &MockMessageServiceForExpiration{}
	mockHub := &MockWebSocketHub{}
	config := DefaultExpirationConfig()

	service := NewExpirationService(mockRoomService, mockMessageService, mockHub, config)

	// Test health check when service is not running
	err := service.HealthCheck()
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "not running")

	// Start the service
	mockRoomService.On("GetExpiredRooms").Return([]*models.Room{}, nil)
	err = service.Start()
	assert.NoError(t, err)

	// Test health check when service is running
	err = service.HealthCheck()
	assert.NoError(t, err)

	// Stop the service
	err = service.Stop()
	assert.NoError(t, err)

	mockRoomService.AssertExpectations(t)
}

func TestExpirationService_ProcessExpiredRooms_NoExpiredRooms(t *testing.T) {
	mockRoomService := &MockRoomServiceForExpiration{}
	mockMessageService := &MockMessageServiceForExpiration{}
	mockHub := &MockWebSocketHub{}
	config := DefaultExpirationConfig()

	service := NewExpirationService(mockRoomService, mockMessageService, mockHub, config)

	// Set up mock to return no expired rooms
	mockRoomService.On("GetExpiredRooms").Return([]*models.Room{}, nil)

	// Test processing when no expired rooms exist
	err := service.ProcessExpiredRoomsNow()
	assert.NoError(t, err)

	mockRoomService.AssertExpectations(t)
}

func TestExpirationService_ProcessExpiredRooms_ServiceError(t *testing.T) {
	mockRoomService := &MockRoomServiceForExpiration{}
	mockMessageService := &MockMessageServiceForExpiration{}
	mockHub := &MockWebSocketHub{}
	config := DefaultExpirationConfig()

	service := NewExpirationService(mockRoomService, mockMessageService, mockHub, config)

	// Set up mock to return error
	mockRoomService.On("GetExpiredRooms").Return([]*models.Room{}, assert.AnError)

	// Test processing when service returns error
	err := service.ProcessExpiredRoomsNow()
	assert.NoError(t, err) // The method doesn't return the error, it just logs it

	mockRoomService.AssertExpectations(t)
}

func TestExpirationService_NotifyParticipants_NoClients(t *testing.T) {
	mockRoomService := &MockRoomServiceForExpiration{}
	mockMessageService := &MockMessageServiceForExpiration{}
	mockHub := &MockWebSocketHub{}
	config := DefaultExpirationConfig()

	service := NewExpirationService(mockRoomService, mockMessageService, mockHub, config)

	// Create test expired room
	expiredRoom := &models.Room{
		ID:        primitive.NewObjectID(),
		RoomID:    "123456",
		Name:      "Test Room",
		IsActive:  true,
		ExpiresAt: time.Now().Add(-1 * time.Hour),
	}

	// Set up mocks - no clients in room
	mockRoomService.On("GetExpiredRooms").Return([]*models.Room{expiredRoom}, nil)
	mockRoomService.On("ExpireRoom", "123456").Return(nil)
	mockHub.On("GetRoomClientCount", "123456").Return(0)
	// NotifyRoomExpiration should not be called when no clients

	// Process expired rooms
	err := service.ProcessExpiredRoomsNow()
	assert.NoError(t, err)

	mockRoomService.AssertExpectations(t)
	mockHub.AssertExpectations(t)
}

func TestExpirationService_CleanupRoomData_NoHub(t *testing.T) {
	mockRoomService := &MockRoomServiceForExpiration{}
	mockMessageService := &MockMessageServiceForExpiration{}
	config := ExpirationServiceConfig{
		CheckInterval: 1 * time.Minute,
		CleanupDelay:  50 * time.Millisecond,
	}

	// Create service without hub
	service := NewExpirationService(mockRoomService, mockMessageService, nil, config)

	// Create test expired room
	expiredRoom := &models.Room{
		ID:        primitive.NewObjectID(),
		RoomID:    "123456",
		Name:      "Test Room",
		IsActive:  true,
		ExpiresAt: time.Now().Add(-1 * time.Hour),
	}

	// Set up mocks
	mockRoomService.On("GetExpiredRooms").Return([]*models.Room{expiredRoom}, nil)
	mockRoomService.On("ExpireRoom", "123456").Return(nil)
	mockMessageService.On("DeleteRoomMessages", mock.Anything, "123456").Return(nil)

	// Process expired rooms
	err := service.ProcessExpiredRoomsNow()
	assert.NoError(t, err)

	// Wait for cleanup to complete
	time.Sleep(100 * time.Millisecond)

	mockRoomService.AssertExpectations(t)
	mockMessageService.AssertExpectations(t)
}