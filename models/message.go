package models

import (
	"strings"
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

// Message represents a chat message in the system
type Message struct {
	ID        primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	RoomID    string            `bson:"room_id" json:"room_id"`
	UserID    string            `bson:"user_id" json:"user_id"`
	Username  string            `bson:"username" json:"username"`
	Content   string            `bson:"content" json:"content"`
	Timestamp time.Time         `bson:"timestamp" json:"timestamp"`
}

// SendMessageRequest represents the request to send a message
type SendMessageRequest struct {
	Content string `json:"content" binding:"required"`
}

// NewMessage creates a new message with validation
func NewMessage(roomID, userID, username, content string) (*Message, error) {
	message := &Message{
		RoomID:    roomID,
		UserID:    userID,
		Username:  username,
		Content:   content,
		Timestamp: time.Now(),
	}

	if err := message.Validate(); err != nil {
		return nil, err
	}

	return message, nil
}

// Validate validates the message data
func (m *Message) Validate() error {
	if err := m.validateRoomID(); err != nil {
		return err
	}

	if err := m.validateUserID(); err != nil {
		return err
	}

	if err := m.validateUsername(); err != nil {
		return err
	}

	if err := m.validateContent(); err != nil {
		return err
	}

	if m.Timestamp.IsZero() {
		return NewValidationError("timestamp", "timestamp cannot be zero")
	}

	return nil
}

// validateRoomID validates the room ID field
func (m *Message) validateRoomID() error {
	if strings.TrimSpace(m.RoomID) == "" {
		return NewValidationError("room_id", "room_id cannot be empty")
	}

	return nil
}

// validateUserID validates the user ID field
func (m *Message) validateUserID() error {
	if strings.TrimSpace(m.UserID) == "" {
		return NewValidationError("user_id", "user_id cannot be empty")
	}

	return nil
}

// validateUsername validates the username field
func (m *Message) validateUsername() error {
	if strings.TrimSpace(m.Username) == "" {
		return NewValidationError("username", "username cannot be empty")
	}

	if len(m.Username) > 50 {
		return NewValidationError("username", "username cannot exceed 50 characters")
	}

	return nil
}

// validateContent validates the message content field
func (m *Message) validateContent() error {
	content := strings.TrimSpace(m.Content)
	if content == "" {
		return NewValidationError("content", "message content cannot be empty")
	}

	if len(content) > 1000 {
		return NewValidationError("content", "message content cannot exceed 1000 characters")
	}

	// Update the content with trimmed version
	m.Content = content
	return nil
}

// SanitizeContent sanitizes the message content by removing potentially harmful content
func (m *Message) SanitizeContent() {
	// Remove leading and trailing whitespace
	m.Content = strings.TrimSpace(m.Content)
	
	// Replace multiple consecutive whitespaces with single space
	for strings.Contains(m.Content, "  ") {
		m.Content = strings.ReplaceAll(m.Content, "  ", " ")
	}
	
	// Remove null bytes and other control characters
	m.Content = strings.ReplaceAll(m.Content, "\x00", "")
	m.Content = strings.ReplaceAll(m.Content, "\r", "")
}

// IsFromUser checks if the message is from the specified user
func (m *Message) IsFromUser(userID string) bool {
	return m.UserID == userID
}

// Age returns the age of the message
func (m *Message) Age() time.Duration {
	return time.Since(m.Timestamp)
}