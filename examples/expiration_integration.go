package main

import (
	"context"
	"log"
	"time"

	"go.mongodb.org/mongo-driver/mongo"

	"hyperlocal-chat-app/database"
	"hyperlocal-chat-app/services"
)

// This example demonstrates how to integrate the room expiration and TTL cleanup services
// into the main application

func main() {
	// Initialize database connection
	db, err := database.NewDB("mongodb://localhost:27017", "hyperlocal_chat_example")
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	// Initialize database indexes (including TTL indexes)
	ctx := context.Background()
	if err := db.InitializeIndexes(ctx); err != nil {
		log.Fatalf("Failed to initialize database indexes: %v", err)
	}

	// Create service dependencies (these would be your actual service instances)
	roomService := createRoomService(db) // Your actual room service
	messageService := createMessageService(db) // Your actual message service
	hub := createWebSocketHub() // Your actual WebSocket hub

	// Create expiration service
	expirationConfig := services.DefaultExpirationConfig()
	expirationService := services.NewExpirationService(
		roomService,
		messageService,
		hub,
		expirationConfig,
	)

	// Create TTL cleanup service
	ttlConfig := services.DefaultTTLCleanupConfig()
	ttlCleanupService := services.NewTTLCleanupService(
		db.Database,
		messageService,
		ttlConfig,
	)

	// Create shutdown manager
	shutdownManager := services.NewShutdownManager(30 * time.Second)
	
	// Register services with shutdown manager
	shutdownManager.RegisterExpirationService(expirationService)
	shutdownManager.RegisterTTLCleanupService(ttlCleanupService)
	shutdownManager.RegisterWebSocketHub(hub)

	// Start all services
	if err := shutdownManager.StartServices(); err != nil {
		log.Fatalf("Failed to start services: %v", err)
	}

	log.Println("Room expiration and cleanup system started successfully")
	log.Println("Services running:")
	
	// Display service status
	status := shutdownManager.GetStatus()
	log.Printf("Service status: %+v", status)

	// Wait for shutdown signal
	log.Println("Waiting for shutdown signal...")
	shutdownManager.WaitForShutdown()

	log.Println("Application terminated")
}

// Mock service creation functions (replace with your actual implementations)
func createRoomService(db *database.DB) services.RoomServiceInterface {
	// Return your actual room service instance
	// This is just a placeholder
	return nil
}

func createMessageService(db *database.DB) services.MessageServiceInterface {
	// Return your actual message service instance
	// This is just a placeholder
	return nil
}

func createWebSocketHub() services.WebSocketHubInterface {
	// Return your actual WebSocket hub instance
	// This is just a placeholder
	return nil
}

// Example of manual operations you can perform

func performManualOperations(
	expirationService *services.ExpirationService,
	ttlCleanupService *services.TTLCleanupService,
) {
	// Manually process expired rooms
	if err := expirationService.ProcessExpiredRoomsNow(); err != nil {
		log.Printf("Failed to process expired rooms: %v", err)
	}

	// Manually perform TTL cleanup
	if err := ttlCleanupService.PerformManualCleanup(); err != nil {
		log.Printf("Failed to perform manual cleanup: %v", err)
	}

	// Get service statistics
	expirationStats := expirationService.GetStats()
	log.Printf("Expiration service stats: %+v", expirationStats)

	ttlStats := ttlCleanupService.GetStats()
	log.Printf("TTL cleanup service stats: %+v", ttlStats)

	// Health checks
	if err := expirationService.HealthCheck(); err != nil {
		log.Printf("Expiration service health check failed: %v", err)
	} else {
		log.Println("Expiration service is healthy")
	}

	if err := ttlCleanupService.HealthCheck(); err != nil {
		log.Printf("TTL cleanup service health check failed: %v", err)
	} else {
		log.Println("TTL cleanup service is healthy")
	}
}

// Example of configuring TTL indexes
func configureTTLIndexes(ttlCleanupService *services.TTLCleanupService) {
	ctx := context.Background()

	// Configure TTL indexes
	if err := ttlCleanupService.ConfigureTTLIndexes(ctx); err != nil {
		log.Printf("Failed to configure TTL indexes: %v", err)
		return
	}

	// Get TTL index information
	indexInfo, err := ttlCleanupService.GetTTLIndexInfo(ctx)
	if err != nil {
		log.Printf("Failed to get TTL index info: %v", err)
		return
	}

	log.Printf("TTL index information: %+v", indexInfo)
}

// Example of custom configuration
func createCustomConfiguration() (services.ExpirationServiceConfig, services.TTLCleanupConfig) {
	// Custom expiration service configuration
	expirationConfig := services.ExpirationServiceConfig{
		CheckInterval: 30 * time.Second, // Check every 30 seconds
		CleanupDelay:  2 * time.Minute,  // Wait 2 minutes before cleanup
	}

	// Custom TTL cleanup service configuration
	ttlConfig := services.TTLCleanupConfig{
		VerificationInterval: 15 * time.Minute, // Verify every 15 minutes
	}

	return expirationConfig, ttlConfig
}

// Example of monitoring service health
func monitorServiceHealth(shutdownManager *services.ShutdownManager) {
	ticker := time.NewTicker(5 * time.Minute)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			status := shutdownManager.GetStatus()
			log.Printf("Service health status: %+v", status)

			// Check if any services are not running
			services := status["services"].(map[string]bool)
			for serviceName, isRunning := range services {
				if !isRunning {
					log.Printf("WARNING: Service %s is not running", serviceName)
				}
			}
		}
	}
}