package models

import (
	"strings"
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

// UserRoomHistory represents a user's history with a specific room
type UserRoomHistory struct {
	ID         primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	UserID     string            `bson:"user_id" json:"user_id"`
	RoomID     string            `bson:"room_id" json:"room_id"`
	JoinedAt   time.Time         `bson:"joined_at" json:"joined_at"`
	LastActive time.Time         `bson:"last_active" json:"last_active"`
}

// NewUserRoomHistory creates a new user room history entry with validation
func NewUserRoomHistory(userID, roomID string) (*UserRoomHistory, error) {
	now := time.Now()
	history := &UserRoomHistory{
		UserID:     userID,
		RoomID:     roomID,
		JoinedAt:   now,
		LastActive: now,
	}

	if err := history.Validate(); err != nil {
		return nil, err
	}

	return history, nil
}

// Validate validates the user room history data
func (urh *UserRoomHistory) Validate() error {
	if err := urh.validateUserID(); err != nil {
		return err
	}

	if err := urh.validateRoomID(); err != nil {
		return err
	}

	if urh.JoinedAt.IsZero() {
		return NewValidationError("joined_at", "joined_at cannot be zero")
	}

	if urh.LastActive.IsZero() {
		return NewValidationError("last_active", "last_active cannot be zero")
	}

	if urh.LastActive.Before(urh.JoinedAt) {
		return NewValidationError("last_active", "last_active cannot be before joined_at")
	}

	return nil
}

// validateUserID validates the user ID field
func (urh *UserRoomHistory) validateUserID() error {
	if strings.TrimSpace(urh.UserID) == "" {
		return NewValidationError("user_id", "user_id cannot be empty")
	}

	return nil
}

// validateRoomID validates the room ID field
func (urh *UserRoomHistory) validateRoomID() error {
	if strings.TrimSpace(urh.RoomID) == "" {
		return NewValidationError("room_id", "room_id cannot be empty")
	}

	return nil
}

// UpdateLastActive updates the last active timestamp
func (urh *UserRoomHistory) UpdateLastActive() {
	urh.LastActive = time.Now()
}

// TimeSinceJoined returns the duration since the user joined the room
func (urh *UserRoomHistory) TimeSinceJoined() time.Duration {
	return time.Since(urh.JoinedAt)
}

// TimeSinceLastActive returns the duration since the user was last active in the room
func (urh *UserRoomHistory) TimeSinceLastActive() time.Duration {
	return time.Since(urh.LastActive)
}

// IsRecentlyActive checks if the user has been active in the room within the specified duration
func (urh *UserRoomHistory) IsRecentlyActive(within time.Duration) bool {
	return time.Since(urh.LastActive) <= within
}