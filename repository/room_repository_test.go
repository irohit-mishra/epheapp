package repository

import (
	"context"
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"

	"hyperlocal-chat-app/models"
)

// setupRoomTestDB creates a test database connection for room tests
func setupRoomTestDB(t *testing.T) (*mongo.Database, func()) {
	// Use a test database
	client, err := mongo.Connect(context.Background(), options.Client().ApplyURI("mongodb://localhost:27017"))
	if err != nil {
		t.Skip("MongoDB not available for testing")
	}

	db := client.Database("hyperlocal_test_" + primitive.NewObjectID().Hex())

	// Create geospatial index for testing
	_, err = db.Collection("rooms").Indexes().CreateOne(context.Background(), mongo.IndexModel{
		Keys: map[string]interface{}{
			"location": "2dsphere",
		},
	})
	if err != nil {
		t.Fatalf("Failed to create geospatial index: %v", err)
	}

	cleanup := func() {
		db.Drop(context.Background())
		client.Disconnect(context.Background())
	}

	return db, cleanup
}

func TestRoomRepository_Create(t *testing.T) {
	db, cleanup := setupRoomTestDB(t)
	defer cleanup()

	repo := NewRoomRepository(db)

	location, _ := models.NewGeoPoint(-122.4194, 37.7749)
	room := &models.Room{
		RoomID:      "123456",
		Name:        "Test Room",
		Description: "A test room",
		CreatorID:   "user123",
		Location:    *location,
		Radius:      500,
		Duration:    2,
		Mode:        models.Interactive,
		QRCode:      "test-qr-code",
		Participants: []string{"user123"},
		CreatedAt:   time.Now(),
		ExpiresAt:   time.Now().Add(2 * time.Hour),
		IsActive:    true,
	}

	err := repo.Create(room)
	if err != nil {
		t.Fatalf("Failed to create room: %v", err)
	}

	if room.ID.IsZero() {
		t.Error("Room ID should be set after creation")
	}
}

func TestRoomRepository_GetByRoomID(t *testing.T) {
	db, cleanup := setupRoomTestDB(t)
	defer cleanup()

	repo := NewRoomRepository(db)

	location, _ := models.NewGeoPoint(-122.4194, 37.7749)
	room := &models.Room{
		RoomID:      "123456",
		Name:        "Test Room",
		Location:    *location,
		Radius:      500,
		IsActive:    true,
		ExpiresAt:   time.Now().Add(2 * time.Hour),
	}

	err := repo.Create(room)
	if err != nil {
		t.Fatalf("Failed to create room: %v", err)
	}

	retrieved, err := repo.GetByRoomID("123456")
	if err != nil {
		t.Fatalf("Failed to get room by ID: %v", err)
	}

	if retrieved == nil {
		t.Fatal("Retrieved room should not be nil")
	}

	if retrieved.RoomID != "123456" {
		t.Errorf("Expected room ID 123456, got %s", retrieved.RoomID)
	}
}

func TestRoomRepository_FindNearbyRooms(t *testing.T) {
	db, cleanup := setupRoomTestDB(t)
	defer cleanup()

	repo := NewRoomRepository(db)

	// Create test rooms at different locations
	sanFrancisco, _ := models.NewGeoPoint(-122.4194, 37.7749)
	paloAlto, _ := models.NewGeoPoint(-122.0822, 37.4220)
	newYork, _ := models.NewGeoPoint(-74.0060, 40.7128)

	rooms := []*models.Room{
		{
			RoomID:    "SF001",
			Name:      "San Francisco Room",
			Location:  *sanFrancisco,
			Radius:    500,
			IsActive:  true,
			ExpiresAt: time.Now().Add(2 * time.Hour),
		},
		{
			RoomID:    "PA001",
			Name:      "Palo Alto Room",
			Location:  *paloAlto,
			Radius:    500,
			IsActive:  true,
			ExpiresAt: time.Now().Add(2 * time.Hour),
		},
		{
			RoomID:    "NY001",
			Name:      "New York Room",
			Location:  *newYork,
			Radius:    500,
			IsActive:  true,
			ExpiresAt: time.Now().Add(2 * time.Hour),
		},
		{
			RoomID:    "SF002",
			Name:      "Expired SF Room",
			Location:  *sanFrancisco,
			Radius:    500,
			IsActive:  true,
			ExpiresAt: time.Now().Add(-1 * time.Hour), // Expired
		},
	}

	// Insert all test rooms
	for _, room := range rooms {
		err := repo.Create(room)
		if err != nil {
			t.Fatalf("Failed to create room %s: %v", room.RoomID, err)
		}
	}

	// Test finding nearby rooms from San Francisco
	nearbyRooms, err := repo.FindNearbyRooms(*sanFrancisco, 60000) // 60km radius
	if err != nil {
		t.Fatalf("Failed to find nearby rooms: %v", err)
	}

	// Should find SF001 and PA001 (both active and within range), but not NY001 (too far) or SF002 (expired)
	if len(nearbyRooms) != 2 {
		t.Errorf("Expected 2 nearby rooms, got %d", len(nearbyRooms))
	}

	// Verify the rooms are sorted by distance (SF001 should be first)
	if len(nearbyRooms) > 0 && nearbyRooms[0].RoomID != "SF001" {
		t.Errorf("Expected first room to be SF001, got %s", nearbyRooms[0].RoomID)
	}
}

func TestRoomRepository_FindNearbyRooms_SmallRadius(t *testing.T) {
	db, cleanup := setupRoomTestDB(t)
	defer cleanup()

	repo := NewRoomRepository(db)

	sanFrancisco, _ := models.NewGeoPoint(-122.4194, 37.7749)
	paloAlto, _ := models.NewGeoPoint(-122.0822, 37.4220)

	rooms := []*models.Room{
		{
			RoomID:    "SF001",
			Name:      "San Francisco Room",
			Location:  *sanFrancisco,
			Radius:    500,
			IsActive:  true,
			ExpiresAt: time.Now().Add(2 * time.Hour),
		},
		{
			RoomID:    "PA001",
			Name:      "Palo Alto Room",
			Location:  *paloAlto,
			Radius:    500,
			IsActive:  true,
			ExpiresAt: time.Now().Add(2 * time.Hour),
		},
	}

	for _, room := range rooms {
		err := repo.Create(room)
		if err != nil {
			t.Fatalf("Failed to create room %s: %v", room.RoomID, err)
		}
	}

	// Test with small radius - should only find SF001
	nearbyRooms, err := repo.FindNearbyRooms(*sanFrancisco, 1000) // 1km radius
	if err != nil {
		t.Fatalf("Failed to find nearby rooms: %v", err)
	}

	if len(nearbyRooms) != 1 {
		t.Errorf("Expected 1 nearby room, got %d", len(nearbyRooms))
	}

	if len(nearbyRooms) > 0 && nearbyRooms[0].RoomID != "SF001" {
		t.Errorf("Expected room SF001, got %s", nearbyRooms[0].RoomID)
	}
}

func TestRoomRepository_AddRemoveParticipant(t *testing.T) {
	db, cleanup := setupRoomTestDB(t)
	defer cleanup()

	repo := NewRoomRepository(db)

	location, _ := models.NewGeoPoint(-122.4194, 37.7749)
	room := &models.Room{
		RoomID:       "123456",
		Name:         "Test Room",
		Location:     *location,
		Participants: []string{"user1"},
		IsActive:     true,
		ExpiresAt:    time.Now().Add(2 * time.Hour),
	}

	err := repo.Create(room)
	if err != nil {
		t.Fatalf("Failed to create room: %v", err)
	}

	// Add participant
	err = repo.AddParticipant("123456", "user2")
	if err != nil {
		t.Fatalf("Failed to add participant: %v", err)
	}

	// Verify participant was added
	retrieved, err := repo.GetByRoomID("123456")
	if err != nil {
		t.Fatalf("Failed to get room: %v", err)
	}

	if len(retrieved.Participants) != 2 {
		t.Errorf("Expected 2 participants, got %d", len(retrieved.Participants))
	}

	// Remove participant
	err = repo.RemoveParticipant("123456", "user2")
	if err != nil {
		t.Fatalf("Failed to remove participant: %v", err)
	}

	// Verify participant was removed
	retrieved, err = repo.GetByRoomID("123456")
	if err != nil {
		t.Fatalf("Failed to get room: %v", err)
	}

	if len(retrieved.Participants) != 1 {
		t.Errorf("Expected 1 participant, got %d", len(retrieved.Participants))
	}
}

func TestRoomRepository_GetRoomsByParticipant(t *testing.T) {
	db, cleanup := setupRoomTestDB(t)
	defer cleanup()

	repo := NewRoomRepository(db)

	location, _ := models.NewGeoPoint(-122.4194, 37.7749)

	rooms := []*models.Room{
		{
			RoomID:       "ROOM1",
			Name:         "Room 1",
			Location:     *location,
			Participants: []string{"user1", "user2"},
			IsActive:     true,
			ExpiresAt:    time.Now().Add(2 * time.Hour),
		},
		{
			RoomID:       "ROOM2",
			Name:         "Room 2",
			Location:     *location,
			Participants: []string{"user1"},
			IsActive:     true,
			ExpiresAt:    time.Now().Add(2 * time.Hour),
		},
		{
			RoomID:       "ROOM3",
			Name:         "Room 3",
			Location:     *location,
			Participants: []string{"user2"},
			IsActive:     true,
			ExpiresAt:    time.Now().Add(-1 * time.Hour), // Expired
		},
	}

	for _, room := range rooms {
		err := repo.Create(room)
		if err != nil {
			t.Fatalf("Failed to create room %s: %v", room.RoomID, err)
		}
	}

	// Get rooms for user1 - should find ROOM1 and ROOM2 (both active)
	userRooms, err := repo.GetRoomsByParticipant("user1")
	if err != nil {
		t.Fatalf("Failed to get rooms by participant: %v", err)
	}

	if len(userRooms) != 2 {
		t.Errorf("Expected 2 rooms for user1, got %d", len(userRooms))
	}

	// Get rooms for user2 - should find only ROOM1 (ROOM3 is expired)
	userRooms, err = repo.GetRoomsByParticipant("user2")
	if err != nil {
		t.Fatalf("Failed to get rooms by participant: %v", err)
	}

	if len(userRooms) != 1 {
		t.Errorf("Expected 1 room for user2, got %d", len(userRooms))
	}

	if len(userRooms) > 0 && userRooms[0].RoomID != "ROOM1" {
		t.Errorf("Expected ROOM1 for user2, got %s", userRooms[0].RoomID)
	}
}

func TestRoomRepository_FindExpiredRooms(t *testing.T) {
	db, cleanup := setupRoomTestDB(t)
	defer cleanup()

	repo := NewRoomRepository(db)

	location, _ := models.NewGeoPoint(-122.4194, 37.7749)

	rooms := []*models.Room{
		{
			RoomID:    "ACTIVE1",
			Name:      "Active Room 1",
			Location:  *location,
			IsActive:  true,
			ExpiresAt: time.Now().Add(2 * time.Hour),
		},
		{
			RoomID:    "EXPIRED1",
			Name:      "Expired Room 1",
			Location:  *location,
			IsActive:  true,
			ExpiresAt: time.Now().Add(-1 * time.Hour),
		},
		{
			RoomID:    "EXPIRED2",
			Name:      "Expired Room 2",
			Location:  *location,
			IsActive:  true,
			ExpiresAt: time.Now().Add(-2 * time.Hour),
		},
	}

	for _, room := range rooms {
		err := repo.Create(room)
		if err != nil {
			t.Fatalf("Failed to create room %s: %v", room.RoomID, err)
		}
	}

	expiredRooms, err := repo.FindExpiredRooms()
	if err != nil {
		t.Fatalf("Failed to find expired rooms: %v", err)
	}

	if len(expiredRooms) != 2 {
		t.Errorf("Expected 2 expired rooms, got %d", len(expiredRooms))
	}
}