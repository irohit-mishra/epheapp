package models

import (
	"strings"
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

// User represents a user in the system
type User struct {
	ID         primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	Username   string            `bson:"username" json:"username"`
	SessionID  string            `bson:"session_id" json:"session_id"`
	Location   GeoPoint          `bson:"location" json:"location"`
	CreatedAt  time.Time         `bson:"created_at" json:"created_at"`
	LastActive time.Time         `bson:"last_active" json:"last_active"`
}

// NewUser creates a new user with validation
func NewUser(username, sessionID string, location GeoPoint) (*User, error) {
	user := &User{
		Username:   username,
		SessionID:  sessionID,
		Location:   location,
		CreatedAt:  time.Now(),
		LastActive: time.Now(),
	}

	if err := user.Validate(); err != nil {
		return nil, err
	}

	return user, nil
}

// Validate validates the user data
func (u *User) Validate() error {
	if err := u.validateUsername(); err != nil {
		return err
	}

	if err := u.validateSessionID(); err != nil {
		return err
	}

	if err := u.Location.IsValid(); err != nil {
		return NewValidationError("location", err.Error())
	}

	if u.CreatedAt.IsZero() {
		return NewValidationError("created_at", "created_at cannot be zero")
	}

	if u.LastActive.IsZero() {
		return NewValidationError("last_active", "last_active cannot be zero")
	}

	return nil
}

// validateUsername validates the username field
func (u *User) validateUsername() error {
	if strings.TrimSpace(u.Username) == "" {
		return NewValidationError("username", "username cannot be empty")
	}

	if len(u.Username) < 3 {
		return NewValidationError("username", "username must be at least 3 characters long")
	}

	if len(u.Username) > 50 {
		return NewValidationError("username", "username cannot exceed 50 characters")
	}

	// Check for valid characters (alphanumeric, underscore, hyphen)
	for _, char := range u.Username {
		if !((char >= 'a' && char <= 'z') || 
			 (char >= 'A' && char <= 'Z') || 
			 (char >= '0' && char <= '9') || 
			 char == '_' || char == '-') {
			return NewValidationError("username", "username can only contain letters, numbers, underscores, and hyphens")
		}
	}

	return nil
}

// validateSessionID validates the session ID field
func (u *User) validateSessionID() error {
	if strings.TrimSpace(u.SessionID) == "" {
		return NewValidationError("session_id", "session_id cannot be empty")
	}

	if len(u.SessionID) < 10 {
		return NewValidationError("session_id", "session_id must be at least 10 characters long")
	}

	return nil
}

// UpdateLocation updates the user's location and last active time
func (u *User) UpdateLocation(location GeoPoint) error {
	if err := location.IsValid(); err != nil {
		return NewValidationError("location", err.Error())
	}

	u.Location = location
	u.LastActive = time.Now()
	return nil
}

// UpdateLastActive updates the user's last active time
func (u *User) UpdateLastActive() {
	u.LastActive = time.Now()
}

// IsActive checks if the user has been active within the specified duration
func (u *User) IsActive(within time.Duration) bool {
	return time.Since(u.LastActive) <= within
}