# Room Expiration and Cleanup System

This document describes the room expiration and cleanup system implemented for the hyperlocal chat application.

## Overview

The system consists of two main services that work together to ensure proper cleanup of expired rooms and associated data:

1. **ExpirationService**: Monitors and processes expired rooms
2. **TTLCleanupService**: Monitors and verifies TTL-based data cleanup

## Components

### ExpirationService

The `ExpirationService` is responsible for:

- **Background Monitoring**: Continuously monitors for expired rooms at configurable intervals
- **Participant Notification**: Notifies connected users when their room expires
- **Room Expiration**: Marks expired rooms as inactive in the database
- **Data Cleanup**: Schedules cleanup of associated messages and data after a grace period
- **WebSocket Management**: Disconnects clients from expired rooms

#### Configuration

```go
config := services.ExpirationServiceConfig{
    CheckInterval: 1 * time.Minute,  // How often to check for expired rooms
    CleanupDelay:  5 * time.Minute,  // Grace period before data cleanup
}
```

#### Usage

```go
// Create service
expirationService := services.NewExpirationService(
    roomService,
    messageService,
    webSocketHub,
    config,
)

// Start monitoring
err := expirationService.Start()

// Manual operations
err = expirationService.ProcessExpiredRoomsNow()
stats := expirationService.GetStats()
err = expirationService.HealthCheck()

// Stop service
err = expirationService.Stop()
```

### TTLCleanupService

The `TTLCleanupService` is responsible for:

- **TTL Verification**: Verifies that MongoDB TTL indexes are working correctly
- **Cleanup Monitoring**: Monitors for data that should have been cleaned up automatically
- **Manual Cleanup**: Performs manual cleanup when TTL indexes fail
- **Index Management**: Configures and manages TTL indexes
- **Statistics Tracking**: Tracks cleanup operations and statistics

#### TTL Index Configuration

The system uses the following TTL indexes:

- **Messages**: Expire after 48 hours (`timestamp` field)
- **Rooms**: Expire immediately when `expires_at` is reached
- **User Room History**: Expire after 7 days (`last_active` field)

#### Configuration

```go
config := services.TTLCleanupConfig{
    VerificationInterval: 30 * time.Minute, // How often to verify TTL cleanup
}
```

#### Usage

```go
// Create service
ttlCleanupService := services.NewTTLCleanupService(
    database,
    messageService,
    config,
)

// Start monitoring
err := ttlCleanupService.Start()

// Manual operations
err = ttlCleanupService.PerformManualCleanup()
err = ttlCleanupService.ConfigureTTLIndexes(ctx)
indexInfo, err := ttlCleanupService.GetTTLIndexInfo(ctx)
stats := ttlCleanupService.GetStats()

// Stop service
err = ttlCleanupService.Stop()
```

### ShutdownHandler

The `ShutdownHandler` provides graceful shutdown capabilities:

- **Service Registration**: Manages multiple services for coordinated shutdown
- **Signal Handling**: Listens for OS signals (SIGINT, SIGTERM)
- **Graceful Shutdown**: Shuts down services in reverse order with timeout
- **Final Cleanup**: Performs final cleanup operations before shutdown

#### Usage

```go
// Create shutdown manager
shutdownManager := services.NewShutdownManager(30 * time.Second)

// Register services
shutdownManager.RegisterExpirationService(expirationService)
shutdownManager.RegisterTTLCleanupService(ttlCleanupService)
shutdownManager.RegisterWebSocketHub(webSocketHub)

// Start all services
err := shutdownManager.StartServices()

// Wait for shutdown signal
shutdownManager.WaitForShutdown()
```

## Integration

### Basic Integration

```go
func main() {
    // Initialize database and services
    db := initializeDatabase()
    roomService := createRoomService(db)
    messageService := createMessageService(db)
    hub := createWebSocketHub()

    // Create expiration service
    expirationService := services.NewExpirationService(
        roomService,
        messageService,
        hub,
        services.DefaultExpirationConfig(),
    )

    // Create TTL cleanup service
    ttlCleanupService := services.NewTTLCleanupService(
        db.Database,
        messageService,
        services.DefaultTTLCleanupConfig(),
    )

    // Create shutdown manager
    shutdownManager := services.NewShutdownManager(30 * time.Second)
    shutdownManager.RegisterExpirationService(expirationService)
    shutdownManager.RegisterTTLCleanupService(ttlCleanupService)
    shutdownManager.RegisterWebSocketHub(hub)

    // Start services
    if err := shutdownManager.StartServices(); err != nil {
        log.Fatalf("Failed to start services: %v", err)
    }

    // Wait for shutdown
    shutdownManager.WaitForShutdown()
}
```

### WebSocket Hub Integration

The WebSocket hub must implement the `WebSocketHubInterface`:

```go
type WebSocketHubInterface interface {
    NotifyRoomExpiration(roomID string)
    DisconnectRoomClients(roomID string)
    GetRoomClientCount(roomID string) int
}
```

## Workflow

### Room Expiration Workflow

1. **Detection**: ExpirationService detects expired rooms during periodic checks
2. **Notification**: Connected participants are notified via WebSocket
3. **Database Update**: Room is marked as inactive in the database
4. **Grace Period**: System waits for configured cleanup delay
5. **Cleanup**: Associated messages and data are cleaned up
6. **Disconnection**: Any remaining WebSocket connections are closed

### TTL Cleanup Workflow

1. **Verification**: TTLCleanupService verifies TTL indexes are working
2. **Detection**: Identifies data that should have been cleaned up automatically
3. **Manual Cleanup**: Performs manual cleanup if TTL indexes fail
4. **Monitoring**: Tracks cleanup statistics and performance
5. **Alerting**: Logs warnings when TTL cleanup is not working properly

## Monitoring and Statistics

### Expiration Service Statistics

```go
type ExpirationServiceStats struct {
    IsRunning      bool
    CheckInterval  string
    CleanupDelay   string
}
```

### TTL Cleanup Statistics

```go
type TTLCleanupStats struct {
    LastVerificationTime    time.Time
    ExpiredMessagesFound    int64
    ExpiredRoomsFound       int64
    ExpiredHistoryFound     int64
    TotalVerifications      int64
    LastCleanupTime         time.Time
    ManualCleanupsPerformed int64
}
```

### Health Checks

Both services provide health check methods:

```go
// Check if services are running properly
err := expirationService.HealthCheck()
err := ttlCleanupService.HealthCheck()

// Get overall system status
status := shutdownManager.GetStatus()
```

## Error Handling

The system includes comprehensive error handling:

- **Service Failures**: Services continue operating even if individual operations fail
- **Database Errors**: Graceful handling of database connectivity issues
- **WebSocket Errors**: Proper cleanup when WebSocket operations fail
- **Timeout Handling**: Graceful shutdown with configurable timeouts

## Testing

The system includes comprehensive unit tests:

- **ExpirationService Tests**: `services/expiration_service_test.go`
- **TTLCleanupService Tests**: `services/ttl_cleanup_service_test.go`
- **ShutdownHandler Tests**: `services/shutdown_handler_test.go`

Run tests with:

```bash
go test ./services -run TestExpiration -v
go test ./services -run TestTTLCleanup -v
go test ./services -run TestShutdown -v
```

## Configuration Best Practices

### Production Configuration

```go
// Production settings
expirationConfig := services.ExpirationServiceConfig{
    CheckInterval: 1 * time.Minute,   // Frequent checks
    CleanupDelay:  10 * time.Minute,  // Longer grace period
}

ttlConfig := services.TTLCleanupConfig{
    VerificationInterval: 1 * time.Hour, // Less frequent verification
}
```

### Development Configuration

```go
// Development settings
expirationConfig := services.ExpirationServiceConfig{
    CheckInterval: 10 * time.Second,  // More frequent for testing
    CleanupDelay:  1 * time.Minute,   // Shorter for faster testing
}

ttlConfig := services.TTLCleanupConfig{
    VerificationInterval: 5 * time.Minute, // More frequent verification
}
```

## Troubleshooting

### Common Issues

1. **Services Not Starting**: Check database connectivity and service dependencies
2. **TTL Not Working**: Verify MongoDB version supports TTL indexes
3. **Memory Leaks**: Ensure proper service shutdown and cleanup
4. **Performance Issues**: Adjust check intervals and cleanup delays

### Debugging

Enable debug logging:

```go
log.SetLevel(log.DebugLevel)
```

Check service status:

```go
status := shutdownManager.GetStatus()
log.Printf("Service status: %+v", status)
```

## Requirements Satisfied

This implementation satisfies the following requirements:

- **7.1**: Automatic room expiration when duration limit is reached
- **7.2**: Removal of expired rooms from discovery results
- **7.3**: Disconnection of all participants from expired rooms
- **7.4**: Cleanup of associated chat history after grace period
- **8.5**: Data protection and privacy through automatic cleanup