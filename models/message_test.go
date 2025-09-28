package models

import (
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

func TestNewMessage(t *testing.T) {
	roomID := "123456"
	userID := "user-123"
	username := "testuser"
	content := "Hello, world!"

	message, err := NewMessage(roomID, userID, username, content)

	if err != nil {
		t.Fatalf("NewMessage() unexpected error: %v", err)
	}

	if message == nil {
		t.Fatal("NewMessage() should return a non-nil message")
	}

	if message.RoomID != roomID {
		t.Errorf("RoomID = %v, expected %v", message.RoomID, roomID)
	}

	if message.UserID != userID {
		t.Errorf("UserID = %v, expected %v", message.UserID, userID)
	}

	if message.Username != username {
		t.Errorf("Username = %v, expected %v", message.Username, username)
	}

	if message.Content != content {
		t.Errorf("Content = %v, expected %v", message.Content, content)
	}

	if message.Timestamp.IsZero() {
		t.Error("Timestamp should not be zero")
	}

	// Check timestamp is recent (within last second)
	if time.Since(message.Timestamp) > time.Second {
		t.Error("Timestamp should be recent")
	}
}

func TestNewMessage_InvalidInput(t *testing.T) {
	tests := []struct {
		name     string
		roomID   string
		userID   string
		username string
		content  string
		expectErr bool
	}{
		{
			name:     "Empty room ID",
			roomID:   "",
			userID:   "user-123",
			username: "testuser",
			content:  "Hello, world!",
			expectErr: true,
		},
		{
			name:     "Empty user ID",
			roomID:   "123456",
			userID:   "",
			username: "testuser",
			content:  "Hello, world!",
			expectErr: true,
		},
		{
			name:     "Empty username",
			roomID:   "123456",
			userID:   "user-123",
			username: "",
			content:  "Hello, world!",
			expectErr: true,
		},
		{
			name:     "Empty content",
			roomID:   "123456",
			userID:   "user-123",
			username: "testuser",
			content:  "",
			expectErr: true,
		},
		{
			name:     "Content too long",
			roomID:   "123456",
			userID:   "user-123",
			username: "testuser",
			content:  string(make([]byte, 1001)), // 1001 characters
			expectErr: true,
		},
		{
			name:     "Valid message",
			roomID:   "123456",
			userID:   "user-123",
			username: "testuser",
			content:  "Hello, world!",
			expectErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			message, err := NewMessage(tt.roomID, tt.userID, tt.username, tt.content)

			if tt.expectErr {
				if err == nil {
					t.Error("NewMessage() expected error but got nil")
				}
				if message != nil {
					t.Error("NewMessage() should return nil message for invalid input")
				}
			} else {
				if err != nil {
					t.Errorf("NewMessage() unexpected error: %v", err)
				}
				if message == nil {
					t.Error("NewMessage() should return non-nil message for valid input")
				}
			}
		})
	}
}

func TestMessage_Validate(t *testing.T) {
	tests := []struct {
		name      string
		message   *Message
		expectErr bool
		errField  string
	}{
		{
			name: "Valid message",
			message: &Message{
				ID:        primitive.NewObjectID(),
				RoomID:    "123456",
				UserID:    "user-123",
				Username:  "testuser",
				Content:   "Hello, world!",
				Timestamp: time.Now(),
			},
			expectErr: false,
		},
		{
			name: "Empty room ID",
			message: &Message{
				ID:        primitive.NewObjectID(),
				RoomID:    "",
				UserID:    "user-123",
				Username:  "testuser",
				Content:   "Hello, world!",
				Timestamp: time.Now(),
			},
			expectErr: true,
			errField:  "room_id",
		},
		{
			name: "Empty user ID",
			message: &Message{
				ID:        primitive.NewObjectID(),
				RoomID:    "123456",
				UserID:    "",
				Username:  "testuser",
				Content:   "Hello, world!",
				Timestamp: time.Now(),
			},
			expectErr: true,
			errField:  "user_id",
		},
		{
			name: "Empty username",
			message: &Message{
				ID:        primitive.NewObjectID(),
				RoomID:    "123456",
				UserID:    "user-123",
				Username:  "",
				Content:   "Hello, world!",
				Timestamp: time.Now(),
			},
			expectErr: true,
			errField:  "username",
		},
		{
			name: "Username too long",
			message: &Message{
				ID:        primitive.NewObjectID(),
				RoomID:    "123456",
				UserID:    "user-123",
				Username:  "this_is_a_very_long_username_that_exceeds_the_maximum_allowed_length_of_50_characters",
				Content:   "Hello, world!",
				Timestamp: time.Now(),
			},
			expectErr: true,
			errField:  "username",
		},
		{
			name: "Empty content",
			message: &Message{
				ID:        primitive.NewObjectID(),
				RoomID:    "123456",
				UserID:    "user-123",
				Username:  "testuser",
				Content:   "",
				Timestamp: time.Now(),
			},
			expectErr: true,
			errField:  "content",
		},
		{
			name: "Content too long",
			message: &Message{
				ID:        primitive.NewObjectID(),
				RoomID:    "123456",
				UserID:    "user-123",
				Username:  "testuser",
				Content:   string(make([]byte, 1001)), // 1001 characters
				Timestamp: time.Now(),
			},
			expectErr: true,
			errField:  "content",
		},
		{
			name: "Zero timestamp",
			message: &Message{
				ID:        primitive.NewObjectID(),
				RoomID:    "123456",
				UserID:    "user-123",
				Username:  "testuser",
				Content:   "Hello, world!",
				Timestamp: time.Time{},
			},
			expectErr: true,
			errField:  "timestamp",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.message.Validate()
			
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

func TestMessage_GetAge(t *testing.T) {
	roomID := "123456"
	userID := "user-123"
	username := "testuser"
	content := "Hello, world!"

	message, _ := NewMessage(roomID, userID, username, content)

	// Test immediately after creation
	age := message.GetAge()
	if age > time.Second {
		t.Errorf("GetAge() = %v, expected less than 1 second for new message", age)
	}

	// Test with manually set timestamp
	message.Timestamp = time.Now().Add(-30 * time.Minute)
	age = message.GetAge()
	expectedAge := 30 * time.Minute
	if age < expectedAge-time.Minute || age > expectedAge+time.Minute {
		t.Errorf("GetAge() = %v, expected approximately %v", age, expectedAge)
	}
}

func TestMessage_IsRecent(t *testing.T) {
	roomID := "123456"
	userID := "user-123"
	username := "testuser"
	content := "Hello, world!"

	tests := []struct {
		name      string
		timestamp time.Time
		threshold time.Duration
		expected  bool
	}{
		{
			name:      "Recent message",
			timestamp: time.Now().Add(-5 * time.Minute),
			threshold: 10 * time.Minute,
			expected:  true,
		},
		{
			name:      "Old message",
			timestamp: time.Now().Add(-15 * time.Minute),
			threshold: 10 * time.Minute,
			expected:  false,
		},
		{
			name:      "Exactly at threshold",
			timestamp: time.Now().Add(-10 * time.Minute),
			threshold: 10 * time.Minute,
			expected:  false,
		},
		{
			name:      "Just within threshold",
			timestamp: time.Now().Add(-10*time.Minute + 1*time.Second),
			threshold: 10 * time.Minute,
			expected:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			message, _ := NewMessage(roomID, userID, username, content)
			message.Timestamp = tt.timestamp

			result := message.IsRecent(tt.threshold)
			if result != tt.expected {
				t.Errorf("IsRecent() = %v, expected %v", result, tt.expected)
			}
		})
	}
}

func TestMessage_GetContentPreview(t *testing.T) {
	roomID := "123456"
	userID := "user-123"
	username := "testuser"

	tests := []struct {
		name     string
		content  string
		maxLen   int
		expected string
	}{
		{
			name:     "Short content",
			content:  "Hello!",
			maxLen:   50,
			expected: "Hello!",
		},
		{
			name:     "Long content - truncated",
			content:  "This is a very long message that should be truncated",
			maxLen:   20,
			expected: "This is a very lo...",
		},
		{
			name:     "Exact length",
			content:  "Exactly twenty chars",
			maxLen:   20,
			expected: "Exactly twenty chars",
		},
		{
			name:     "One character over",
			content:  "Twenty one characters",
			maxLen:   20,
			expected: "Twenty one charac...",
		},
		{
			name:     "Empty content",
			content:  "",
			maxLen:   20,
			expected: "",
		},
		{
			name:     "Max length zero",
			content:  "Hello",
			maxLen:   0,
			expected: "...",
		},
		{
			name:     "Max length less than ellipsis",
			content:  "Hello",
			maxLen:   2,
			expected: "...",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			message, _ := NewMessage(roomID, userID, username, tt.content)

			result := message.GetContentPreview(tt.maxLen)
			if result != tt.expected {
				t.Errorf("GetContentPreview(%d) = %v, expected %v", tt.maxLen, result, tt.expected)
			}
		})
	}
}

func TestMessage_IsByUser(t *testing.T) {
	roomID := "123456"
	userID := "user-123"
	username := "testuser"
	content := "Hello, world!"

	message, _ := NewMessage(roomID, userID, username, content)

	tests := []struct {
		name     string
		testUserID string
		expected bool
	}{
		{
			name:     "Same user ID",
			testUserID: userID,
			expected: true,
		},
		{
			name:     "Different user ID",
			testUserID: "different-user",
			expected: false,
		},
		{
			name:     "Empty user ID",
			testUserID: "",
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := message.IsByUser(tt.testUserID)
			if result != tt.expected {
				t.Errorf("IsByUser(%v) = %v, expected %v", tt.testUserID, result, tt.expected)
			}
		})
	}
}

func TestMessage_IsInRoom(t *testing.T) {
	roomID := "123456"
	userID := "user-123"
	username := "testuser"
	content := "Hello, world!"

	message, _ := NewMessage(roomID, userID, username, content)

	tests := []struct {
		name       string
		testRoomID string
		expected   bool
	}{
		{
			name:       "Same room ID",
			testRoomID: roomID,
			expected:   true,
		},
		{
			name:       "Different room ID",
			testRoomID: "different-room",
			expected:   false,
		},
		{
			name:       "Empty room ID",
			testRoomID: "",
			expected:   false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := message.IsInRoom(tt.testRoomID)
			if result != tt.expected {
				t.Errorf("IsInRoom(%v) = %v, expected %v", tt.testRoomID, result, tt.expected)
			}
		})
	}
}

func TestMessage_Clone(t *testing.T) {
	roomID := "123456"
	userID := "user-123"
	username := "testuser"
	content := "Hello, world!"

	original, _ := NewMessage(roomID, userID, username, content)
	original.ID = primitive.NewObjectID()

	clone := original.Clone()

	// Check that all fields are copied
	if clone.ID != original.ID {
		t.Errorf("Clone ID = %v, expected %v", clone.ID, original.ID)
	}

	if clone.RoomID != original.RoomID {
		t.Errorf("Clone RoomID = %v, expected %v", clone.RoomID, original.RoomID)
	}

	if clone.UserID != original.UserID {
		t.Errorf("Clone UserID = %v, expected %v", clone.UserID, original.UserID)
	}

	if clone.Username != original.Username {
		t.Errorf("Clone Username = %v, expected %v", clone.Username, original.Username)
	}

	if clone.Content != original.Content {
		t.Errorf("Clone Content = %v, expected %v", clone.Content, original.Content)
	}

	if clone.Timestamp != original.Timestamp {
		t.Errorf("Clone Timestamp = %v, expected %v", clone.Timestamp, original.Timestamp)
	}

	// Check that it's a different instance
	if &clone == &original {
		t.Error("Clone should be a different instance")
	}

	// Modify clone and ensure original is not affected
	clone.Content = "Modified content"
	if original.Content == "Modified content" {
		t.Error("Modifying clone should not affect original")
	}
}

func TestMessage_SanitizeContent(t *testing.T) {
	roomID := "123456"
	userID := "user-123"
	username := "testuser"

	tests := []struct {
		name     string
		content  string
		expected string
	}{
		{
			name:     "Normal content",
			content:  "Hello, world!",
			expected: "Hello, world!",
		},
		{
			name:     "Content with extra spaces",
			content:  "  Hello,   world!  ",
			expected: "Hello, world!",
		},
		{
			name:     "Content with tabs and newlines",
			content:  "Hello,\t\nworld!",
			expected: "Hello, world!",
		},
		{
			name:     "Content with multiple spaces",
			content:  "Hello,     world!",
			expected: "Hello, world!",
		},
		{
			name:     "Empty content",
			content:  "",
			expected: "",
		},
		{
			name:     "Only whitespace",
			content:  "   \t\n   ",
			expected: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			message, _ := NewMessage(roomID, userID, username, "temp")
			message.Content = tt.content

			message.SanitizeContent()

			if message.Content != tt.expected {
				t.Errorf("SanitizeContent() result = %v, expected %v", message.Content, tt.expected)
			}
		})
	}
}

func TestMessage_GetFormattedTimestamp(t *testing.T) {
	roomID := "123456"
	userID := "user-123"
	username := "testuser"
	content := "Hello, world!"

	message, _ := NewMessage(roomID, userID, username, content)

	// Test with a specific timestamp
	testTime := time.Date(2023, 12, 25, 15, 30, 45, 0, time.UTC)
	message.Timestamp = testTime

	formatted := message.GetFormattedTimestamp()

	// Should be in RFC3339 format
	expected := testTime.Format(time.RFC3339)
	if formatted != expected {
		t.Errorf("GetFormattedTimestamp() = %v, expected %v", formatted, expected)
	}
}

func TestMessage_GetWordCount(t *testing.T) {
	roomID := "123456"
	userID := "user-123"
	username := "testuser"

	tests := []struct {
		name     string
		content  string
		expected int
	}{
		{
			name:     "Single word",
			content:  "Hello",
			expected: 1,
		},
		{
			name:     "Multiple words",
			content:  "Hello, world!",
			expected: 2,
		},
		{
			name:     "Words with extra spaces",
			content:  "  Hello,   world!  ",
			expected: 2,
		},
		{
			name:     "Empty content",
			content:  "",
			expected: 0,
		},
		{
			name:     "Only whitespace",
			content:  "   \t\n   ",
			expected: 0,
		},
		{
			name:     "Sentence with punctuation",
			content:  "Hello, how are you today?",
			expected: 5,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			message, _ := NewMessage(roomID, userID, username, tt.content)

			result := message.GetWordCount()
			if result != tt.expected {
				t.Errorf("GetWordCount() = %v, expected %v", result, tt.expected)
			}
		})
	}
}