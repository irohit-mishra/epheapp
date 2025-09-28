package services

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// MockShutdownableService is a mock implementation of ShutdownableService
type MockShutdownableService struct {
	mock.Mock
	running bool
}

func (m *MockShutdownableService) Stop() error {
	args := m.Called()
	m.running = false
	return args.Error(0)
}

func (m *MockShutdownableService) IsRunning() bool {
	args := m.Called()
	return args.Bool(0)
}

func (m *MockShutdownableService) SetRunning(running bool) {
	m.running = running
}

func TestNewShutdownHandler(t *testing.T) {
	timeout := 30 * time.Second
	handler := NewShutdownHandler(timeout)

	assert.NotNil(t, handler)
	assert.Equal(t, timeout, handler.timeout)
	assert.Equal(t, 0, len(handler.services))
}

func TestShutdownHandler_RegisterService(t *testing.T) {
	handler := NewShutdownHandler(30 * time.Second)
	mockService := &MockShutdownableService{}

	// Initially no services
	assert.Equal(t, 0, handler.GetServiceCount())

	// Register service
	handler.RegisterService(mockService)

	// Should have one service
	assert.Equal(t, 1, handler.GetServiceCount())
}

func TestShutdownHandler_GetServiceCount(t *testing.T) {
	handler := NewShutdownHandler(30 * time.Second)

	// Initially no services
	assert.Equal(t, 0, handler.GetServiceCount())

	// Add services
	handler.RegisterService(&MockShutdownableService{})
	assert.Equal(t, 1, handler.GetServiceCount())

	handler.RegisterService(&MockShutdownableService{})
	assert.Equal(t, 2, handler.GetServiceCount())
}

func TestShutdownHandler_GetRunningServices(t *testing.T) {
	handler := NewShutdownHandler(30 * time.Second)

	mockService1 := &MockShutdownableService{}
	mockService2 := &MockShutdownableService{}

	// Set up mocks
	mockService1.On("IsRunning").Return(true)
	mockService2.On("IsRunning").Return(false)

	handler.RegisterService(mockService1)
	handler.RegisterService(mockService2)

	runningServices := handler.GetRunningServices()

	// Should have one running service
	assert.Equal(t, 1, len(runningServices))
	assert.Contains(t, runningServices, "UnknownService")

	mockService1.AssertExpectations(t)
	mockService2.AssertExpectations(t)
}

func TestShutdownHandler_HealthCheck(t *testing.T) {
	handler := NewShutdownHandler(30 * time.Second)

	mockService1 := &MockShutdownableService{}
	mockService2 := &MockShutdownableService{}

	// Set up mocks
	mockService1.On("IsRunning").Return(true)
	mockService2.On("IsRunning").Return(false)

	handler.RegisterService(mockService1)
	handler.RegisterService(mockService2)

	healthStatus := handler.HealthCheck()

	// Should have status for both services
	assert.Equal(t, 2, len(healthStatus))
	assert.Contains(t, healthStatus, "UnknownService")

	mockService1.AssertExpectations(t)
	mockService2.AssertExpectations(t)
}

func TestShutdownHandler_GracefulShutdown(t *testing.T) {
	handler := NewShutdownHandler(1 * time.Second)

	mockService1 := &MockShutdownableService{}
	mockService2 := &MockShutdownableService{}

	// Set up mocks - services are running and can be stopped
	mockService1.On("IsRunning").Return(true)
	mockService1.On("Stop").Return(nil)

	mockService2.On("IsRunning").Return(true)
	mockService2.On("Stop").Return(nil)

	handler.RegisterService(mockService1)
	handler.RegisterService(mockService2)

	// Perform graceful shutdown
	handler.GracefulShutdown()

	// Verify all services were stopped
	mockService1.AssertExpectations(t)
	mockService2.AssertExpectations(t)
}

func TestShutdownHandler_GracefulShutdown_NotRunning(t *testing.T) {
	handler := NewShutdownHandler(1 * time.Second)

	mockService := &MockShutdownableService{}

	// Service is not running
	mockService.On("IsRunning").Return(false)
	// Stop should not be called

	handler.RegisterService(mockService)

	// Perform graceful shutdown
	handler.GracefulShutdown()

	// Verify service was checked but not stopped
	mockService.AssertExpectations(t)
}

func TestShutdownHandler_ForceShutdown(t *testing.T) {
	handler := NewShutdownHandler(30 * time.Second)

	mockService := &MockShutdownableService{}

	// Set up mock
	mockService.On("IsRunning").Return(true)
	mockService.On("Stop").Return(nil)

	handler.RegisterService(mockService)

	// Perform force shutdown
	handler.ForceShutdown()

	// Verify service was stopped
	mockService.AssertExpectations(t)
}

func TestNewShutdownManager(t *testing.T) {
	timeout := 30 * time.Second
	manager := NewShutdownManager(timeout)

	assert.NotNil(t, manager)
	assert.NotNil(t, manager.handler)
	assert.Equal(t, timeout, manager.handler.timeout)
}

func TestShutdownManager_RegisterServices(t *testing.T) {
	manager := NewShutdownManager(30 * time.Second)

	// Create mock services
	mockExpirationService := &MockShutdownableService{}
	mockTTLService := &MockShutdownableService{}
	mockHub := &MockWebSocketHub{}

	// Register services
	// Note: We can't directly test with real services due to type constraints,
	// but we can test the registration logic
	manager.RegisterWebSocketHub(mockHub)

	// Verify the hub was registered
	assert.Equal(t, mockHub, manager.hub)
}

func TestShutdownManager_GetStatus(t *testing.T) {
	manager := NewShutdownManager(30 * time.Second)

	// Get status with no services
	status := manager.GetStatus()

	assert.NotNil(t, status)
	assert.Contains(t, status, "services")
	assert.Contains(t, status, "service_count")
	assert.Contains(t, status, "running_services")
	assert.Equal(t, 0, status["service_count"])
}

func TestGetServiceName(t *testing.T) {
	// Test with different service types
	mockService := &MockShutdownableService{}
	name := getServiceName(mockService)
	assert.Equal(t, "UnknownService", name)

	// Test with ExpirationService
	expirationService := &ExpirationService{}
	name = getServiceName(expirationService)
	assert.Equal(t, "ExpirationService", name)

	// Test with TTLCleanupService
	ttlService := &TTLCleanupService{}
	name = getServiceName(ttlService)
	assert.Equal(t, "TTLCleanupService", name)
}

func TestShutdownHandler_ShutdownOrder(t *testing.T) {
	handler := NewShutdownHandler(1 * time.Second)

	// Create services that track shutdown order
	var shutdownOrder []string

	mockService1 := &MockShutdownableService{}
	mockService2 := &MockShutdownableService{}

	// Set up mocks to track shutdown order
	mockService1.On("IsRunning").Return(true)
	mockService1.On("Stop").Run(func(args mock.Arguments) {
		shutdownOrder = append(shutdownOrder, "service1")
	}).Return(nil)

	mockService2.On("IsRunning").Return(true)
	mockService2.On("Stop").Run(func(args mock.Arguments) {
		shutdownOrder = append(shutdownOrder, "service2")
	}).Return(nil)

	// Register services in order
	handler.RegisterService(mockService1)
	handler.RegisterService(mockService2)

	// Perform graceful shutdown
	handler.GracefulShutdown()

	// Verify services were shut down in reverse order (LIFO)
	assert.Equal(t, []string{"service2", "service1"}, shutdownOrder)

	mockService1.AssertExpectations(t)
	mockService2.AssertExpectations(t)
}

func TestShutdownHandler_ConcurrentAccess(t *testing.T) {
	handler := NewShutdownHandler(30 * time.Second)

	// Test concurrent registration and status checking
	done := make(chan bool, 2)

	// Goroutine 1: Register services
	go func() {
		for i := 0; i < 10; i++ {
			mockService := &MockShutdownableService{}
			mockService.On("IsRunning").Return(true)
			handler.RegisterService(mockService)
		}
		done <- true
	}()

	// Goroutine 2: Check status
	go func() {
		for i := 0; i < 10; i++ {
			handler.GetServiceCount()
			handler.GetRunningServices()
		}
		done <- true
	}()

	// Wait for both goroutines to complete
	<-done
	<-done

	// Should have 10 services registered
	assert.Equal(t, 10, handler.GetServiceCount())
}