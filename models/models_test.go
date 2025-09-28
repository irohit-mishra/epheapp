package models

import (
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

func TestGeoPoint_NewGeoPoint(t *testing.T) {
	tests := []struct {
		name      string
		longitude float64
		latitude  float64
		expectErr bool
	}{
		{
			name:      "Valid coordinates - San Francisco",
			longitude: -122.4194,
			latitude:  37.7749,
			expectErr: false,
		},
		{
			name:      "Valid coordinates - London",
			longitude: -0.1276,
			latitude:  51.5074,
			expectErr: false,
		},
		{
			name:      "Valid coordinates - equator and prime meridian",
			longitude: 0,
			latitude:  0,
			expectErr: false,
		},
		{
			name:      "Valid coordinates - extreme valid longitude",
			longitude: 180,
			latitude:  0,
			expectErr: false,
		},
		{
			name:      "Valid coordinates - extreme valid latitude",
			longitude: 0,
			latitude:  90,
			expectErr: false,
		},
		{
			name:      "Invalid longitude - too high",
			longitude: 181,
			latitude:  0,
			expectErr: true,
		},
		{
			name:      "Invalid longitude - too low",
			longitude: -181,
			latitude:  0,
			expectErr: true,
		},
		{
			name:      "Invalid latitude - too high",
			longitude: 0,
			latitude:  91,
			expectErr: true,
		},
		{
			name:      "Invalid latitude - too low",
			longitude: 0,
			latitude:  -91,
			expectErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			geoPoint, err := NewGeoPoint(tt.longitude, tt.latitude)
			
			if tt.expectErr {
				if err == nil {
					t.Errorf("NewGeoPoint() expected error but got nil")
				}
			} else {
				if err != nil {
					t.Errorf("NewGeoPoint() unexpected error: %v", err)
					return
				}
				
				if geoPoint.Type != "Point" {
					t.Errorf("Type = %v, expected %v", geoPoint.Type, "Point")
				}
				
				if geoPoint.Coordinates[0] != tt.longitude {
					t.Errorf("Longitude = %v, expected %v", geoPoint.Coordinates[0], tt.longitude)
				}
				
				if geoPoint.Coordinates[1] != tt.latitude {
					t.Errorf("Latitude = %v, expected %v", geoPoint.Coordinates[1], tt.latitude)
				}
			}
		})
	}
}

func TestRoomMode_String(t *testing.T) {
	tests := []struct {
		mode     RoomMode
		expected string
	}{
		{Interactive, "interactive"},
		{ReadOnly, "read_only"},
		{RoomMode("unknown"), "unknown"},
	}

	for _, tt := range tests {
		t.Run(string(tt.mode), func(t *testing.T) {
			result := tt.mode.String()
			if result != tt.expected {
				t.Errorf("String() = %v, expected %v", result, tt.expected)
			}
		})
	}
}

func TestRoomMode_IsValid(t *testing.T) {
	tests := []struct {
		mode     RoomMode
		expected bool
	}{
		{Interactive, true},
		{ReadOnly, true},
		{RoomMode("unknown"), false},
		{RoomMode(""), false},
	}

	for _, tt := range tests {
		t.Run(string(tt.mode), func(t *testing.T) {
			result := tt.mode.IsValid()
			if result != tt.expected {
				t.Errorf("IsValid() = %v, expected %v", result, tt.expected)
			}
		})
	}
}

func TestValidationError(t *testing.T) {
	field := "username"
	message := "must be at least 3 characters"

	err := &ValidationError{
		Field:   field,
		Message: message,
	}

	expectedError := "Validation error for field 'username': must be at least 3 characters"
	if err.Error() != expectedError {
		t.Errorf("Error() = %v, expected %v", err.Error(), expectedError)
	}
}

func TestNewValidationError(t *testing.T) {
	field := "email"
	message := "invalid format"

	err := NewValidationError(field, message)

	if err.Field != field {
		t.Errorf("Field = %v, expected %v", err.Field, field)
	}

	if err.Message != message {
		t.Errorf("Message = %v, expected %v", err.Message, message)
	}

	expectedError := "Validation error for field 'email': invalid format"
	if err.Error() != expectedError {
		t.Errorf("Error() = %v, expected %v", err.Error(), expectedError)
	}
}

func TestCreateRoomRequest_Validate(t *testing.T) {
	validLocation, _ := NewGeoPoint(-122.4194, 37.7749)

	tests := []struct {
		name      string
		request   CreateRoomRequest
		expectErr bool
		errField  string
	}{
		{
			name: "Valid request",
			request: CreateRoomRequest{
				Name:        "Test Room",
				Description: "A test room",
				Location:    validLocation,
				Radius:      100,
				Duration:    2,
				Mode:        Interactive,
			},
			expectErr: false,
		},
		{
			name: "Empty name",
			request: CreateRoomRequest{
				Name:        "",
				Description: "A test room",
				Location:    validLocation,
				Radius:      100,
				Duration:    2,
				Mode:        Interactive,
			},
			expectErr: true,
			errField:  "name",
		},
		{
			name: "Name too long",
			request: CreateRoomRequest{
				Name:        "This is a very long room name that exceeds the maximum allowed length of 100 characters for room names",
				Description: "A test room",
				Location:    validLocation,
				Radius:      100,
				Duration:    2,
				Mode:        Interactive,
			},
			expectErr: true,
			errField:  "name",
		},
		{
			name: "Description too long",
			request: CreateRoomRequest{
				Name:        "Test Room",
				Description: "This is a very long description that exceeds the maximum allowed length of 500 characters. " + 
					"Lorem ipsum dolor sit amet, consectetur adipiscing elit. Sed do eiusmod tempor incididunt ut labore et dolore magna aliqua. " +
					"Ut enim ad minim veniam, quis nostrud exercitation ullamco laboris nisi ut aliquip ex ea commodo consequat. " +
					"Duis aute irure dolor in reprehenderit in voluptate velit esse cillum dolore eu fugiat nulla pariatur. " +
					"Excepteur sint occaecat cupidatat non proident, sunt in culpa qui officia deserunt mollit anim id est laborum.",
				Location:    validLocation,
				Radius:      100,
				Duration:    2,
				Mode:        Interactive,
			},
			expectErr: true,
			errField:  "description",
		},
		{
			name: "Invalid radius - too small",
			request: CreateRoomRequest{
				Name:        "Test Room",
				Description: "A test room",
				Location:    validLocation,
				Radius:      5,
				Duration:    2,
				Mode:        Interactive,
			},
			expectErr: true,
			errField:  "radius",
		},
		{
			name: "Invalid radius - too large",
			request: CreateRoomRequest{
				Name:        "Test Room",
				Description: "A test room",
				Location:    validLocation,
				Radius:      1500,
				Duration:    2,
				Mode:        Interactive,
			},
			expectErr: true,
			errField:  "radius",
		},
		{
			name: "Invalid duration - too short",
			request: CreateRoomRequest{
				Name:        "Test Room",
				Description: "A test room",
				Location:    validLocation,
				Radius:      100,
				Duration:    0,
				Mode:        Interactive,
			},
			expectErr: true,
			errField:  "duration",
		},
		{
			name: "Invalid duration - too long",
			request: CreateRoomRequest{
				Name:        "Test Room",
				Description: "A test room",
				Location:    validLocation,
				Radius:      100,
				Duration:    25,
				Mode:        Interactive,
			},
			expectErr: true,
			errField:  "duration",
		},
		{
			name: "Invalid mode",
			request: CreateRoomRequest{
				Name:        "Test Room",
				Description: "A test room",
				Location:    validLocation,
				Radius:      100,
				Duration:    2,
				Mode:        RoomMode("invalid"),
			},
			expectErr: true,
			errField:  "mode",
		},
		{
			name: "Nil location",
			request: CreateRoomRequest{
				Name:        "Test Room",
				Description: "A test room",
				Location:    nil,
				Radius:      100,
				Duration:    2,
				Mode:        Interactive,
			},
			expectErr: true,
			errField:  "location",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.request.Validate()
			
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

func TestJoinRoomRequest_Validate(t *testing.T) {
	validLocation, _ := NewGeoPoint(-122.4194, 37.7749)

	tests := []struct {
		name      string
		request   JoinRoomRequest
		expectErr bool
		errField  string
	}{
		{
			name: "Valid request",
			request: JoinRoomRequest{
				RoomID:   "123456",
				Location: validLocation,
			},
			expectErr: false,
		},
		{
			name: "Empty room ID",
			request: JoinRoomRequest{
				RoomID:   "",
				Location: validLocation,
			},
			expectErr: true,
			errField:  "room_id",
		},
		{
			name: "Invalid room ID format",
			request: JoinRoomRequest{
				RoomID:   "12345",
				Location: validLocation,
			},
			expectErr: true,
			errField:  "room_id",
		},
		{
			name: "Nil location",
			request: JoinRoomRequest{
				RoomID:   "123456",
				Location: nil,
			},
			expectErr: true,
			errField:  "location",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.request.Validate()
			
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

func TestUpdateLocationRequest_Validate(t *testing.T) {
	validLocation, _ := NewGeoPoint(-122.4194, 37.7749)

	tests := []struct {
		name      string
		request   UpdateLocationRequest
		expectErr bool
		errField  string
	}{
		{
			name: "Valid request",
			request: UpdateLocationRequest{
				Location: validLocation,
			},
			expectErr: false,
		},
		{
			name: "Nil location",
			request: UpdateLocationRequest{
				Location: nil,
			},
			expectErr: true,
			errField:  "location",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.request.Validate()
			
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

func TestRoomResponse(t *testing.T) {
	location, _ := NewGeoPoint(-122.4194, 37.7749)
	
	room := &Room{
		ID:           primitive.NewObjectID(),
		RoomID:       "123456",
		Name:         "Test Room",
		Description:  "A test room",
		CreatorID:    "creator-session",
		Location:     *location,
		Radius:       100,
		Duration:     2,
		Mode:         Interactive,
		QRCode:       "qr-code-data",
		Participants: []string{"user1", "user2"},
		CreatedAt:    time.Now(),
		ExpiresAt:    time.Now().Add(2 * time.Hour),
		IsActive:     true,
	}

	response := NewRoomResponse(room)

	if response.RoomID != room.RoomID {
		t.Errorf("RoomID = %v, expected %v", response.RoomID, room.RoomID)
	}

	if response.Name != room.Name {
		t.Errorf("Name = %v, expected %v", response.Name, room.Name)
	}

	if response.Description != room.Description {
		t.Errorf("Description = %v, expected %v", response.Description, room.Description)
	}

	if response.Location != room.Location {
		t.Errorf("Location = %v, expected %v", response.Location, room.Location)
	}

	if response.Radius != room.Radius {
		t.Errorf("Radius = %v, expected %v", response.Radius, room.Radius)
	}

	if response.Mode != room.Mode {
		t.Errorf("Mode = %v, expected %v", response.Mode, room.Mode)
	}

	if response.ParticipantCount != len(room.Participants) {
		t.Errorf("ParticipantCount = %v, expected %v", response.ParticipantCount, len(room.Participants))
	}

	if response.IsActive != room.IsActive {
		t.Errorf("IsActive = %v, expected %v", response.IsActive, room.IsActive)
	}

	if response.CreatedAt != room.CreatedAt {
		t.Errorf("CreatedAt = %v, expected %v", response.CreatedAt, room.CreatedAt)
	}

	if response.ExpiresAt != room.ExpiresAt {
		t.Errorf("ExpiresAt = %v, expected %v", response.ExpiresAt, room.ExpiresAt)
	}
}

func TestUserResponse(t *testing.T) {
	location, _ := NewGeoPoint(-122.4194, 37.7749)
	
	user := &User{
		ID:         primitive.NewObjectID(),
		Username:   "testuser",
		SessionID:  "session-123",
		Location:   *location,
		CreatedAt:  time.Now(),
		LastActive: time.Now(),
	}

	response := NewUserResponse(user)

	if response.Username != user.Username {
		t.Errorf("Username = %v, expected %v", response.Username, user.Username)
	}

	if response.Location != user.Location {
		t.Errorf("Location = %v, expected %v", response.Location, user.Location)
	}

	if response.CreatedAt != user.CreatedAt {
		t.Errorf("CreatedAt = %v, expected %v", response.CreatedAt, user.CreatedAt)
	}

	if response.LastActive != user.LastActive {
		t.Errorf("LastActive = %v, expected %v", response.LastActive, user.LastActive)
	}
}

func TestMessageResponse(t *testing.T) {
	message := &Message{
		ID:        primitive.NewObjectID(),
		RoomID:    "123456",
		UserID:    "user-123",
		Username:  "testuser",
		Content:   "Hello, world!",
		Timestamp: time.Now(),
	}

	response := NewMessageResponse(message)

	if response.ID != message.ID.Hex() {
		t.Errorf("ID = %v, expected %v", response.ID, message.ID.Hex())
	}

	if response.Username != message.Username {
		t.Errorf("Username = %v, expected %v", response.Username, message.Username)
	}

	if response.Content != message.Content {
		t.Errorf("Content = %v, expected %v", response.Content, message.Content)
	}

	if response.Timestamp != message.Timestamp {
		t.Errorf("Timestamp = %v, expected %v", response.Timestamp, message.Timestamp)
	}
}

func TestErrorResponse(t *testing.T) {
	code := "TEST_ERROR"
	message := "Test error message"
	details := "Additional error details"

	response := NewErrorResponse(code, message, details)

	if response.Error != code {
		t.Errorf("Error = %v, expected %v", response.Error, code)
	}

	if response.Message != message {
		t.Errorf("Message = %v, expected %v", response.Message, message)
	}

	if response.Details != details {
		t.Errorf("Details = %v, expected %v", response.Details, details)
	}

	if response.Timestamp.IsZero() {
		t.Error("Timestamp should not be zero")
	}

	// Check timestamp is recent (within last second)
	if time.Since(response.Timestamp) > time.Second {
		t.Error("Timestamp should be recent")
	}
}

func TestSuccessResponse(t *testing.T) {
	data := map[string]interface{}{
		"key1": "value1",
		"key2": 42,
	}

	response := NewSuccessResponse(data)

	if response.Success != true {
		t.Errorf("Success = %v, expected %v", response.Success, true)
	}

	if response.Data == nil {
		t.Error("Data should not be nil")
	}

	// Check that data was copied correctly
	if dataMap, ok := response.Data.(map[string]interface{}); ok {
		if dataMap["key1"] != "value1" {
			t.Errorf("Data key1 = %v, expected %v", dataMap["key1"], "value1")
		}
		if dataMap["key2"] != 42 {
			t.Errorf("Data key2 = %v, expected %v", dataMap["key2"], 42)
		}
	} else {
		t.Errorf("Data should be map[string]interface{}, got %T", response.Data)
	}

	if response.Timestamp.IsZero() {
		t.Error("Timestamp should not be zero")
	}
}