package models

import (
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

func TestNewRoom(t *testing.T) {
	location, _ := NewGeoPoint(-122.4194, 37.7749)
	
	req := CreateRoomRequest{
		Name:        "Test Room",
		Description: "A test room",
		Location:    location,
		Radius:      100,
		Duration:    2,
		Mode:        Interactive,
	}

	roomID := "123456"
	creatorSessionID := "creator-session"
	qrCode := "qr-code-data"

	room, err := NewRoom(roomID, creatorSessionID, req, qrCode)

	if err != nil {
		t.Fatalf("NewRoom() unexpected error: %v", err)
	}

	if room == nil {
		t.Fatal("NewRoom() should return a non-nil room")
	}

	if room.RoomID != roomID {
		t.Errorf("RoomID = %v, expected %v", room.RoomID, roomID)
	}

	if room.Name != req.Name {
		t.Errorf("Name = %v, expected %v", room.Name, req.Name)
	}

	if room.Description != req.Description {
		t.Errorf("Description = %v, expected %v", room.Description, req.Description)
	}

	if room.CreatorID != creatorSessionID {
		t.Errorf("CreatorID = %v, expected %v", room.CreatorID, creatorSessionID)
	}

	if room.Location != *req.Location {
		t.Errorf("Location = %v, expected %v", room.Location, *req.Location)
	}

	if room.Radius != req.Radius {
		t.Errorf("Radius = %v, expected %v", room.Radius, req.Radius)
	}

	if room.Duration != req.Duration {
		t.Errorf("Duration = %v, expected %v", room.Duration, req.Duration)
	}

	if room.Mode != req.Mode {
		t.Errorf("Mode = %v, expected %v", room.Mode, req.Mode)
	}

	if room.QRCode != qrCode {
		t.Errorf("QRCode = %v, expected %v", room.QRCode, qrCode)
	}

	if len(room.Participants) != 1 {
		t.Errorf("Participants length = %v, expected %v", len(room.Participants), 1)
	}

	if room.Participants[0] != creatorSessionID {
		t.Errorf("First participant = %v, expected %v", room.Participants[0], creatorSessionID)
	}

	if !room.IsActive {
		t.Error("Room should be active when created")
	}

	if room.CreatedAt.IsZero() {
		t.Error("CreatedAt should not be zero")
	}

	if room.ExpiresAt.IsZero() {
		t.Error("ExpiresAt should not be zero")
	}

	// Check that ExpiresAt is approximately Duration hours from CreatedAt
	expectedExpiration := room.CreatedAt.Add(time.Duration(req.Duration) * time.Hour)
	if room.ExpiresAt.Sub(expectedExpiration).Abs() > time.Minute {
		t.Errorf("ExpiresAt = %v, expected approximately %v", room.ExpiresAt, expectedExpiration)
	}

	// Check timestamp is recent (within last second)
	if time.Since(room.CreatedAt) > time.Second {
		t.Error("CreatedAt should be recent")
	}
}

func TestNewRoom_InvalidRequest(t *testing.T) {
	req := CreateRoomRequest{
		Name:        "", // Invalid empty name
		Description: "A test room",
		Location:    nil,
		Radius:      100,
		Duration:    2,
		Mode:        Interactive,
	}

	roomID := "123456"
	creatorSessionID := "creator-session"
	qrCode := "qr-code-data"

	room, err := NewRoom(roomID, creatorSessionID, req, qrCode)

	if err == nil {
		t.Error("NewRoom() expected error for invalid request")
	}

	if room != nil {
		t.Error("NewRoom() should return nil room for invalid request")
	}
}

func TestRoom_IsExpired(t *testing.T) {
	location, _ := NewGeoPoint(-122.4194, 37.7749)

	tests := []struct {
		name      string
		expiresAt time.Time
		expected  bool
	}{
		{
			name:      "Not expired - future time",
			expiresAt: time.Now().Add(1 * time.Hour),
			expected:  false,
		},
		{
			name:      "Expired - past time",
			expiresAt: time.Now().Add(-1 * time.Hour),
			expected:  true,
		},
		{
			name:      "Just expired - 1 second ago",
			expiresAt: time.Now().Add(-1 * time.Second),
			expected:  true,
		},
		{
			name:      "Just about to expire - 1 second from now",
			expiresAt: time.Now().Add(1 * time.Second),
			expected:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			room := &Room{
				ID:           primitive.NewObjectID(),
				RoomID:       "123456",
				Name:         "Test Room",
				Location:     *location,
				Radius:       100,
				Duration:     2,
				Mode:         Interactive,
				IsActive:     true,
				CreatedAt:    time.Now(),
				ExpiresAt:    tt.expiresAt,
				Participants: []string{"user1"},
			}

			result := room.IsExpired()
			if result != tt.expected {
				t.Errorf("IsExpired() = %v, expected %v", result, tt.expected)
			}
		})
	}
}

func TestRoom_AddParticipant(t *testing.T) {
	location, _ := NewGeoPoint(-122.4194, 37.7749)
	
	room := &Room{
		ID:           primitive.NewObjectID(),
		RoomID:       "123456",
		Name:         "Test Room",
		Location:     *location,
		Radius:       100,
		Duration:     2,
		Mode:         Interactive,
		IsActive:     true,
		CreatedAt:    time.Now(),
		ExpiresAt:    time.Now().Add(2 * time.Hour),
		Participants: []string{"creator"},
	}

	// Test adding new participant
	userID := "new-user"
	room.AddParticipant(userID)

	if len(room.Participants) != 2 {
		t.Errorf("Participants length = %v, expected %v", len(room.Participants), 2)
	}

	found := false
	for _, participant := range room.Participants {
		if participant == userID {
			found = true
			break
		}
	}

	if !found {
		t.Errorf("New participant %v not found in participants list", userID)
	}

	// Test adding duplicate participant (should not add again)
	room.AddParticipant(userID)

	if len(room.Participants) != 2 {
		t.Errorf("Participants length after duplicate add = %v, expected %v", len(room.Participants), 2)
	}
}

func TestRoom_RemoveParticipant(t *testing.T) {
	location, _ := NewGeoPoint(-122.4194, 37.7749)
	
	room := &Room{
		ID:           primitive.NewObjectID(),
		RoomID:       "123456",
		Name:         "Test Room",
		Location:     *location,
		Radius:       100,
		Duration:     2,
		Mode:         Interactive,
		IsActive:     true,
		CreatedAt:    time.Now(),
		ExpiresAt:    time.Now().Add(2 * time.Hour),
		Participants: []string{"creator", "user1", "user2"},
	}

	// Test removing existing participant
	userID := "user1"
	room.RemoveParticipant(userID)

	if len(room.Participants) != 2 {
		t.Errorf("Participants length = %v, expected %v", len(room.Participants), 2)
	}

	for _, participant := range room.Participants {
		if participant == userID {
			t.Errorf("Removed participant %v still found in participants list", userID)
		}
	}

	// Test removing non-existent participant (should not change anything)
	room.RemoveParticipant("non-existent")

	if len(room.Participants) != 2 {
		t.Errorf("Participants length after removing non-existent = %v, expected %v", len(room.Participants), 2)
	}
}

func TestRoom_HasParticipant(t *testing.T) {
	location, _ := NewGeoPoint(-122.4194, 37.7749)
	
	room := &Room{
		ID:           primitive.NewObjectID(),
		RoomID:       "123456",
		Name:         "Test Room",
		Location:     *location,
		Radius:       100,
		Duration:     2,
		Mode:         Interactive,
		IsActive:     true,
		CreatedAt:    time.Now(),
		ExpiresAt:    time.Now().Add(2 * time.Hour),
		Participants: []string{"creator", "user1", "user2"},
	}

	tests := []struct {
		name     string
		userID   string
		expected bool
	}{
		{
			name:     "Existing participant",
			userID:   "user1",
			expected: true,
		},
		{
			name:     "Creator participant",
			userID:   "creator",
			expected: true,
		},
		{
			name:     "Non-existent participant",
			userID:   "non-existent",
			expected: false,
		},
		{
			name:     "Empty user ID",
			userID:   "",
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := room.HasParticipant(tt.userID)
			if result != tt.expected {
				t.Errorf("HasParticipant(%v) = %v, expected %v", tt.userID, result, tt.expected)
			}
		})
	}
}

func TestRoom_GetParticipantCount(t *testing.T) {
	location, _ := NewGeoPoint(-122.4194, 37.7749)
	
	tests := []struct {
		name         string
		participants []string
		expected     int
	}{
		{
			name:         "No participants",
			participants: []string{},
			expected:     0,
		},
		{
			name:         "One participant",
			participants: []string{"user1"},
			expected:     1,
		},
		{
			name:         "Multiple participants",
			participants: []string{"creator", "user1", "user2", "user3"},
			expected:     4,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			room := &Room{
				ID:           primitive.NewObjectID(),
				RoomID:       "123456",
				Name:         "Test Room",
				Location:     *location,
				Radius:       100,
				Duration:     2,
				Mode:         Interactive,
				IsActive:     true,
				CreatedAt:    time.Now(),
				ExpiresAt:    time.Now().Add(2 * time.Hour),
				Participants: tt.participants,
			}

			result := room.GetParticipantCount()
			if result != tt.expected {
				t.Errorf("GetParticipantCount() = %v, expected %v", result, tt.expected)
			}
		})
	}
}

func TestRoom_IsCreator(t *testing.T) {
	location, _ := NewGeoPoint(-122.4194, 37.7749)
	
	creatorID := "creator-session"
	room := &Room{
		ID:           primitive.NewObjectID(),
		RoomID:       "123456",
		Name:         "Test Room",
		CreatorID:    creatorID,
		Location:     *location,
		Radius:       100,
		Duration:     2,
		Mode:         Interactive,
		IsActive:     true,
		CreatedAt:    time.Now(),
		ExpiresAt:    time.Now().Add(2 * time.Hour),
		Participants: []string{creatorID, "user1"},
	}

	tests := []struct {
		name     string
		userID   string
		expected bool
	}{
		{
			name:     "Is creator",
			userID:   creatorID,
			expected: true,
		},
		{
			name:     "Is not creator",
			userID:   "user1",
			expected: false,
		},
		{
			name:     "Non-existent user",
			userID:   "non-existent",
			expected: false,
		},
		{
			name:     "Empty user ID",
			userID:   "",
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := room.IsCreator(tt.userID)
			if result != tt.expected {
				t.Errorf("IsCreator(%v) = %v, expected %v", tt.userID, result, tt.expected)
			}
		})
	}
}

func TestRoom_CanUserSendMessages(t *testing.T) {
	location, _ := NewGeoPoint(-122.4194, 37.7749)
	
	tests := []struct {
		name     string
		mode     RoomMode
		expected bool
	}{
		{
			name:     "Interactive mode",
			mode:     Interactive,
			expected: true,
		},
		{
			name:     "Read-only mode",
			mode:     ReadOnly,
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			room := &Room{
				ID:           primitive.NewObjectID(),
				RoomID:       "123456",
				Name:         "Test Room",
				Location:     *location,
				Radius:       100,
				Duration:     2,
				Mode:         tt.mode,
				IsActive:     true,
				CreatedAt:    time.Now(),
				ExpiresAt:    time.Now().Add(2 * time.Hour),
				Participants: []string{"user1"},
			}

			result := room.CanUserSendMessages()
			if result != tt.expected {
				t.Errorf("CanUserSendMessages() = %v, expected %v", result, tt.expected)
			}
		})
	}
}

func TestRoom_Expire(t *testing.T) {
	location, _ := NewGeoPoint(-122.4194, 37.7749)
	
	room := &Room{
		ID:           primitive.NewObjectID(),
		RoomID:       "123456",
		Name:         "Test Room",
		Location:     *location,
		Radius:       100,
		Duration:     2,
		Mode:         Interactive,
		IsActive:     true,
		CreatedAt:    time.Now(),
		ExpiresAt:    time.Now().Add(2 * time.Hour),
		Participants: []string{"creator", "user1"},
	}

	if !room.IsActive {
		t.Error("Room should be active before expiring")
	}

	room.Expire()

	if room.IsActive {
		t.Error("Room should not be active after expiring")
	}
}

func TestRoom_Validate(t *testing.T) {
	location, _ := NewGeoPoint(-122.4194, 37.7749)

	tests := []struct {
		name      string
		room      *Room
		expectErr bool
		errField  string
	}{
		{
			name: "Valid room",
			room: &Room{
				ID:           primitive.NewObjectID(),
				RoomID:       "123456",
				Name:         "Test Room",
				CreatorID:    "creator",
				Location:     *location,
				Radius:       100,
				Duration:     2,
				Mode:         Interactive,
				IsActive:     true,
				CreatedAt:    time.Now(),
				ExpiresAt:    time.Now().Add(2 * time.Hour),
				Participants: []string{"creator"},
			},
			expectErr: false,
		},
		{
			name: "Empty room ID",
			room: &Room{
				ID:           primitive.NewObjectID(),
				RoomID:       "",
				Name:         "Test Room",
				CreatorID:    "creator",
				Location:     *location,
				Radius:       100,
				Duration:     2,
				Mode:         Interactive,
				IsActive:     true,
				CreatedAt:    time.Now(),
				ExpiresAt:    time.Now().Add(2 * time.Hour),
				Participants: []string{"creator"},
			},
			expectErr: true,
			errField:  "room_id",
		},
		{
			name: "Empty name",
			room: &Room{
				ID:           primitive.NewObjectID(),
				RoomID:       "123456",
				Name:         "",
				CreatorID:    "creator",
				Location:     *location,
				Radius:       100,
				Duration:     2,
				Mode:         Interactive,
				IsActive:     true,
				CreatedAt:    time.Now(),
				ExpiresAt:    time.Now().Add(2 * time.Hour),
				Participants: []string{"creator"},
			},
			expectErr: true,
			errField:  "name",
		},
		{
			name: "Empty creator ID",
			room: &Room{
				ID:           primitive.NewObjectID(),
				RoomID:       "123456",
				Name:         "Test Room",
				CreatorID:    "",
				Location:     *location,
				Radius:       100,
				Duration:     2,
				Mode:         Interactive,
				IsActive:     true,
				CreatedAt:    time.Now(),
				ExpiresAt:    time.Now().Add(2 * time.Hour),
				Participants: []string{"creator"},
			},
			expectErr: true,
			errField:  "creator_id",
		},
		{
			name: "Invalid radius",
			room: &Room{
				ID:           primitive.NewObjectID(),
				RoomID:       "123456",
				Name:         "Test Room",
				CreatorID:    "creator",
				Location:     *location,
				Radius:       5,
				Duration:     2,
				Mode:         Interactive,
				IsActive:     true,
				CreatedAt:    time.Now(),
				ExpiresAt:    time.Now().Add(2 * time.Hour),
				Participants: []string{"creator"},
			},
			expectErr: true,
			errField:  "radius",
		},
		{
			name: "Invalid mode",
			room: &Room{
				ID:           primitive.NewObjectID(),
				RoomID:       "123456",
				Name:         "Test Room",
				CreatorID:    "creator",
				Location:     *location,
				Radius:       100,
				Duration:     2,
				Mode:         RoomMode("invalid"),
				IsActive:     true,
				CreatedAt:    time.Now(),
				ExpiresAt:    time.Now().Add(2 * time.Hour),
				Participants: []string{"creator"},
			},
			expectErr: true,
			errField:  "mode",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.room.Validate()
			
			if tt.expectErr {
				if err == nil {
					t.Errorf("Validate() expected error but got nil")
					return
				}
				
				if validationErr, ok := err.(*ValidationError); ok {
					if validationErr.Field != tt.errField {
						t.Errorf("Validation error field = %v, expected %v", validationErr.Field, tt.errField)
					}
				} else {
					t.Errorf("Expected ValidationError but got %T", err)
				}
			} else {
				if err != nil {
					t.Errorf("Validate() unexpected error: %v", err)
				}
			}
		})
	}
}