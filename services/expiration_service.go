package services

import (
	"context"
	"log"
	"sync"
	"time"

	"hyperlocal-chat-app/models"
)

// ExpirationService handles automatic room expiration and cleanup
type ExpirationService struct {
	roomService    RoomServiceInterface
	messageService MessageServiceInterface
	hub            WebSocketHubInterface
	
	// Configuration
	checkInterval  time.Duration
	cleanupDelay   time.Duration
	
	// Control channels
	stopChan       chan struct{}
	doneChan       chan struct{}
	
	// State
	isRunning      bool
	mu             sync.RWMutex
}

// WebSocketHubInterface defines the interface for WebSocket hub operations
type WebSocketHubInterface interface {
	NotifyRoomExpiration(roomID string)
	DisconnectRoomClients(roomID string)
	GetRoomClientCount(roomID string) int
}

// ExpirationServiceConfig holds configuration for the expiration service
type ExpirationServiceConfig struct {
	CheckInterval time.Duration // How often to check for expired rooms
	CleanupDelay  time.Duration // How long to wait before cleaning up expired room data
}

// DefaultExpirationConfig returns default configuration for the expiration service
func DefaultExpirationConfig() ExpirationServiceConfig {
	return ExpirationServiceConfig{
		CheckInterval: 1 * time.Minute,  // Check every minute
		CleanupDelay:  5 * time.Minute,  // Wait 5 minutes before cleanup
	}
}

// NewExpirationService creates a new expiration service
func NewExpirationService(
	roomService RoomServiceInterface,
	messageService MessageServiceInterface,
	hub WebSocketHubInterface,
	config ExpirationServiceConfig,
) *ExpirationService {
	return &ExpirationService{
		roomService:    roomService,
		messageService: messageService,
		hub:            hub,
		checkInterval:  config.CheckInterval,
		cleanupDelay:   config.CleanupDelay,
		stopChan:       make(chan struct{}),
		doneChan:       make(chan struct{}),
	}
}

// Start begins the background expiration monitoring
func (es *ExpirationService) Start() error {
	es.mu.Lock()
	defer es.mu.Unlock()
	
	if es.isRunning {
		return models.NewValidationError("service", "expiration service is already running")
	}
	
	es.isRunning = true
	
	log.Printf("Starting room expiration service with check interval: %v", es.checkInterval)
	
	go es.run()
	
	return nil
}

// Stop stops the background expiration monitoring
func (es *ExpirationService) Stop() error {
	es.mu.Lock()
	defer es.mu.Unlock()
	
	if !es.isRunning {
		return nil
	}
	
	log.Println("Stopping room expiration service...")
	
	// Signal stop
	close(es.stopChan)
	
	// Wait for completion
	<-es.doneChan
	
	es.isRunning = false
	
	log.Println("Room expiration service stopped")
	
	return nil
}

// IsRunning returns whether the service is currently running
func (es *ExpirationService) IsRunning() bool {
	es.mu.RLock()
	defer es.mu.RUnlock()
	return es.isRunning
}

// run is the main loop for the expiration service
func (es *ExpirationService) run() {
	defer close(es.doneChan)
	
	ticker := time.NewTicker(es.checkInterval)
	defer ticker.Stop()
	
	// Run initial check
	es.processExpiredRooms()
	
	for {
		select {
		case <-ticker.C:
			es.processExpiredRooms()
			
		case <-es.stopChan:
			log.Println("Expiration service received stop signal")
			return
		}
	}
}

// processExpiredRooms finds and processes all expired rooms
func (es *ExpirationService) processExpiredRooms() {
	log.Println("Checking for expired rooms...")
	
	// Get all expired rooms
	expiredRooms, err := es.roomService.GetExpiredRooms()
	if err != nil {
		log.Printf("Failed to get expired rooms: %v", err)
		return
	}
	
	if len(expiredRooms) == 0 {
		log.Println("No expired rooms found")
		return
	}
	
	log.Printf("Found %d expired rooms to process", len(expiredRooms))
	
	for _, room := range expiredRooms {
		es.processExpiredRoom(room)
	}
}

// processExpiredRoom processes a single expired room
func (es *ExpirationService) processExpiredRoom(room *models.Room) {
	roomID := room.RoomID
	
	log.Printf("Processing expired room: %s (%s)", roomID, room.Name)
	
	// Step 1: Notify participants about room expiration
	es.notifyParticipants(roomID)
	
	// Step 2: Mark room as expired in the database
	if err := es.roomService.ExpireRoom(roomID); err != nil {
		log.Printf("Failed to expire room %s: %v", roomID, err)
		return
	}
	
	// Step 3: Schedule cleanup after delay
	go es.scheduleCleanup(roomID)
	
	log.Printf("Successfully processed expired room: %s", roomID)
}

// notifyParticipants notifies all participants that the room is expiring
func (es *ExpirationService) notifyParticipants(roomID string) {
	if es.hub == nil {
		log.Printf("WebSocket hub not available, skipping participant notification for room %s", roomID)
		return
	}
	
	// Check if there are any connected clients
	clientCount := es.hub.GetRoomClientCount(roomID)
	if clientCount == 0 {
		log.Printf("No connected clients in room %s, skipping notification", roomID)
		return
	}
	
	log.Printf("Notifying %d participants in room %s about expiration", clientCount, roomID)
	
	// Send expiration notification to all participants
	es.hub.NotifyRoomExpiration(roomID)
}

// scheduleCleanup schedules the cleanup of room data after a delay
func (es *ExpirationService) scheduleCleanup(roomID string) {
	log.Printf("Scheduling cleanup for room %s in %v", roomID, es.cleanupDelay)
	
	// Wait for the cleanup delay
	time.Sleep(es.cleanupDelay)
	
	// Perform cleanup
	es.cleanupRoomData(roomID)
}

// cleanupRoomData cleans up all data associated with an expired room
func (es *ExpirationService) cleanupRoomData(roomID string) {
	log.Printf("Starting cleanup for expired room: %s", roomID)
	
	// Step 1: Disconnect any remaining WebSocket clients
	if es.hub != nil {
		es.hub.DisconnectRoomClients(roomID)
	}
	
	// Step 2: Clean up room messages
	if es.messageService != nil {
		ctx := context.Background()
		err := es.messageService.DeleteRoomMessages(ctx, roomID)
		if err != nil {
			log.Printf("Failed to delete messages for room %s: %v", roomID, err)
		} else {
			log.Printf("Deleted messages for room %s", roomID)
		}
	}
	
	// Note: We don't delete the room record itself as it may be needed for audit purposes
	// The room is already marked as inactive, so it won't appear in active room queries
	
	log.Printf("Completed cleanup for expired room: %s", roomID)
}

// ProcessExpiredRoomsNow immediately processes all expired rooms (for manual triggering)
func (es *ExpirationService) ProcessExpiredRoomsNow() error {
	log.Println("Manual processing of expired rooms requested")
	
	es.processExpiredRooms()
	
	return nil
}

// GetStats returns statistics about the expiration service
func (es *ExpirationService) GetStats() map[string]interface{} {
	es.mu.RLock()
	defer es.mu.RUnlock()
	
	return map[string]interface{}{
		"is_running":      es.isRunning,
		"check_interval":  es.checkInterval.String(),
		"cleanup_delay":   es.cleanupDelay.String(),
	}
}

// HealthCheck performs a health check on the expiration service
func (es *ExpirationService) HealthCheck() error {
	es.mu.RLock()
	defer es.mu.RUnlock()
	
	if !es.isRunning {
		return models.NewValidationError("service", "expiration service is not running")
	}
	
	// Try to get expired rooms to test connectivity
	_, err := es.roomService.GetExpiredRooms()
	if err != nil {
		return models.NewValidationError("service", "failed to connect to room service: "+err.Error())
	}
	
	return nil
}