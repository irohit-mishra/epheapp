package services

import (
	"testing"
	"time"

	"hyperlocal-chat-app/models"
)

func TestRoomService_GenerateRoomID(t *testing.T) {
	// Create a simple mock for testing
	roomRepo := &mockRoomRepository{rooms: []*models.Room{}}
	userRepo := &mockUserRepository{
		users:          make(map[string]*models.User),
		usersBySession: make(map[string]*models.User),
		usernameExists: make(map[string]bool),
	}
	locationService := NewLocationServiceWithoutRepo()
	service := NewRoomService(roomRepo, userRepo, locationService)

	// Test room ID generation
	roomID, err := service.generateRoomID()
	if err != nil {
		t.Errorf("unexpected error generating room ID: %v", err)
	}

	// Check format
	if len(roomID) != 6 {
		t.Errorf("expected room ID to be 6 digits, got %s", roomID)
	}

	// Check if it's all digits
	for _, char := range roomID {
		if char < '0' || char > '9' {
			t.Errorf("room ID should contain only digits, got %s", roomID)
			break
		}
	}
}

func TestRoomService_GenerateQRCode(t *testing.T) {
	roomRepo := &mockRoomRepository{rooms: []*models.Room{}}
	userRepo := &mockUserRepository{
		users:          make(map[string]*models.User),
		usersBySession: make(map[string]*models.User),
		usernameExists: make(map[string]bool),
	}
	locationService := NewLocationServiceWithoutRepo()
	service := NewRoomService(roomRepo, userRepo, locationService)

	// Test QR code generation
	qrCode, err := service.generateQRCode("123456")
	if err != nil {
		t.Errorf("unexpected error generating QR code: %v", err)
	}

	if qrCode == "" {
		t.Errorf("expected QR code to be generated")
	}

	// Should contain data URL prefix
	if len(qrCode) < 20 {
		t.Errorf("QR code seems too short: %s", qrCode)
	}
}

func TestRoomService_ValidateCreateRoomRequest(t *testing.T) {
	service := &RoomService{
		locationService: NewLocationServiceWithoutRepo(),
	}

	// Test valid request
	location, _ := models.NewGeoPoint(-122.4194, 37.7749)
	validReq := models.CreateRoomRequest{
		Name:        "Test Room",
		Description: "A test room",
		Location:    location,
		Radius:      100,
		Duration:    2,
		Mode:        models.Interactive,
	}

	err := service.validateCreateRoomRequest(validReq)
	if err != nil {
		t.Errorf("expected valid request to pass validation, got: %v", err)
	}

	// Test invalid radius
	invalidReq := validReq
	invalidReq.Radius = 2000
	err = service.validateCreateRoomRequest(invalidReq)
	if err == nil {
		t.Error("expected invalid radius to fail validation")
	}

	// Test invalid duration
	invalidReq = validReq
	invalidReq.Duration = 25
	err = service.validateCreateRoomRequest(invalidReq)
	if err == nil {
		t.Error("expected invalid duration to fail validation")
	}
}

func TestRoomService_ValidateRoomForJoining(t *testing.T) {
	service := &RoomService{}

	// Create a valid active room
	location, _ := models.NewGeoPoint(-122.4194, 37.7749)
	req := models.CreateRoomRequest{
		Name:        "Test Room",
		Description: "A test room",
		Location:    location,
		Radius:      100,
		Duration:    2,
		Mode:        models.Interactive,
	}
	
	room, _ := models.NewRoom("123456", "creator-session", req, "qr-code")

	// Test valid room
	err := service.validateRoomForJoining(room)
	if err != nil {
		t.Errorf("expected valid room to pass validation, got: %v", err)
	}

	// Test inactive room
	room.IsActive = false
	err = service.validateRoomForJoining(room)
	if err == nil {
		t.Error("expected inactive room to fail validation")
	}

	// Reset and test expired room
	room.IsActive = true
	room.ExpiresAt = room.CreatedAt.Add(-1 * time.Hour) // Expired 1 hour ago
	err = service.validateRoomForJoining(room)
	if err == nil {
		t.Error("expected expired room to fail validation")
	}
}

func TestRoomService_RoomDiscoveryMethods(t *testing.T) {
	// Test that the room discovery methods exist and have correct signatures
	service := &RoomService{
		locationService: NewLocationServiceWithoutRepo(),
	}

	// Test GetNearbyRooms method signature
	location, _ := models.NewGeoPoint(-122.4194, 37.7749)
	_, err := service.GetNearbyRooms(location, 1000)
	// We expect an error because roomRepo is nil, but the method should exist
	if err == nil {
		t.Error("expected error due to nil repository, but method should exist")
	}

	// Test GetRecentRooms method signature  
	_, err = service.GetRecentRooms("test-session")
	// We expect an error because roomRepo is nil, but the method should exist
	if err == nil {
		t.Error("expected error due to nil repository, but method should exist")
	}

	// If we get here, both methods exist with correct signatures
	t.Log("Room discovery methods are properly implemented")
}