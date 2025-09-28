package services

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"

	"hyperlocal-chat-app/models"
)

// MockDatabase is a mock implementation of mongo.Database for testing
type MockDatabase struct {
	mock.Mock
}

func (m *MockDatabase) Collection(name string, opts ...*options.CollectionOptions) *mongo.Collection {
	args := m.Called(name, opts)
	return args.Get(0).(*mongo.Collection)
}

func TestNewTTLCleanupService(t *testing.T) {
	mockDB := &mongo.Database{}
	mockMessageService := &MockMessageServiceForExpiration{}
	config := DefaultTTLCleanupConfig()

	service := NewTTLCleanupService(mockDB, mockMessageService, config)

	assert.NotNil(t, service)
	assert.Equal(t, config.VerificationInterval, service.verificationInterval)
	assert.False(t, service.IsRunning())
}

func TestDefaultTTLCleanupConfig(t *testing.T) {
	config := DefaultTTLCleanupConfig()

	assert.Equal(t, 30*time.Minute, config.VerificationInterval)
}

func TestTTLCleanupService_StartStop(t *testing.T) {
	mockDB := &mongo.Database{}
	mockMessageService := &MockMessageServiceForExpiration{}
	config := TTLCleanupConfig{
		VerificationInterval: 100 * time.Millisecond,
	}

	service := NewTTLCleanupService(mockDB, mockMessageService, config)

	// Test starting the service
	assert.False(t, service.IsRunning())
	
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
}

func TestTTLCleanupService_GetStats(t *testing.T) {
	mockDB := &mongo.Database{}
	mockMessageService := &MockMessageServiceForExpiration{}
	config := DefaultTTLCleanupConfig()

	service := NewTTLCleanupService(mockDB, mockMessageService, config)

	stats := service.GetStats()

	assert.Equal(t, int64(0), stats.TotalVerifications)
	assert.Equal(t, int64(0), stats.ExpiredMessagesFound)
	assert.Equal(t, int64(0), stats.ExpiredRoomsFound)
	assert.Equal(t, int64(0), stats.ExpiredHistoryFound)
	assert.Equal(t, int64(0), stats.ManualCleanupsPerformed)
}

func TestTTLCleanupService_HealthCheck(t *testing.T) {
	mockDB := &mongo.Database{}
	mockMessageService := &MockMessageServiceForExpiration{}
	config := DefaultTTLCleanupConfig()

	service := NewTTLCleanupService(mockDB, mockMessageService, config)

	// Test health check when service is not running
	err := service.HealthCheck()
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "not running")

	// Start the service
	err = service.Start()
	assert.NoError(t, err)

	// Test health check when service is running but no verifications yet
	err = service.HealthCheck()
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "not performed any verifications")

	// Simulate a verification
	service.mu.Lock()
	service.stats.TotalVerifications = 1
	service.stats.LastVerificationTime = time.Now()
	service.mu.Unlock()

	// Test health check when service is running and has performed verifications
	err = service.HealthCheck()
	assert.NoError(t, err)

	// Stop the service
	err = service.Stop()
	assert.NoError(t, err)
}

func TestTTLCleanupService_PerformManualCleanup(t *testing.T) {
	mockDB := &mongo.Database{}
	mockMessageService := &MockMessageServiceForExpiration{}
	config := DefaultTTLCleanupConfig()

	service := NewTTLCleanupService(mockDB, mockMessageService, config)

	// Mock the CleanupExpiredMessages call
	mockMessageService.On("CleanupExpiredMessages", mock.Anything).Return(int64(5), nil)

	// Test manual cleanup
	err := service.PerformManualCleanup()
	assert.NoError(t, err)

	// Verify stats were updated
	stats := service.GetStats()
	assert.Equal(t, int64(1), stats.ManualCleanupsPerformed)
	assert.False(t, stats.LastCleanupTime.IsZero())

	mockMessageService.AssertExpectations(t)
}

func TestTTLCleanupService_HealthCheck_OverdueVerification(t *testing.T) {
	mockDB := &mongo.Database{}
	mockMessageService := &MockMessageServiceForExpiration{}
	config := TTLCleanupConfig{
		VerificationInterval: 1 * time.Minute,
	}

	service := NewTTLCleanupService(mockDB, mockMessageService, config)

	// Start the service
	err := service.Start()
	assert.NoError(t, err)

	// Simulate an old verification
	service.mu.Lock()
	service.stats.TotalVerifications = 1
	service.stats.LastVerificationTime = time.Now().Add(-5 * time.Minute) // 5 minutes ago
	service.mu.Unlock()

	// Test health check with overdue verification
	err = service.HealthCheck()
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "overdue")

	// Stop the service
	err = service.Stop()
	assert.NoError(t, err)
}

func TestTTLCleanupService_IsRunning(t *testing.T) {
	mockDB := &mongo.Database{}
	mockMessageService := &MockMessageServiceForExpiration{}
	config := DefaultTTLCleanupConfig()

	service := NewTTLCleanupService(mockDB, mockMessageService, config)

	// Initially not running
	assert.False(t, service.IsRunning())

	// Start service
	err := service.Start()
	assert.NoError(t, err)
	assert.True(t, service.IsRunning())

	// Stop service
	err = service.Stop()
	assert.NoError(t, err)
	assert.False(t, service.IsRunning())
}

// Integration test for the service lifecycle
func TestTTLCleanupService_ServiceLifecycle(t *testing.T) {
	mockDB := &mongo.Database{}
	mockMessageService := &MockMessageServiceForExpiration{}
	config := TTLCleanupConfig{
		VerificationInterval: 50 * time.Millisecond, // Very short for testing
	}

	service := NewTTLCleanupService(mockDB, mockMessageService, config)

	// Start the service
	err := service.Start()
	assert.NoError(t, err)
	assert.True(t, service.IsRunning())

	// Wait for at least one verification cycle
	time.Sleep(100 * time.Millisecond)

	// Check that the service is still running
	assert.True(t, service.IsRunning())

	// Stop the service
	err = service.Stop()
	assert.NoError(t, err)
	assert.False(t, service.IsRunning())
}

func TestTTLCleanupService_ConfigureTTLIndexes_NilDatabase(t *testing.T) {
	mockMessageService := &MockMessageServiceForExpiration{}
	config := DefaultTTLCleanupConfig()

	service := NewTTLCleanupService(nil, mockMessageService, config)

	ctx := context.Background()
	err := service.ConfigureTTLIndexes(ctx)
	
	// Should panic or return error when database is nil
	// This test verifies the service handles nil database gracefully
	assert.Error(t, err)
}

func TestTTLCleanupService_GetTTLIndexInfo_NilDatabase(t *testing.T) {
	mockMessageService := &MockMessageServiceForExpiration{}
	config := DefaultTTLCleanupConfig()

	service := NewTTLCleanupService(nil, mockMessageService, config)

	ctx := context.Background()
	info, err := service.GetTTLIndexInfo(ctx)
	
	// Should return error when database is nil
	assert.Error(t, err)
	assert.Nil(t, info)
}