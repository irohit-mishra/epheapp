package models

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

func TestNewGeoPoint_ValidCoordinates(t *testing.T) {
	tests := []struct {
		name      string
		longitude float64
		latitude  float64
		expected  GeoPoint
	}{
		{
			name:      "San Francisco coordinates",
			longitude: -122.4194,
			latitude:  37.7749,
			expected: GeoPoint{
				Type:        "Point",
				Coordinates: [2]float64{-122.4194, 37.7749},
			},
		},
		{
			name:      "London coordinates",
			longitude: -0.1276,
			latitude:  51.5074,
			expected: GeoPoint{
				Type:        "Point",
				Coordinates: [2]float64{-0.1276, 51.5074},
			},
		},
		{
			name:      "Equator and Prime Meridian",
			longitude: 0,
			latitude:  0,
			expected: GeoPoint{
				Type:        "Point",
				Coordinates: [2]float64{0, 0},
			},
		},
		{
			name:      "Extreme valid coordinates",
			longitude: 180,
			latitude:  90,
			expected: GeoPoint{
				Type:        "Point",
				Coordinates: [2]float64{180, 90},
			},
		},
		{
			name:      "Extreme valid coordinates negative",
			longitude: -180,
			latitude:  -90,
			expected: GeoPoint{
				Type:        "Point",
				Coordinates: [2]float64{-180, -90},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			point, err := NewGeoPoint(tt.longitude, tt.latitude)
			assert.NoError(t, err)
			assert.NotNil(t, point)
			assert.Equal(t, tt.expected, *point)
		})
	}
}

func TestNewGeoPoint_InvalidCoordinates(t *testing.T) {
	tests := []struct {
		name      string
		longitude float64
		latitude  float64
		errorMsg  string
	}{
		{
			name:      "longitude too high",
			longitude: 181,
			latitude:  0,
			errorMsg:  "longitude must be between -180 and 180",
		},
		{
			name:      "longitude too low",
			longitude: -181,
			latitude:  0,
			errorMsg:  "longitude must be between -180 and 180",
		},
		{
			name:      "latitude too high",
			longitude: 0,
			latitude:  91,
			errorMsg:  "latitude must be between -90 and 90",
		},
		{
			name:      "latitude too low",
			longitude: 0,
			latitude:  -91,
			errorMsg:  "latitude must be between -90 and 90",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			point, err := NewGeoPoint(tt.longitude, tt.latitude)
			assert.Error(t, err)
			assert.Nil(t, point)
			assert.Contains(t, err.Error(), tt.errorMsg)
		})
	}
}

func TestGeoPoint_Validate(t *testing.T) {
	tests := []struct {
		name      string
		point     GeoPoint
		expectErr bool
		errorMsg  string
	}{
		{
			name: "valid point",
			point: GeoPoint{
				Type:        "Point",
				Coordinates: [2]float64{-122.4194, 37.7749},
			},
			expectErr: false,
		},
		{
			name: "invalid type",
			point: GeoPoint{
				Type:        "LineString",
				Coordinates: [2]float64{-122.4194, 37.7749},
			},
			expectErr: true,
			errorMsg:  "type must be 'Point'",
		},
		{
			name: "invalid longitude",
			point: GeoPoint{
				Type:        "Point",
				Coordinates: [2]float64{181, 37.7749},
			},
			expectErr: true,
			errorMsg:  "longitude must be between -180 and 180",
		},
		{
			name: "invalid latitude",
			point: GeoPoint{
				Type:        "Point",
				Coordinates: [2]float64{-122.4194, 91},
			},
			expectErr: true,
			errorMsg:  "latitude must be between -90 and 90",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.point.Validate()
			if tt.expectErr {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), tt.errorMsg)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestGeoPoint_GetCoordinates(t *testing.T) {
	point := GeoPoint{
		Type:        "Point",
		Coordinates: [2]float64{-122.4194, 37.7749},
	}

	longitude, latitude := point.GetCoordinates()
	assert.Equal(t, -122.4194, longitude)
	assert.Equal(t, 37.7749, latitude)
}

func TestGeoPoint_String(t *testing.T) {
	point := GeoPoint{
		Type:        "Point",
		Coordinates: [2]float64{-122.4194, 37.7749},
	}

	str := point.String()
	assert.Contains(t, str, "-122.4194")
	assert.Contains(t, str, "37.7749")
}

func TestRoomMode_Validate(t *testing.T) {
	tests := []struct {
		name      string
		mode      RoomMode
		expectErr bool
	}{
		{"valid interactive", Interactive, false},
		{"valid read-only", ReadOnly, false},
		{"invalid mode", RoomMode("invalid"), true},
		{"empty mode", RoomMode(""), true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.mode.Validate()
			if tt.expectErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestRoomMode_String(t *testing.T) {
	assert.Equal(t, "interactive", Interactive.String())
	assert.Equal(t, "read_only", ReadOnly.String())
}

func TestRoomMode_IsInteractive(t *testing.T) {
	assert.True(t, Interactive.IsInteractive())
	assert.False(t, ReadOnly.IsInteractive())
}

func TestRoomMode_IsReadOnly(t *testing.T) {
	assert.False(t, Interactive.IsReadOnly())
	assert.True(t, ReadOnly.IsReadOnly())
}

func TestCreateRoomRequest_Validate(t *testing.T) {
	location, _ := NewGeoPoint(-122.4194, 37.7749)

	tests := []struct {
		name      string
		request   CreateRoomRequest
		expectErr bool
		errorMsg  string
	}{
		{
			name: "valid request",
			request: CreateRoomRequest{
				Name:        "Test Room",
				Description: "A test room",
				Location:    *location,
				Radius:      100,
				Duration:    2,
				Mode:        Interactive,
			},
			expectErr: false,
		},
		{
			name: "empty name",
			request: CreateRoomRequest{
				Name:     "",
				Location: *location,
				Radius:   100,
				Duration: 2,
				Mode:     Interactive,
			},
			expectErr: true,
			errorMsg:  "name cannot be empty",
		},
		{
			name: "name too long",
			request: CreateRoomRequest{
				Name:     string(make([]byte, 101)), // 101 characters
				Location: *location,
				Radius:   100,
				Duration: 2,
				Mode:     Interactive,
			},
			expectErr: true,
			errorMsg:  "name cannot exceed 100 characters",
		},
		{
			name: "description too long",
			request: CreateRoomRequest{
				Name:        "Test Room",
				Description: string(make([]byte, 501)), // 501 characters
				Location:    *location,
				Radius:      100,
				Duration:    2,
				Mode:        Interactive,
			},
			expectErr: true,
			errorMsg:  "description cannot exceed 500 characters",
		},
		{
			name: "radius too small",
			request: CreateRoomRequest{
				Name:     "Test Room",
				Location: *location,
				Radius:   5,
				Duration: 2,
				Mode:     Interactive,
			},
			expectErr: true,
			errorMsg:  "radius must be between 10 and 1000 meters",
		},
		{
			name: "radius too large",
			request: CreateRoomRequest{
				Name:     "Test Room",
				Location: *location,
				Radius:   1500,
				Duration: 2,
				Mode:     Interactive,
			},
			expectErr: true,
			errorMsg:  "radius must be between 10 and 1000 meters",
		},
		{
			name: "duration too short",
			request: CreateRoomRequest{
				Name:     "Test Room",
				Location: *location,
				Radius:   100,
				Duration: 0,
				Mode:     Interactive,
			},
			expectErr: true,
			errorMsg:  "duration must be between 1 and 24 hours",
		},
		{
			name: "duration too long",
			request: CreateRoomRequest{
				Name:     "Test Room",
				Location: *location,
				Radius:   100,
				Duration: 25,
				Mode:     Interactive,
			},
			expectErr: true,
			errorMsg:  "duration must be between 1 and 24 hours",
		},
		{
			name: "invalid mode",
			request: CreateRoomRequest{
				Name:     "Test Room",
				Location: *location,
				Radius:   100,
				Duration: 2,
				Mode:     RoomMode("invalid"),
			},
			expectErr: true,
			errorMsg:  "invalid room mode",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.request.Validate()
			if tt.expectErr {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), tt.errorMsg)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestNewRoom(t *testing.T) {
	location, _ := NewGeoPoint(-122.4194, 37.7749)
	request := CreateRoomRequest{
		Name:        "Test Room",
		Description: "A test room",
		Location:    *location,
		Radius:      100,
		Duration:    2,
		Mode:        Interactive,
	}

	room, err := NewRoom("123456", "creator-session", request, "qr-code")
	assert.NoError(t, err)
	assert.NotNil(t, room)

	assert.Equal(t, "123456", room.RoomID)
	assert.Equal(t, "Test Room", room.Name)
	assert.Equal(t, "A test room", room.Description)
	assert.Equal(t, "creator-session", room.CreatorID)
	assert.Equal(t, *location, room.Location)
	assert.Equal(t, 100, room.Radius)
	assert.Equal(t, 2, room.Duration)
	assert.Equal(t, Interactive, room.Mode)
	assert.Equal(t, "qr-code", room.QRCode)
	assert.Equal(t, []string{"creator-session"}, room.Participants)
	assert.True(t, room.IsActive)
	assert.False(t, room.CreatedAt.IsZero())
	assert.False(t, room.ExpiresAt.IsZero())
	assert.True(t, room.ExpiresAt.After(room.CreatedAt))
}

func TestRoom_IsExpired(t *testing.T) {
	room := &Room{
		ExpiresAt: time.Now().Add(-1 * time.Hour), // Expired 1 hour ago
	}
	assert.True(t, room.IsExpired())

	room.ExpiresAt = time.Now().Add(1 * time.Hour) // Expires in 1 hour
	assert.False(t, room.IsExpired())
}

func TestRoom_AddParticipant(t *testing.T) {
	room := &Room{
		Participants: []string{"user1"},
	}

	// Add new participant
	room.AddParticipant("user2")
	assert.Contains(t, room.Participants, "user2")
	assert.Len(t, room.Participants, 2)

	// Add existing participant (should not duplicate)
	room.AddParticipant("user1")
	assert.Len(t, room.Participants, 2)
}

func TestRoom_RemoveParticipant(t *testing.T) {
	room := &Room{
		Participants: []string{"user1", "user2", "user3"},
	}

	// Remove existing participant
	room.RemoveParticipant("user2")
	assert.NotContains(t, room.Participants, "user2")
	assert.Len(t, room.Participants, 2)

	// Remove non-existing participant (should not error)
	room.RemoveParticipant("user4")
	assert.Len(t, room.Participants, 2)
}

func TestRoom_HasParticipant(t *testing.T) {
	room := &Room{
		Participants: []string{"user1", "user2"},
	}

	assert.True(t, room.HasParticipant("user1"))
	assert.True(t, room.HasParticipant("user2"))
	assert.False(t, room.HasParticipant("user3"))
}

func TestRoom_GetParticipantCount(t *testing.T) {
	room := &Room{
		Participants: []string{"user1", "user2", "user3"},
	}

	assert.Equal(t, 3, room.GetParticipantCount())

	room.Participants = []string{}
	assert.Equal(t, 0, room.GetParticipantCount())
}

func TestRoom_Validate(t *testing.T) {
	location, _ := NewGeoPoint(-122.4194, 37.7749)

	tests := []struct {
		name      string
		room      Room
		expectErr bool
		errorMsg  string
	}{
		{
			name: "valid room",
			room: Room{
				RoomID:       "123456",
				Name:         "Test Room",
				CreatorID:    "creator",
				Location:     *location,
				Radius:       100,
				Duration:     2,
				Mode:         Interactive,
				Participants: []string{"creator"},
				CreatedAt:    time.Now(),
				ExpiresAt:    time.Now().Add(2 * time.Hour),
				IsActive:     true,
			},
			expectErr: false,
		},
		{
			name: "empty room ID",
			room: Room{
				RoomID: "",
				Name:   "Test Room",
			},
			expectErr: true,
			errorMsg:  "room ID cannot be empty",
		},
		{
			name: "invalid room ID format",
			room: Room{
				RoomID: "12345", // Too short
				Name:   "Test Room",
			},
			expectErr: true,
			errorMsg:  "room ID must be exactly 6 digits",
		},
		{
			name: "empty name",
			room: Room{
				RoomID: "123456",
				Name:   "",
			},
			expectErr: true,
			errorMsg:  "name cannot be empty",
		},
		{
			name: "empty creator ID",
			room: Room{
				RoomID:    "123456",
				Name:      "Test Room",
				CreatorID: "",
			},
			expectErr: true,
			errorMsg:  "creator ID cannot be empty",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.room.Validate()
			if tt.expectErr {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), tt.errorMsg)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestNewUser(t *testing.T) {
	location, _ := NewGeoPoint(-122.4194, 37.7749)

	user, err := NewUser("TestUser123", "session-123", *location)
	assert.NoError(t, err)
	assert.NotNil(t, user)

	assert.Equal(t, "TestUser123", user.Username)
	assert.Equal(t, "session-123", user.SessionID)
	assert.Equal(t, *location, user.Location)
	assert.False(t, user.CreatedAt.IsZero())
	assert.False(t, user.LastActive.IsZero())
}

func TestUser_UpdateLocation(t *testing.T) {
	location1, _ := NewGeoPoint(-122.4194, 37.7749)
	location2, _ := NewGeoPoint(-122.4094, 37.7849)

	user, _ := NewUser("TestUser123", "session-123", *location1)
	originalLastActive := user.LastActive

	time.Sleep(10 * time.Millisecond) // Small delay to ensure time difference

	user.UpdateLocation(*location2)

	assert.Equal(t, *location2, user.Location)
	assert.True(t, user.LastActive.After(originalLastActive))
}

func TestUser_RefreshActivity(t *testing.T) {
	location, _ := NewGeoPoint(-122.4194, 37.7749)
	user, _ := NewUser("TestUser123", "session-123", *location)
	originalLastActive := user.LastActive

	time.Sleep(10 * time.Millisecond) // Small delay to ensure time difference

	user.RefreshActivity()

	assert.True(t, user.LastActive.After(originalLastActive))
}

func TestUser_IsSessionExpired(t *testing.T) {
	location, _ := NewGeoPoint(-122.4194, 37.7749)
	user, _ := NewUser("TestUser123", "session-123", *location)

	// Fresh user should not be expired
	assert.False(t, user.IsSessionExpired())

	// Set last active to 25 hours ago
	user.LastActive = time.Now().Add(-25 * time.Hour)
	assert.True(t, user.IsSessionExpired())

	// Set last active to 23 hours ago
	user.LastActive = time.Now().Add(-23 * time.Hour)
	assert.False(t, user.IsSessionExpired())
}

func TestUser_Validate(t *testing.T) {
	location, _ := NewGeoPoint(-122.4194, 37.7749)

	tests := []struct {
		name      string
		user      User
		expectErr bool
		errorMsg  string
	}{
		{
			name: "valid user",
			user: User{
				Username:   "TestUser123",
				SessionID:  "session-123",
				Location:   *location,
				CreatedAt:  time.Now(),
				LastActive: time.Now(),
			},
			expectErr: false,
		},
		{
			name: "empty username",
			user: User{
				Username:  "",
				SessionID: "session-123",
				Location:  *location,
			},
			expectErr: true,
			errorMsg:  "username cannot be empty",
		},
		{
			name: "username too short",
			user: User{
				Username:  "ab",
				SessionID: "session-123",
				Location:  *location,
			},
			expectErr: true,
			errorMsg:  "username must be between 3 and 50 characters",
		},
		{
			name: "username too long",
			user: User{
				Username:  string(make([]byte, 51)),
				SessionID: "session-123",
				Location:  *location,
			},
			expectErr: true,
			errorMsg:  "username must be between 3 and 50 characters",
		},
		{
			name: "empty session ID",
			user: User{
				Username:  "TestUser123",
				SessionID: "",
				Location:  *location,
			},
			expectErr: true,
			errorMsg:  "session ID cannot be empty",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.user.Validate()
			if tt.expectErr {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), tt.errorMsg)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestNewMessage(t *testing.T) {
	message, err := NewMessage("123456", "user123", "TestUser", "Hello, world!")
	assert.NoError(t, err)
	assert.NotNil(t, message)

	assert.Equal(t, "123456", message.RoomID)
	assert.Equal(t, "user123", message.UserID)
	assert.Equal(t, "TestUser", message.Username)
	assert.Equal(t, "Hello, world!", message.Content)
	assert.False(t, message.Timestamp.IsZero())
}

func TestMessage_Validate(t *testing.T) {
	tests := []struct {
		name      string
		message   Message
		expectErr bool
		errorMsg  string
	}{
		{
			name: "valid message",
			message: Message{
				RoomID:    "123456",
				UserID:    "user123",
				Username:  "TestUser",
				Content:   "Hello, world!",
				Timestamp: time.Now(),
			},
			expectErr: false,
		},
		{
			name: "empty room ID",
			message: Message{
				RoomID:   "",
				UserID:   "user123",
				Username: "TestUser",
				Content:  "Hello, world!",
			},
			expectErr: true,
			errorMsg:  "room ID cannot be empty",
		},
		{
			name: "empty user ID",
			message: Message{
				RoomID:   "123456",
				UserID:   "",
				Username: "TestUser",
				Content:  "Hello, world!",
			},
			expectErr: true,
			errorMsg:  "user ID cannot be empty",
		},
		{
			name: "empty username",
			message: Message{
				RoomID:   "123456",
				UserID:   "user123",
				Username: "",
				Content:  "Hello, world!",
			},
			expectErr: true,
			errorMsg:  "username cannot be empty",
		},
		{
			name: "empty content",
			message: Message{
				RoomID:   "123456",
				UserID:   "user123",
				Username: "TestUser",
				Content:  "",
			},
			expectErr: true,
			errorMsg:  "content cannot be empty",
		},
		{
			name: "content too long",
			message: Message{
				RoomID:   "123456",
				UserID:   "user123",
				Username: "TestUser",
				Content:  string(make([]byte, 1001)), // 1001 characters
			},
			expectErr: true,
			errorMsg:  "content cannot exceed 1000 characters",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.message.Validate()
			if tt.expectErr {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), tt.errorMsg)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestNewUserRoomHistory(t *testing.T) {
	history := NewUserRoomHistory("user123", "123456")
	assert.NotNil(t, history)

	assert.Equal(t, "user123", history.UserID)
	assert.Equal(t, "123456", history.RoomID)
	assert.False(t, history.JoinedAt.IsZero())
	assert.False(t, history.LastActive.IsZero())
}

func TestUserRoomHistory_UpdateActivity(t *testing.T) {
	history := NewUserRoomHistory("user123", "123456")
	originalLastActive := history.LastActive

	time.Sleep(10 * time.Millisecond) // Small delay to ensure time difference

	history.UpdateActivity()

	assert.True(t, history.LastActive.After(originalLastActive))
}

func TestUserRoomHistory_Validate(t *testing.T) {
	tests := []struct {
		name      string
		history   UserRoomHistory
		expectErr bool
		errorMsg  string
	}{
		{
			name: "valid history",
			history: UserRoomHistory{
				UserID:     "user123",
				RoomID:     "123456",
				JoinedAt:   time.Now(),
				LastActive: time.Now(),
			},
			expectErr: false,
		},
		{
			name: "empty user ID",
			history: UserRoomHistory{
				UserID:     "",
				RoomID:     "123456",
				JoinedAt:   time.Now(),
				LastActive: time.Now(),
			},
			expectErr: true,
			errorMsg:  "user ID cannot be empty",
		},
		{
			name: "empty room ID",
			history: UserRoomHistory{
				UserID:     "user123",
				RoomID:     "",
				JoinedAt:   time.Now(),
				LastActive: time.Now(),
			},
			expectErr: true,
			errorMsg:  "room ID cannot be empty",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.history.Validate()
			if tt.expectErr {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), tt.errorMsg)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

// Benchmark tests
func BenchmarkNewGeoPoint(b *testing.B) {
	for i := 0; i < b.N; i++ {
		NewGeoPoint(-122.4194, 37.7749)
	}
}

func BenchmarkGeoPointValidate(b *testing.B) {
	point, _ := NewGeoPoint(-122.4194, 37.7749)
	b.ResetTimer()
	
	for i := 0; i < b.N; i++ {
		point.Validate()
	}
}

func BenchmarkNewRoom(b *testing.B) {
	location, _ := NewGeoPoint(-122.4194, 37.7749)
	request := CreateRoomRequest{
		Name:     "Test Room",
		Location: *location,
		Radius:   100,
		Duration: 2,
		Mode:     Interactive,
	}
	
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		NewRoom("123456", "creator", request, "qr-code")
	}
}

func BenchmarkNewUser(b *testing.B) {
	location, _ := NewGeoPoint(-122.4194, 37.7749)
	
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		NewUser("TestUser123", "session-123", *location)
	}
}

func BenchmarkNewMessage(b *testing.B) {
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		NewMessage("123456", "user123", "TestUser", "Hello, world!")
	}
}