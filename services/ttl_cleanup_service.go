package services

import (
	"context"
	"log"
	"sync"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"

	"hyperlocal-chat-app/models"
)

// TTLCleanupService handles TTL-based data cleanup monitoring and verification
type TTLCleanupService struct {
	database       *mongo.Database
	messageService MessageServiceInterface
	
	// Configuration
	verificationInterval time.Duration
	
	// Control channels
	stopChan chan struct{}
	doneChan chan struct{}
	
	// State
	isRunning bool
	mu        sync.RWMutex
	
	// Statistics
	stats TTLCleanupStats
}

// TTLCleanupStats holds statistics about TTL cleanup operations
type TTLCleanupStats struct {
	LastVerificationTime    time.Time `json:"last_verification_time"`
	ExpiredMessagesFound    int64     `json:"expired_messages_found"`
	ExpiredRoomsFound       int64     `json:"expired_rooms_found"`
	ExpiredHistoryFound     int64     `json:"expired_history_found"`
	TotalVerifications      int64     `json:"total_verifications"`
	LastCleanupTime         time.Time `json:"last_cleanup_time"`
	ManualCleanupsPerformed int64     `json:"manual_cleanups_performed"`
}

// TTLCleanupConfig holds configuration for the TTL cleanup service
type TTLCleanupConfig struct {
	VerificationInterval time.Duration // How often to verify TTL cleanup is working
}

// DefaultTTLCleanupConfig returns default configuration for the TTL cleanup service
func DefaultTTLCleanupConfig() TTLCleanupConfig {
	return TTLCleanupConfig{
		VerificationInterval: 30 * time.Minute, // Verify every 30 minutes
	}
}

// NewTTLCleanupService creates a new TTL cleanup service
func NewTTLCleanupService(
	database *mongo.Database,
	messageService MessageServiceInterface,
	config TTLCleanupConfig,
) *TTLCleanupService {
	return &TTLCleanupService{
		database:             database,
		messageService:       messageService,
		verificationInterval: config.VerificationInterval,
		stopChan:             make(chan struct{}),
		doneChan:             make(chan struct{}),
		stats:                TTLCleanupStats{},
	}
}

// Start begins the TTL cleanup monitoring
func (tcs *TTLCleanupService) Start() error {
	tcs.mu.Lock()
	defer tcs.mu.Unlock()
	
	if tcs.isRunning {
		return models.NewValidationError("service", "TTL cleanup service is already running")
	}
	
	tcs.isRunning = true
	
	log.Printf("Starting TTL cleanup service with verification interval: %v", tcs.verificationInterval)
	
	go tcs.run()
	
	return nil
}

// Stop stops the TTL cleanup monitoring
func (tcs *TTLCleanupService) Stop() error {
	tcs.mu.Lock()
	defer tcs.mu.Unlock()
	
	if !tcs.isRunning {
		return nil
	}
	
	log.Println("Stopping TTL cleanup service...")
	
	// Signal stop
	close(tcs.stopChan)
	
	// Wait for completion
	<-tcs.doneChan
	
	tcs.isRunning = false
	
	log.Println("TTL cleanup service stopped")
	
	return nil
}

// IsRunning returns whether the service is currently running
func (tcs *TTLCleanupService) IsRunning() bool {
	tcs.mu.RLock()
	defer tcs.mu.RUnlock()
	return tcs.isRunning
}

// run is the main loop for the TTL cleanup service
func (tcs *TTLCleanupService) run() {
	defer close(tcs.doneChan)
	
	ticker := time.NewTicker(tcs.verificationInterval)
	defer ticker.Stop()
	
	// Run initial verification
	tcs.verifyTTLCleanup()
	
	for {
		select {
		case <-ticker.C:
			tcs.verifyTTLCleanup()
			
		case <-tcs.stopChan:
			log.Println("TTL cleanup service received stop signal")
			return
		}
	}
}

// verifyTTLCleanup verifies that TTL indexes are working properly
func (tcs *TTLCleanupService) verifyTTLCleanup() {
	log.Println("Verifying TTL cleanup operations...")
	
	ctx := context.Background()
	
	// Update statistics
	tcs.mu.Lock()
	tcs.stats.LastVerificationTime = time.Now()
	tcs.stats.TotalVerifications++
	tcs.mu.Unlock()
	
	// Verify message TTL cleanup
	tcs.verifyMessageTTL(ctx)
	
	// Verify room TTL cleanup
	tcs.verifyRoomTTL(ctx)
	
	// Verify user room history TTL cleanup
	tcs.verifyUserRoomHistoryTTL(ctx)
	
	log.Println("TTL cleanup verification completed")
}

// verifyMessageTTL verifies that expired messages are being cleaned up
func (tcs *TTLCleanupService) verifyMessageTTL(ctx context.Context) {
	collection := tcs.database.Collection("messages")
	
	// Count messages that should have been expired (older than 48 hours)
	expiredThreshold := time.Now().Add(-48 * time.Hour)
	
	filter := bson.M{
		"timestamp": bson.M{"$lt": expiredThreshold},
	}
	
	count, err := collection.CountDocuments(ctx, filter)
	if err != nil {
		log.Printf("Failed to count expired messages: %v", err)
		return
	}
	
	tcs.mu.Lock()
	tcs.stats.ExpiredMessagesFound = count
	tcs.mu.Unlock()
	
	if count > 0 {
		log.Printf("Warning: Found %d messages that should have been expired by TTL", count)
		// Optionally trigger manual cleanup
		tcs.performManualMessageCleanup(ctx, expiredThreshold)
	} else {
		log.Println("Message TTL cleanup is working correctly")
	}
}

// verifyRoomTTL verifies that expired rooms are being cleaned up
func (tcs *TTLCleanupService) verifyRoomTTL(ctx context.Context) {
	collection := tcs.database.Collection("rooms")
	
	// Count rooms that should have been expired
	// Note: Rooms have TTL set to 0 (expire immediately when expires_at is reached)
	filter := bson.M{
		"expires_at": bson.M{"$lt": time.Now()},
	}
	
	count, err := collection.CountDocuments(ctx, filter)
	if err != nil {
		log.Printf("Failed to count expired rooms: %v", err)
		return
	}
	
	tcs.mu.Lock()
	tcs.stats.ExpiredRoomsFound = count
	tcs.mu.Unlock()
	
	if count > 0 {
		log.Printf("Found %d rooms that should have been expired by TTL", count)
		// Note: We don't manually delete rooms as they may be needed for audit purposes
		// The application logic handles marking them as inactive
	} else {
		log.Println("Room TTL cleanup is working correctly")
	}
}

// verifyUserRoomHistoryTTL verifies that old user room history is being cleaned up
func (tcs *TTLCleanupService) verifyUserRoomHistoryTTL(ctx context.Context) {
	collection := tcs.database.Collection("user_room_history")
	
	// Count history records that should have been expired (older than 7 days)
	expiredThreshold := time.Now().Add(-7 * 24 * time.Hour)
	
	filter := bson.M{
		"last_active": bson.M{"$lt": expiredThreshold},
	}
	
	count, err := collection.CountDocuments(ctx, filter)
	if err != nil {
		log.Printf("Failed to count expired user room history: %v", err)
		return
	}
	
	tcs.mu.Lock()
	tcs.stats.ExpiredHistoryFound = count
	tcs.mu.Unlock()
	
	if count > 0 {
		log.Printf("Warning: Found %d user room history records that should have been expired by TTL", count)
		// Optionally trigger manual cleanup
		tcs.performManualHistoryCleanup(ctx, expiredThreshold)
	} else {
		log.Println("User room history TTL cleanup is working correctly")
	}
}

// performManualMessageCleanup performs manual cleanup of expired messages
func (tcs *TTLCleanupService) performManualMessageCleanup(ctx context.Context, expiredThreshold time.Time) {
	if tcs.messageService == nil {
		log.Println("Message service not available for manual cleanup")
		return
	}
	
	log.Printf("Performing manual cleanup of messages older than %v", expiredThreshold)
	
	deletedCount, err := tcs.messageService.CleanupExpiredMessages(ctx)
	if err != nil {
		log.Printf("Failed to perform manual message cleanup: %v", err)
		return
	}
	
	tcs.mu.Lock()
	tcs.stats.LastCleanupTime = time.Now()
	tcs.stats.ManualCleanupsPerformed++
	tcs.mu.Unlock()
	
	log.Printf("Manual message cleanup completed: deleted %d messages", deletedCount)
}

// performManualHistoryCleanup performs manual cleanup of expired user room history
func (tcs *TTLCleanupService) performManualHistoryCleanup(ctx context.Context, expiredThreshold time.Time) {
	collection := tcs.database.Collection("user_room_history")
	
	log.Printf("Performing manual cleanup of user room history older than %v", expiredThreshold)
	
	filter := bson.M{
		"last_active": bson.M{"$lt": expiredThreshold},
	}
	
	result, err := collection.DeleteMany(ctx, filter)
	if err != nil {
		log.Printf("Failed to perform manual history cleanup: %v", err)
		return
	}
	
	tcs.mu.Lock()
	tcs.stats.LastCleanupTime = time.Now()
	tcs.stats.ManualCleanupsPerformed++
	tcs.mu.Unlock()
	
	log.Printf("Manual history cleanup completed: deleted %d records", result.DeletedCount)
}

// GetStats returns current TTL cleanup statistics
func (tcs *TTLCleanupService) GetStats() TTLCleanupStats {
	tcs.mu.RLock()
	defer tcs.mu.RUnlock()
	return tcs.stats
}

// PerformManualCleanup triggers manual cleanup of all expired data
func (tcs *TTLCleanupService) PerformManualCleanup() error {
	log.Println("Manual TTL cleanup requested")
	
	ctx := context.Background()
	
	// Clean up expired messages
	if tcs.messageService != nil {
		deletedCount, err := tcs.messageService.CleanupExpiredMessages(ctx)
		if err != nil {
			log.Printf("Failed to cleanup expired messages: %v", err)
		} else {
			log.Printf("Cleaned up %d expired messages", deletedCount)
		}
	}
	
	// Clean up expired user room history
	expiredThreshold := time.Now().Add(-7 * 24 * time.Hour)
	tcs.performManualHistoryCleanup(ctx, expiredThreshold)
	
	// Update statistics
	tcs.mu.Lock()
	tcs.stats.LastCleanupTime = time.Now()
	tcs.stats.ManualCleanupsPerformed++
	tcs.mu.Unlock()
	
	return nil
}

// HealthCheck performs a health check on the TTL cleanup service
func (tcs *TTLCleanupService) HealthCheck() error {
	tcs.mu.RLock()
	defer tcs.mu.RUnlock()
	
	if !tcs.isRunning {
		return models.NewValidationError("service", "TTL cleanup service is not running")
	}
	
	// Check if verification has run recently
	if tcs.stats.TotalVerifications == 0 {
		return models.NewValidationError("service", "TTL cleanup service has not performed any verifications yet")
	}
	
	// Check if last verification was too long ago
	timeSinceLastVerification := time.Since(tcs.stats.LastVerificationTime)
	if timeSinceLastVerification > 2*tcs.verificationInterval {
		return models.NewValidationError("service", "TTL cleanup service verification is overdue")
	}
	
	return nil
}

// GetTTLIndexInfo returns information about TTL indexes
func (tcs *TTLCleanupService) GetTTLIndexInfo(ctx context.Context) (map[string]interface{}, error) {
	info := make(map[string]interface{})
	
	collections := []string{"messages", "rooms", "user_room_history"}
	
	for _, collName := range collections {
		collection := tcs.database.Collection(collName)
		
		// Get index information
		cursor, err := collection.Indexes().List(ctx)
		if err != nil {
			return nil, err
		}
		
		var indexes []bson.M
		if err := cursor.All(ctx, &indexes); err != nil {
			return nil, err
		}
		
		// Filter TTL indexes
		var ttlIndexes []map[string]interface{}
		for _, index := range indexes {
			if expireAfterSeconds, exists := index["expireAfterSeconds"]; exists {
				ttlIndexes = append(ttlIndexes, map[string]interface{}{
					"name":               index["name"],
					"key":                index["key"],
					"expireAfterSeconds": expireAfterSeconds,
				})
			}
		}
		
		info[collName] = ttlIndexes
	}
	
	return info, nil
}

// ConfigureTTLIndexes ensures TTL indexes are properly configured
func (tcs *TTLCleanupService) ConfigureTTLIndexes(ctx context.Context) error {
	log.Println("Configuring TTL indexes...")
	
	// Configure messages TTL index (48 hours)
	if err := tcs.ensureMessagesTTLIndex(ctx); err != nil {
		return err
	}
	
	// Configure rooms TTL index (immediate expiration when expires_at is reached)
	if err := tcs.ensureRoomsTTLIndex(ctx); err != nil {
		return err
	}
	
	// Configure user room history TTL index (7 days)
	if err := tcs.ensureUserRoomHistoryTTLIndex(ctx); err != nil {
		return err
	}
	
	log.Println("TTL indexes configured successfully")
	return nil
}

// ensureMessagesTTLIndex ensures the messages collection has proper TTL index
func (tcs *TTLCleanupService) ensureMessagesTTLIndex(ctx context.Context) error {
	collection := tcs.database.Collection("messages")
	
	indexModel := mongo.IndexModel{
		Keys:    bson.D{{Key: "timestamp", Value: 1}},
		Options: options.Index().SetExpireAfterSeconds(172800), // 48 hours
	}
	
	_, err := collection.Indexes().CreateOne(ctx, indexModel)
	return err
}

// ensureRoomsTTLIndex ensures the rooms collection has proper TTL index
func (tcs *TTLCleanupService) ensureRoomsTTLIndex(ctx context.Context) error {
	collection := tcs.database.Collection("rooms")
	
	indexModel := mongo.IndexModel{
		Keys:    bson.D{{Key: "expires_at", Value: 1}},
		Options: options.Index().SetExpireAfterSeconds(0), // Immediate expiration
	}
	
	_, err := collection.Indexes().CreateOne(ctx, indexModel)
	return err
}

// ensureUserRoomHistoryTTLIndex ensures the user room history collection has proper TTL index
func (tcs *TTLCleanupService) ensureUserRoomHistoryTTLIndex(ctx context.Context) error {
	collection := tcs.database.Collection("user_room_history")
	
	indexModel := mongo.IndexModel{
		Keys:    bson.D{{Key: "last_active", Value: 1}},
		Options: options.Index().SetExpireAfterSeconds(604800), // 7 days
	}
	
	_, err := collection.Indexes().CreateOne(ctx, indexModel)
	return err
}