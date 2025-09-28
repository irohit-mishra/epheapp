package main

import (
	"context"
	"log"
	"net/http"

	"hyperlocal-chat-app/config"
	"hyperlocal-chat-app/database"
	"hyperlocal-chat-app/handlers"
	"hyperlocal-chat-app/repository"
	"hyperlocal-chat-app/services"
)

func main() {
	// Load configuration
	cfg := config.Load()
	
	// Print configuration summary
	cfg.PrintConfiguration()
	
	log.Printf("Starting hyperlocal chat app on %s:%s", cfg.Server.Host, cfg.Server.Port)
	log.Printf("Database: %s", cfg.Database.Database)
	
	// Initialize database connection
	dbManager := database.NewManager(cfg)
	if err := dbManager.Initialize(); err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	defer dbManager.Close()
	
	log.Println("Database connection established successfully")
	
	// Initialize repositories
	userRepo := repository.NewUserRepository(dbManager.DB.Database)
	roomRepo := repository.NewRoomRepository(dbManager.DB.Database)
	messageRepo := repository.NewMessageRepository(dbManager.DB.Database)
	
	// Initialize services
	userService := services.NewUserService(userRepo)
	locationService := services.NewLocationServiceWithoutRepo()
	roomService := services.NewRoomService(roomRepo, userRepo, locationService)
	messageService := services.NewMessageService(messageRepo, roomService, userService)
	
	// Initialize router with handlers first to get WebSocket hub
	router := handlers.NewRouter(userService, roomService, messageService)
	websocketHandler := router.GetWebSocketHandler()
	
	// Initialize background services with configuration
	expirationConfig := services.ExpirationServiceConfig{
		CheckInterval: cfg.Services.ExpirationCheckInterval,
		CleanupDelay:  cfg.Services.ExpirationCleanupDelay,
	}
	expirationService := services.NewExpirationService(
		roomService, 
		messageService, 
		websocketHandler.GetHub(),
		expirationConfig,
	)
	
	ttlCleanupConfig := services.TTLCleanupConfig{
		VerificationInterval: cfg.Services.TTLVerificationInterval,
	}
	ttlCleanupService := services.NewTTLCleanupService(
		dbManager.DB.Database, 
		messageService,
		ttlCleanupConfig,
	)
	
	// Initialize shutdown manager with configured timeout
	shutdownManager := services.NewShutdownManager(cfg.Services.ShutdownTimeout)
	shutdownManager.RegisterExpirationService(expirationService)
	shutdownManager.RegisterTTLCleanupService(ttlCleanupService)
	
	// Register WebSocket hub with shutdown manager
	if websocketHandler != nil {
		shutdownManager.RegisterWebSocketHub(websocketHandler.GetHub())
	}
	
	// Set up routes
	engine := router.SetupRoutes()
	
	// Create HTTP server with configuration
	server := &http.Server{
		Addr:           cfg.GetServerAddress(),
		Handler:        engine,
		ReadTimeout:    cfg.Server.ReadTimeout,
		WriteTimeout:   cfg.Server.WriteTimeout,
		IdleTimeout:    cfg.Server.IdleTimeout,
		MaxHeaderBytes: cfg.Server.MaxHeaderBytes,
	}
	
	// Start background services
	if err := shutdownManager.StartServices(); err != nil {
		log.Fatalf("Failed to start background services: %v", err)
	}
	
	// Start server in a goroutine
	go func() {
		log.Printf("Server starting on %s (environment: %s)", server.Addr, cfg.Server.Environment)
		
		var err error
		if cfg.Security.EnableHTTPS {
			log.Printf("Starting HTTPS server with cert: %s, key: %s", cfg.Security.CertFile, cfg.Security.KeyFile)
			err = server.ListenAndServeTLS(cfg.Security.CertFile, cfg.Security.KeyFile)
		} else {
			err = server.ListenAndServe()
		}
		
		if err != nil && err != http.ErrServerClosed {
			log.Fatalf("Failed to start server: %v", err)
		}
	}()
	
	log.Println("Server started successfully")
	
	// Wait for shutdown signal in a separate goroutine
	go func() {
		shutdownManager.WaitForShutdown()
		
		// Graceful shutdown of HTTP server
		log.Println("Shutting down HTTP server...")
		ctx, cancel := context.WithTimeout(context.Background(), cfg.Services.ShutdownTimeout)
		defer cancel()
		
		if err := server.Shutdown(ctx); err != nil {
			log.Printf("Server forced to shutdown: %v", err)
		} else {
			log.Println("HTTP server shut down gracefully")
		}
	}()
	
	// Block main goroutine until shutdown is complete
	select {}
}