package services

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"go.mongodb.org/mongo-driver/bson/primitive"

	"hyperlocal-chat-app/models"
)

// Performance and load tests for services

func TestUserService_ConcurrentUserGeneration(t *testing.T) {
	mockRepo := newMockUserRepository()
	service := NewUserService(mockRepo)

	location, _ := models.NewGeoPoint(-122.4194, 37.7749)
	numGoroutines := 100
	numUsersPerGoroutine := 10

	var wg sync.WaitGroup
	usernames := make(chan string, numGoroutines*numUsersPerGoroutine)
	errors := make(chan error, numGoroutines*numUsersPerGoroutine)

	startTime := time.Now()

	for i := 0; i < numGoroutines; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < numUsersPerGoroutine; j++ {
				user, err := service.GenerateUser(*location)
				if err != nil {
					errors <- err
					return
				}
				usernames <- user.Username
			}
		}()
	}

	wg.Wait()
	close(usernames)
	close(errors)

	duration := time.Since(startTime)
	t.Logf("Generated %d users in %v", numGoroutines*numUsersPerGoroutine, duration)

	// Check for errors
	errorCount := 0
	for err := range errors {
		t.Errorf("Error generating user: %v", err)
		errorCount++
	}
	assert.Equal(t, 0, errorCount, "Should have no errors")

	// Check for unique usernames
	usernameSet := make(map[string]bool)
	duplicateCount := 0
	for username := range usernames {
		if usernameSet[username] {
			duplicateCount++
		}
		usernameSet[username] = true
	}
	assert.Equal(t, 0, duplicateCount, "Should have no duplicate usernames")

	// Performance assertion - should complete within reasonable time
	assert.Less(t, duration, 10*time.Second, "Should complete within 10 seconds")
}

func TestLocationService_ConcurrentDistanceCalculations(t *testing.T) {
	service := NewLocationServiceWithoutRepo()

	point1, _ := models.NewGeoPoint(-122.4194, 37.7749) // San Francisco
	point2, _ := models.NewGeoPoint(-74.0060, 40.7128)  // New York

	numGoroutines := 100
	calculationsPerGoroutine := 1000

	var wg sync.WaitGroup
	results := make(chan float64, numGoroutines*calculationsPerGoroutine)

	startTime := time.Now()

	for i := 0; i < numGoroutines; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < calculationsPerGoroutine; j++ {
				distance := service.CalculateDistance(*point1, *point2)
				results <- distance
			}
		}()
	}

	wg.Wait()
	close(results)

	duration := time.Since(startTime)
	totalCalculations := numGoroutines * calculationsPerGoroutine
	t.Logf("Performed %d distance calculations in %v", totalCalculations, duration)

	// Verify all results are consistent
	expectedDistance := service.CalculateDistance(*point1, *point2)
	for distance := range results {
		assert.InDelta(t, expectedDistance, distance, 0.1, "Distance calculations should be consistent")
	}

	// Performance assertion
	calculationsPerSecond := float64(totalCalculations) / duration.Seconds()
	t.Logf("Performance: %.0f calculations per second", calculationsPerSecond)
	assert.Greater(t, calculationsPerSecond, 10000.0, "Should perform at least 10,000 calculations per second")
}

func TestRoomService_ConcurrentRoomOperations(t *testing.T) {
	mockRoomRepo := &mockRoomRepository{rooms: []*models.Room{}}
	mockUserRepo := newMockUserRepository()
	locationService := NewLocationServiceWithoutRepo()
	service := NewRoomService(mockRoomRepo, mockUserRepo, locationService)

	location, _ := models.NewGeoPoint(-122.4194, 37.7749)
	numGoroutines := 50
	operationsPerGoroutine := 20

	var wg sync.WaitGroup
	roomIDs := make(chan string, numGoroutines*operationsPerGoroutine)
	errors := make(chan error, numGoroutines*operationsPerGoroutine)

	startTime := time.Now()

	for i := 0; i < numGoroutines; i++ {
		wg.Add(1)
		go func(goroutineID int) {
			defer wg.Done()
			for j := 0; j < operationsPerGoroutine; j++ {
				// Generate unique room ID for this test
				roomID, err := service.generateRoomID()
				if err != nil {
					errors <- err
					return
				}
				roomIDs <- roomID
			}
		}(i)
	}

	wg.Wait()
	close(roomIDs)
	close(errors)

	duration := time.Since(startTime)
	totalOperations := numGoroutines * operationsPerGoroutine
	t.Logf("Generated %d room IDs in %v", totalOperations, duration)

	// Check for errors
	errorCount := 0
	for err := range errors {
		t.Errorf("Error in room operation: %v", err)
		errorCount++
	}
	assert.Equal(t, 0, errorCount, "Should have no errors")

	// Check for unique room IDs
	roomIDSet := make(map[string]bool)
	duplicateCount := 0
	for roomID := range roomIDs {
		if roomIDSet[roomID] {
			duplicateCount++
		}
		roomIDSet[roomID] = true
	}
	assert.Equal(t, 0, duplicateCount, "Should have no duplicate room IDs")

	// Performance assertion
	assert.Less(t, duration, 5*time.Second, "Should complete within 5 seconds")
}

func TestMessageService_ConcurrentMessageSaving(t *testing.T) {
	mockRepo := &MockMessageRepository{}
	mockRoomService := &MockRoomService{}
	mockUserService := &MockUserService{}

	service := NewMessageService(mockRepo, mockRoomService, mockUserService)

	// Test data
	testRoom := &models.Room{
		ID:        primitive.NewObjectID(),
		RoomID:    "123456",
		Name:      "Test Room",
		Mode:      models.Interactive,
		IsActive:  true,
		ExpiresAt: time.Now().Add(1 * time.Hour),
	}

	numGoroutines := 20
	messagesPerGoroutine := 50
	totalMessages := numGoroutines * messagesPerGoroutine

	// Set up mocks
	mockRoomService.On("GetRoom", "123456").Return(testRoom, nil)
	for i := 0; i < totalMessages; i++ {
		mockMessage := &models.Message{
			ID:        primitive.NewObjectID(),
			RoomID:    "123456",
			UserID:    "user123",
			Username:  "testuser",
			Content:   "Test message",
			Timestamp: time.Now(),
		}
		mockRepo.On("SaveMessage", context.Background(), mockMessage).Return(nil).Once()
	}

	var wg sync.WaitGroup
	errors := make(chan error, totalMessages)

	startTime := time.Now()

	for i := 0; i < numGoroutines; i++ {
		wg.Add(1)
		go func(goroutineID int) {
			defer wg.Done()
			for j := 0; j < messagesPerGoroutine; j++ {
				_, err := service.SaveMessage(context.Background(), "123456", "user123", "testuser", "Test message")
				if err != nil {
					errors <- err
				}
			}
		}(i)
	}

	wg.Wait()
	close(errors)

	duration := time.Since(startTime)
	t.Logf("Saved %d messages in %v", totalMessages, duration)

	// Check for errors
	errorCount := 0
	for err := range errors {
		t.Errorf("Error saving message: %v", err)
		errorCount++
	}
	assert.Equal(t, 0, errorCount, "Should have no errors")

	// Performance assertion
	messagesPerSecond := float64(totalMessages) / duration.Seconds()
	t.Logf("Performance: %.0f messages per second", messagesPerSecond)
	assert.Greater(t, messagesPerSecond, 100.0, "Should save at least 100 messages per second")

	mockRepo.AssertExpectations(t)
	mockRoomService.AssertExpectations(t)
}

func TestLocationService_GeospatialQueryPerformance(t *testing.T) {
	// Create rooms at various locations
	rooms := make([]*models.Room, 1000)
	for i := 0; i < 1000; i++ {
		// Generate random coordinates around San Francisco
		longitude := -122.4194 + (float64(i%100)-50)/1000.0
		latitude := 37.7749 + (float64(i/100)-5)/1000.0
		location, _ := models.NewGeoPoint(longitude, latitude)
		
		rooms[i] = &models.Room{
			ID:       primitive.NewObjectID(),
			RoomID:   fmt.Sprintf("%06d", i),
			Name:     fmt.Sprintf("Room %d", i),
			Location: *location,
			IsActive: true,
			ExpiresAt: time.Now().Add(1 * time.Hour),
		}
	}

	mockRepo := &mockRoomRepository{rooms: rooms}
	service := NewLocationService(mockRepo)

	queryLocation, _ := models.NewGeoPoint(-122.4194, 37.7749)
	numQueries := 100

	startTime := time.Now()

	for i := 0; i < numQueries; i++ {
		_, err := service.FindNearbyRooms(*queryLocation, 1000)
		assert.NoError(t, err)
	}

	duration := time.Since(startTime)
	t.Logf("Performed %d geospatial queries in %v", numQueries, duration)

	// Performance assertion
	queriesPerSecond := float64(numQueries) / duration.Seconds()
	t.Logf("Performance: %.0f queries per second", queriesPerSecond)
	assert.Greater(t, queriesPerSecond, 10.0, "Should perform at least 10 queries per second")
}

func TestExpirationService_PerformanceUnderLoad(t *testing.T) {
	mockRoomService := &MockRoomServiceForExpiration{}
	mockMessageService := &MockMessageServiceForExpiration{}
	mockHub := &MockWebSocketHub{}

	config := ExpirationServiceConfig{
		CheckInterval: 100 * time.Millisecond,
		CleanupDelay:  50 * time.Millisecond,
	}

	service := NewExpirationService(mockRoomService, mockMessageService, mockHub, config)

	// Create many expired rooms
	numExpiredRooms := 100
	expiredRooms := make([]*models.Room, numExpiredRooms)
	for i := 0; i < numExpiredRooms; i++ {
		expiredRooms[i] = &models.Room{
			ID:        primitive.NewObjectID(),
			RoomID:    fmt.Sprintf("%06d", i),
			Name:      fmt.Sprintf("Expired Room %d", i),
			IsActive:  true,
			ExpiresAt: time.Now().Add(-1 * time.Hour),
		}
	}

	// Set up mocks
	mockRoomService.On("GetExpiredRooms").Return(expiredRooms, nil)
	for i := 0; i < numExpiredRooms; i++ {
		roomID := fmt.Sprintf("%06d", i)
		mockRoomService.On("ExpireRoom", roomID).Return(nil)
		mockHub.On("GetRoomClientCount", roomID).Return(0)
		mockMessageService.On("DeleteRoomMessages", context.Background(), roomID).Return(nil)
	}

	startTime := time.Now()

	// Process expired rooms
	err := service.ProcessExpiredRoomsNow()
	assert.NoError(t, err)

	// Wait for cleanup to complete
	time.Sleep(200 * time.Millisecond)

	duration := time.Since(startTime)
	t.Logf("Processed %d expired rooms in %v", numExpiredRooms, duration)

	// Performance assertion
	roomsPerSecond := float64(numExpiredRooms) / duration.Seconds()
	t.Logf("Performance: %.0f rooms per second", roomsPerSecond)
	assert.Greater(t, roomsPerSecond, 50.0, "Should process at least 50 rooms per second")

	mockRoomService.AssertExpectations(t)
	mockMessageService.AssertExpectations(t)
	mockHub.AssertExpectations(t)
}

// Benchmark tests
func BenchmarkUserService_GenerateUser(b *testing.B) {
	mockRepo := newMockUserRepository()
	service := NewUserService(mockRepo)
	location, _ := models.NewGeoPoint(-122.4194, 37.7749)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := service.GenerateUser(*location)
		if err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkLocationService_CalculateDistance(b *testing.B) {
	service := NewLocationServiceWithoutRepo()
	point1, _ := models.NewGeoPoint(-122.4194, 37.7749)
	point2, _ := models.NewGeoPoint(-74.0060, 40.7128)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		service.CalculateDistance(*point1, *point2)
	}
}

func BenchmarkRoomService_GenerateRoomID(b *testing.B) {
	mockRoomRepo := &mockRoomRepository{rooms: []*models.Room{}}
	mockUserRepo := newMockUserRepository()
	locationService := NewLocationServiceWithoutRepo()
	service := NewRoomService(mockRoomRepo, mockUserRepo, locationService)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := service.generateRoomID()
		if err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkLocationService_IsWithinRadius(b *testing.B) {
	service := NewLocationServiceWithoutRepo()
	userLocation, _ := models.NewGeoPoint(-122.4194, 37.7749)
	roomLocation, _ := models.NewGeoPoint(-122.4184, 37.7759)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		service.IsWithinRadius(*userLocation, *roomLocation, 1000)
	}
}

// Helper function for fmt.Sprintf
import "fmt"