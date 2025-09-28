package services

import (
	"context"
	"log"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"
)

// ShutdownHandler manages graceful shutdown of all services
type ShutdownHandler struct {
	services []ShutdownableService
	timeout  time.Duration
	mu       sync.RWMutex
}

// ShutdownableService interface for services that can be gracefully shut down
type ShutdownableService interface {
	Stop() error
	IsRunning() bool
}

// NewShutdownHandler creates a new shutdown handler
func NewShutdownHandler(timeout time.Duration) *ShutdownHandler {
	return &ShutdownHandler{
		services: make([]ShutdownableService, 0),
		timeout:  timeout,
	}
}

// RegisterService registers a service for graceful shutdown
func (sh *ShutdownHandler) RegisterService(service ShutdownableService) {
	sh.mu.Lock()
	defer sh.mu.Unlock()
	
	sh.services = append(sh.services, service)
}

// WaitForShutdownSignal waits for shutdown signals and performs graceful shutdown
func (sh *ShutdownHandler) WaitForShutdownSignal() {
	// Create channel to receive OS signals
	sigChan := make(chan os.Signal, 1)
	
	// Register channel to receive specific signals
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	
	// Wait for signal
	sig := <-sigChan
	log.Printf("Received shutdown signal: %v", sig)
	
	// Perform graceful shutdown
	sh.GracefulShutdown()
}

// GracefulShutdown performs graceful shutdown of all registered services
func (sh *ShutdownHandler) GracefulShutdown() {
	log.Println("Starting graceful shutdown...")
	
	// Create context with timeout
	ctx, cancel := context.WithTimeout(context.Background(), sh.timeout)
	defer cancel()
	
	// Channel to signal completion
	done := make(chan struct{})
	
	go func() {
		defer close(done)
		sh.shutdownServices()
	}()
	
	// Wait for completion or timeout
	select {
	case <-done:
		log.Println("Graceful shutdown completed successfully")
	case <-ctx.Done():
		log.Printf("Graceful shutdown timed out after %v", sh.timeout)
	}
}

// shutdownServices shuts down all registered services
func (sh *ShutdownHandler) shutdownServices() {
	sh.mu.RLock()
	services := make([]ShutdownableService, len(sh.services))
	copy(services, sh.services)
	sh.mu.RUnlock()
	
	// Shutdown services in reverse order (LIFO)
	for i := len(services) - 1; i >= 0; i-- {
		service := services[i]
		
		if !service.IsRunning() {
			continue
		}
		
		log.Printf("Shutting down service %T...", service)
		
		if err := service.Stop(); err != nil {
			log.Printf("Error shutting down service %T: %v", service, err)
		} else {
			log.Printf("Service %T shut down successfully", service)
		}
	}
}

// ForceShutdown performs immediate shutdown without waiting
func (sh *ShutdownHandler) ForceShutdown() {
	log.Println("Performing force shutdown...")
	
	sh.shutdownServices()
	
	log.Println("Force shutdown completed")
}

// GetRunningServices returns a list of currently running services
func (sh *ShutdownHandler) GetRunningServices() []string {
	sh.mu.RLock()
	defer sh.mu.RUnlock()
	
	var running []string
	for _, service := range sh.services {
		if service.IsRunning() {
			running = append(running, getServiceName(service))
		}
	}
	
	return running
}

// GetServiceCount returns the total number of registered services
func (sh *ShutdownHandler) GetServiceCount() int {
	sh.mu.RLock()
	defer sh.mu.RUnlock()
	
	return len(sh.services)
}

// HealthCheck checks if all services are running properly
func (sh *ShutdownHandler) HealthCheck() map[string]bool {
	sh.mu.RLock()
	defer sh.mu.RUnlock()
	
	status := make(map[string]bool)
	for _, service := range sh.services {
		serviceName := getServiceName(service)
		status[serviceName] = service.IsRunning()
	}
	
	return status
}

// getServiceName extracts a readable name from a service
func getServiceName(service ShutdownableService) string {
	switch service.(type) {
	case *ExpirationService:
		return "ExpirationService"
	case *TTLCleanupService:
		return "TTLCleanupService"
	default:
		return "UnknownService"
	}
}

// ShutdownManager is a global instance for managing application shutdown
type ShutdownManager struct {
	handler           *ShutdownHandler
	expirationService *ExpirationService
	ttlCleanupService *TTLCleanupService
	hub               WebSocketHubInterface
}

// NewShutdownManager creates a new shutdown manager
func NewShutdownManager(timeout time.Duration) *ShutdownManager {
	return &ShutdownManager{
		handler: NewShutdownHandler(timeout),
	}
}

// RegisterExpirationService registers the expiration service
func (sm *ShutdownManager) RegisterExpirationService(service *ExpirationService) {
	sm.expirationService = service
	sm.handler.RegisterService(service)
}

// RegisterTTLCleanupService registers the TTL cleanup service
func (sm *ShutdownManager) RegisterTTLCleanupService(service *TTLCleanupService) {
	sm.ttlCleanupService = service
	sm.handler.RegisterService(service)
}

// RegisterWebSocketHub registers the WebSocket hub for connection cleanup
func (sm *ShutdownManager) RegisterWebSocketHub(hub WebSocketHubInterface) {
	sm.hub = hub
}

// StartServices starts all registered services
func (sm *ShutdownManager) StartServices() error {
	log.Println("Starting all services...")
	
	// Start expiration service
	if sm.expirationService != nil {
		if err := sm.expirationService.Start(); err != nil {
			return err
		}
		log.Println("Expiration service started")
	}
	
	// Start TTL cleanup service
	if sm.ttlCleanupService != nil {
		if err := sm.ttlCleanupService.Start(); err != nil {
			return err
		}
		log.Println("TTL cleanup service started")
	}
	
	log.Println("All services started successfully")
	return nil
}

// WaitForShutdown waits for shutdown signal and performs graceful shutdown
func (sm *ShutdownManager) WaitForShutdown() {
	sm.handler.WaitForShutdownSignal()
}

// Shutdown performs graceful shutdown
func (sm *ShutdownManager) Shutdown() {
	log.Println("Initiating application shutdown...")
	
	// Perform final cleanup operations
	if sm.expirationService != nil && sm.expirationService.IsRunning() {
		log.Println("Processing final expired rooms...")
		sm.expirationService.ProcessExpiredRoomsNow()
	}
	
	if sm.ttlCleanupService != nil && sm.ttlCleanupService.IsRunning() {
		log.Println("Performing final TTL cleanup...")
		sm.ttlCleanupService.PerformManualCleanup()
	}
	
	// Graceful shutdown of all services
	sm.handler.GracefulShutdown()
	
	log.Println("Application shutdown completed")
}

// GetStatus returns the status of all services
func (sm *ShutdownManager) GetStatus() map[string]interface{} {
	status := make(map[string]interface{})
	
	// Service health status
	status["services"] = sm.handler.HealthCheck()
	status["service_count"] = sm.handler.GetServiceCount()
	status["running_services"] = sm.handler.GetRunningServices()
	
	// Individual service stats
	if sm.expirationService != nil {
		status["expiration_service"] = sm.expirationService.GetStats()
	}
	
	if sm.ttlCleanupService != nil {
		status["ttl_cleanup_service"] = sm.ttlCleanupService.GetStats()
	}
	
	return status
}