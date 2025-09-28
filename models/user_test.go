package models

import (
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

func TestNewUser(t *testing.T) {
	username := "testuser"
	sessionID := "session-123"
	location, _ := NewGeoPoint(-122.4194, 37.7749)

	user, err := NewUser(username, sessionID, *location)

	if err != nil {
		t.Fatalf("NewUser() unexpected error: %v", err)
	}

	if user == nil {
		t.Fatal("NewUser() should return a non-nil user")
	}

	if user.Username != username {
		t.Errorf("Username = %v, expected %v", user.Username, username)
	}

	if user.SessionID != sessionID {
		t.Errorf("SessionID = %v, expected %v", user.SessionID, sessionID)
	}

	if user.Location != *location {
		t.Errorf("Location = %v, expected %v", user.Location, *location)
	}

	if user.CreatedAt.IsZero() {
		t.Error("CreatedAt should not be zero")
	}

	if user.LastActive.IsZero() {
		t.Error("LastActive should not be zero")
	}

	// Check timestamp is recent (within last second)
	if time.Since(user.CreatedAt) > time.Second {
		t.Error("CreatedAt should be recent")
	}

	if time.Since(user.LastActive) > time.Second {
		t.Error("LastActive should be recent")
	}

	// CreatedAt and LastActive should be approximately the same for new users
	if user.LastActive.Sub(user.CreatedAt).Abs() > time.Millisecond {
		t.Error("CreatedAt and LastActive should be approximately the same for new users")
	}
}

func TestNewUser_InvalidInput(t *testing.T) {
	location, _ := NewGeoPoint(-122.4194, 37.7749)

	tests := []struct {
		name      string
		username  string
		sessionID string
		location  GeoPoint
		expectErr bool
	}{
		{
			name:      "Empty username",
			username:  "",
			sessionID: "session-123",
			location:  *location,
			expectErr: true,
		},
		{
			name:      "Empty session ID",
			username:  "testuser",
			sessionID: "",
			location:  *location,
			expectErr: true,
		},
		{
			name:      "Invalid location",
			username:  "testuser",
			sessionID: "session-123",
			location:  GeoPoint{Type: "Point", Coordinates: [2]float64{200, 37.7749}}, // Invalid longitude
			expectErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			user, err := NewUser(tt.username, tt.sessionID, tt.location)

			if tt.expectErr {
				if err == nil {
					t.Error("NewUser() expected error but got nil")
				}
				if user != nil {
					t.Error("NewUser() should return nil user for invalid input")
				}
			} else {
				if err != nil {
					t.Errorf("NewUser() unexpected error: %v", err)
				}
				if user == nil {
					t.Error("NewUser() should return non-nil user for valid input")
				}
			}
		})
	}
}

func TestUser_UpdateLocation(t *testing.T) {
	username := "testuser"
	sessionID := "session-123"
	originalLocation, _ := NewGeoPoint(-122.4194, 37.7749)

	user, _ := NewUser(username, sessionID, *originalLocation)
	originalLastActive := user.LastActive

	// Wait a small amount to ensure time difference
	time.Sleep(10 * time.Millisecond)

	newLocation, _ := NewGeoPoint(-122.4094, 37.7849)
	err := user.UpdateLocation(*newLocation)

	if err != nil {
		t.Fatalf("UpdateLocation() unexpected error: %v", err)
	}

	if user.Location != *newLocation {
		t.Errorf("Location = %v, expected %v", user.Location, *newLocation)
	}

	if !user.LastActive.After(originalLastActive) {
		t.Error("LastActive should be updated when location is updated")
	}

	// Check that LastActive is recent
	if time.Since(user.LastActive) > time.Second {
		t.Error("LastActive should be recent after update")
	}
}

func TestUser_UpdateLocation_InvalidLocation(t *testing.T) {
	username := "testuser"
	sessionID := "session-123"
	originalLocation, _ := NewGeoPoint(-122.4194, 37.7749)

	user, _ := NewUser(username, sessionID, *originalLocation)
	originalLastActive := user.LastActive

	invalidLocation := GeoPoint{
		Type:        "Point",
		Coordinates: [2]float64{200, 37.7749}, // Invalid longitude
	}

	err := user.UpdateLocation(invalidLocation)

	if err == nil {
		t.Error("UpdateLocation() expected error for invalid location")
	}

	// Location and LastActive should not be changed
	if user.Location != *originalLocation {
		t.Error("Location should not be changed when update fails")
	}

	if user.LastActive != originalLastActive {
		t.Error("LastActive should not be changed when update fails")
	}
}

func TestUser_RefreshActivity(t *testing.T) {
	username := "testuser"
	sessionID := "session-123"
	location, _ := NewGeoPoint(-122.4194, 37.7749)

	user, _ := NewUser(username, sessionID, *location)
	originalLastActive := user.LastActive

	// Wait a small amount to ensure time difference
	time.Sleep(10 * time.Millisecond)

	user.RefreshActivity()

	if !user.LastActive.After(originalLastActive) {
		t.Error("LastActive should be updated when activity is refreshed")
	}

	// Check that LastActive is recent
	if time.Since(user.LastActive) > time.Second {
		t.Error("LastActive should be recent after refresh")
	}
}

func TestUser_IsSessionExpired(t *testing.T) {
	username := "testuser"
	sessionID := "session-123"
	location, _ := NewGeoPoint(-122.4194, 37.7749)

	tests := []struct {
		name         string
		lastActive   time.Time
		sessionTTL   time.Duration
		expected     bool
	}{
		{
			name:         "Active session",
			lastActive:   time.Now().Add(-30 * time.Minute),
			sessionTTL:   24 * time.Hour,
			expected:     false,
		},
		{
			name:         "Expired session",
			lastActive:   time.Now().Add(-25 * time.Hour),
			sessionTTL:   24 * time.Hour,
			expected:     true,
		},
		{
			name:         "Just expired",
			lastActive:   time.Now().Add(-24*time.Hour - 1*time.Second),
			sessionTTL:   24 * time.Hour,
			expected:     true,
		},
		{
			name:         "Just active",
			lastActive:   time.Now().Add(-24*time.Hour + 1*time.Second),
			sessionTTL:   24 * time.Hour,
			expected:     false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			user, _ := NewUser(username, sessionID, *location)
			user.LastActive = tt.lastActive

			result := user.IsSessionExpired(tt.sessionTTL)
			if result != tt.expected {
				t.Errorf("IsSessionExpired() = %v, expected %v", result, tt.expected)
			}
		})
	}
}

func TestUser_GetAge(t *testing.T) {
	username := "testuser"
	sessionID := "session-123"
	location, _ := NewGeoPoint(-122.4194, 37.7749)

	user, _ := NewUser(username, sessionID, *location)

	// Test immediately after creation
	age := user.GetAge()
	if age > time.Second {
		t.Errorf("GetAge() = %v, expected less than 1 second for new user", age)
	}

	// Test with manually set creation time
	user.CreatedAt = time.Now().Add(-2 * time.Hour)
	age = user.GetAge()
	expectedAge := 2 * time.Hour
	if age < expectedAge-time.Minute || age > expectedAge+time.Minute {
		t.Errorf("GetAge() = %v, expected approximately %v", age, expectedAge)
	}
}

func TestUser_GetTimeSinceLastActivity(t *testing.T) {
	username := "testuser"
	sessionID := "session-123"
	location, _ := NewGeoPoint(-122.4194, 37.7749)

	user, _ := NewUser(username, sessionID, *location)

	// Test immediately after creation
	timeSince := user.GetTimeSinceLastActivity()
	if timeSince > time.Second {
		t.Errorf("GetTimeSinceLastActivity() = %v, expected less than 1 second for new user", timeSince)
	}

	// Test with manually set last active time
	user.LastActive = time.Now().Add(-30 * time.Minute)
	timeSince = user.GetTimeSinceLastActivity()
	expectedTime := 30 * time.Minute
	if timeSince < expectedTime-time.Minute || timeSince > expectedTime+time.Minute {
		t.Errorf("GetTimeSinceLastActivity() = %v, expected approximately %v", timeSince, expectedTime)
	}
}

func TestUser_Validate(t *testing.T) {
	location, _ := NewGeoPoint(-122.4194, 37.7749)

	tests := []struct {
		name      string
		user      *User
		expectErr bool
		errField  string
	}{
		{
			name: "Valid user",
			user: &User{
				ID:         primitive.NewObjectID(),
				Username:   "testuser",
				SessionID:  "session-123",
				Location:   *location,
				CreatedAt:  time.Now(),
				LastActive: time.Now(),
			},
			expectErr: false,
		},
		{
			name: "Empty username",
			user: &User{
				ID:         primitive.NewObjectID(),
				Username:   "",
				SessionID:  "session-123",
				Location:   *location,
				CreatedAt:  time.Now(),
				LastActive: time.Now(),
			},
			expectErr: true,
			errField:  "username",
		},
		{
			name: "Username too long",
			user: &User{
				ID:         primitive.NewObjectID(),
				Username:   "this_is_a_very_long_username_that_exceeds_the_maximum_allowed_length_of_50_characters",
				SessionID:  "session-123",
				Location:   *location,
				CreatedAt:  time.Now(),
				LastActive: time.Now(),
			},
			expectErr: true,
			errField:  "username",
		},
		{
			name: "Empty session ID",
			user: &User{
				ID:         primitive.NewObjectID(),
				Username:   "testuser",
				SessionID:  "",
				Location:   *location,
				CreatedAt:  time.Now(),
				LastActive: time.Now(),
			},
			expectErr: true,
			errField:  "session_id",
		},
		{
			name: "Invalid location type",
			user: &User{
				ID:        primitive.NewObjectID(),
				Username:  "testuser",
				SessionID: "session-123",
				Location: GeoPoint{
					Type:        "LineString",
					Coordinates: [2]float64{-122.4194, 37.7749},
				},
				CreatedAt:  time.Now(),
				LastActive: time.Now(),
			},
			expectErr: true,
			errField:  "location",
		},
		{
			name: "Invalid coordinates",
			user: &User{
				ID:        primitive.NewObjectID(),
				Username:  "testuser",
				SessionID: "session-123",
				Location: GeoPoint{
					Type:        "Point",
					Coordinates: [2]float64{200, 37.7749}, // Invalid longitude
				},
				CreatedAt:  time.Now(),
				LastActive: time.Now(),
			},
			expectErr: true,
			errField:  "location",
		},
		{
			name: "Zero CreatedAt",
			user: &User{
				ID:         primitive.NewObjectID(),
				Username:   "testuser",
				SessionID:  "session-123",
				Location:   *location,
				CreatedAt:  time.Time{},
				LastActive: time.Now(),
			},
			expectErr: true,
			errField:  "created_at",
		},
		{
			name: "Zero LastActive",
			user: &User{
				ID:         primitive.NewObjectID(),
				Username:   "testuser",
				SessionID:  "session-123",
				Location:   *location,
				CreatedAt:  time.Now(),
				LastActive: time.Time{},
			},
			expectErr: true,
			errField:  "last_active",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.user.Validate()
			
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

func TestUser_IsActive(t *testing.T) {
	username := "testuser"
	sessionID := "session-123"
	location, _ := NewGeoPoint(-122.4194, 37.7749)

	tests := []struct {
		name       string
		lastActive time.Time
		threshold  time.Duration
		expected   bool
	}{
		{
			name:       "Recently active",
			lastActive: time.Now().Add(-5 * time.Minute),
			threshold:  10 * time.Minute,
			expected:   true,
		},
		{
			name:       "Not recently active",
			lastActive: time.Now().Add(-15 * time.Minute),
			threshold:  10 * time.Minute,
			expected:   false,
		},
		{
			name:       "Exactly at threshold",
			lastActive: time.Now().Add(-10 * time.Minute),
			threshold:  10 * time.Minute,
			expected:   false,
		},
		{
			name:       "Just within threshold",
			lastActive: time.Now().Add(-10*time.Minute + 1*time.Second),
			threshold:  10 * time.Minute,
			expected:   true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			user, _ := NewUser(username, sessionID, *location)
			user.LastActive = tt.lastActive

			result := user.IsActive(tt.threshold)
			if result != tt.expected {
				t.Errorf("IsActive() = %v, expected %v", result, tt.expected)
			}
		})
	}
}

func TestUser_GetLocationString(t *testing.T) {
	username := "testuser"
	sessionID := "session-123"
	location, _ := NewGeoPoint(-122.4194, 37.7749)

	user, _ := NewUser(username, sessionID, *location)

	locationStr := user.GetLocationString()
	expected := "(-122.419400, 37.774900)"

	if locationStr != expected {
		t.Errorf("GetLocationString() = %v, expected %v", locationStr, expected)
	}
}

func TestUser_Clone(t *testing.T) {
	username := "testuser"
	sessionID := "session-123"
	location, _ := NewGeoPoint(-122.4194, 37.7749)

	original, _ := NewUser(username, sessionID, *location)
	original.ID = primitive.NewObjectID()

	clone := original.Clone()

	// Check that all fields are copied
	if clone.ID != original.ID {
		t.Errorf("Clone ID = %v, expected %v", clone.ID, original.ID)
	}

	if clone.Username != original.Username {
		t.Errorf("Clone Username = %v, expected %v", clone.Username, original.Username)
	}

	if clone.SessionID != original.SessionID {
		t.Errorf("Clone SessionID = %v, expected %v", clone.SessionID, original.SessionID)
	}

	if clone.Location != original.Location {
		t.Errorf("Clone Location = %v, expected %v", clone.Location, original.Location)
	}

	if clone.CreatedAt != original.CreatedAt {
		t.Errorf("Clone CreatedAt = %v, expected %v", clone.CreatedAt, original.CreatedAt)
	}

	if clone.LastActive != original.LastActive {
		t.Errorf("Clone LastActive = %v, expected %v", clone.LastActive, original.LastActive)
	}

	// Check that it's a different instance
	if &clone == &original {
		t.Error("Clone should be a different instance")
	}

	// Modify clone and ensure original is not affected
	clone.Username = "modified"
	if original.Username == "modified" {
		t.Error("Modifying clone should not affect original")
	}
}