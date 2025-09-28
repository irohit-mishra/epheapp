package models

import (
	"strings"
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

// Room represents a chat room in the system
type Room struct {
	ID           primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	RoomID       string            `bson:"room_id" json:"room_id"` // 6-digit code
	Name         string            `bson:"name" json:"name"`
	Description  string            `bson:"description,omitempty" json:"description"`
	CreatorID    string            `bson:"creator_id" json:"creator_id"`
	Location     GeoPoint          `bson:"location" json:"location"`
	Radius       int               `bson:"radius" json:"radius"` // meters
	Duration     int               `bson:"duration" json:"duration"` // hours
	Mode         RoomMode          `bson:"mode" json:"mode"`
	QRCode       string            `bson:"qr_code" json:"qr_code"`
	Participants []string          `bson:"participants" json:"participants"`
	CreatedAt    time.Time         `bson:"created_at" json:"created_at"`
	ExpiresAt    time.Time         `bson:"expires_at" json:"expires_at"`
	IsActive     bool              `bson:"is_active" json:"is_active"`
}

// CreateRoomRequest represents the request to create a new room
type CreateRoomRequest struct {
	Name        string   `json:"name" binding:"required"`
	Description string   `json:"description"`
	Location    GeoPoint `json:"location" binding:"required"`
	Radius      int      `json:"radius" binding:"required,min=10,max=1000"`
	Duration    int      `json:"duration" binding:"required,min=1,max=24"`
	Mode        RoomMode `json:"mode" binding:"required"`
}

// NewRoom creates a new room with validation
func NewRoom(roomID, creatorID string, req CreateRoomRequest, qrCode string) (*Room, error) {
	now := time.Now()
	expiresAt := now.Add(time.Duration(req.Duration) * time.Hour)

	room := &Room{
		RoomID:       roomID,
		Name:         req.Name,
		Description:  req.Description,
		CreatorID:    creatorID,
		Location:     req.Location,
		Radius:       req.Radius,
		Duration:     req.Duration,
		Mode:         req.Mode,
		QRCode:       qrCode,
		Participants: []string{creatorID},
		CreatedAt:    now,
		ExpiresAt:    expiresAt,
		IsActive:     true,
	}

	if err := room.Validate(); err != nil {
		return nil, err
	}

	return room, nil
}

// Validate validates the room data
func (r *Room) Validate() error {
	if err := r.validateRoomID(); err != nil {
		return err
	}

	if err := r.validateName(); err != nil {
		return err
	}

	if err := r.validateCreatorID(); err != nil {
		return err
	}

	if err := r.Location.IsValid(); err != nil {
		return NewValidationError("location", err.Error())
	}

	if err := r.validateRadius(); err != nil {
		return err
	}

	if err := r.validateDuration(); err != nil {
		return err
	}

	if !r.Mode.IsValid() {
		return NewValidationError("mode", "invalid room mode")
	}

	if r.CreatedAt.IsZero() {
		return NewValidationError("created_at", "created_at cannot be zero")
	}

	if r.ExpiresAt.IsZero() {
		return NewValidationError("expires_at", "expires_at cannot be zero")
	}

	if r.ExpiresAt.Before(r.CreatedAt) {
		return NewValidationError("expires_at", "expires_at must be after created_at")
	}

	return nil
}

// validateRoomID validates the room ID field
func (r *Room) validateRoomID() error {
	if strings.TrimSpace(r.RoomID) == "" {
		return NewValidationError("room_id", "room_id cannot be empty")
	}

	if len(r.RoomID) != 6 {
		return NewValidationError("room_id", "room_id must be exactly 6 characters")
	}

	// Check if room ID contains only digits
	for _, char := range r.RoomID {
		if char < '0' || char > '9' {
			return NewValidationError("room_id", "room_id must contain only digits")
		}
	}

	return nil
}

// validateName validates the room name field
func (r *Room) validateName() error {
	if strings.TrimSpace(r.Name) == "" {
		return NewValidationError("name", "name cannot be empty")
	}

	if len(r.Name) < 3 {
		return NewValidationError("name", "name must be at least 3 characters long")
	}

	if len(r.Name) > 100 {
		return NewValidationError("name", "name cannot exceed 100 characters")
	}

	return nil
}

// validateCreatorID validates the creator ID field
func (r *Room) validateCreatorID() error {
	if strings.TrimSpace(r.CreatorID) == "" {
		return NewValidationError("creator_id", "creator_id cannot be empty")
	}

	return nil
}

// validateRadius validates the radius field
func (r *Room) validateRadius() error {
	if r.Radius < 10 {
		return NewValidationError("radius", "radius must be at least 10 meters")
	}

	if r.Radius > 1000 {
		return NewValidationError("radius", "radius cannot exceed 1000 meters")
	}

	return nil
}

// validateDuration validates the duration field
func (r *Room) validateDuration() error {
	if r.Duration < 1 {
		return NewValidationError("duration", "duration must be at least 1 hour")
	}

	if r.Duration > 24 {
		return NewValidationError("duration", "duration cannot exceed 24 hours")
	}

	return nil
}

// AddParticipant adds a participant to the room
func (r *Room) AddParticipant(userID string) error {
	if strings.TrimSpace(userID) == "" {
		return NewValidationError("user_id", "user_id cannot be empty")
	}

	// Check if user is already a participant
	for _, participant := range r.Participants {
		if participant == userID {
			return nil // User already in room
		}
	}

	r.Participants = append(r.Participants, userID)
	return nil
}

// RemoveParticipant removes a participant from the room
func (r *Room) RemoveParticipant(userID string) {
	for i, participant := range r.Participants {
		if participant == userID {
			r.Participants = append(r.Participants[:i], r.Participants[i+1:]...)
			break
		}
	}
}

// IsParticipant checks if a user is a participant in the room
func (r *Room) IsParticipant(userID string) bool {
	for _, participant := range r.Participants {
		if participant == userID {
			return true
		}
	}
	return false
}

// IsExpired checks if the room has expired
func (r *Room) IsExpired() bool {
	return time.Now().After(r.ExpiresAt)
}

// IsCreator checks if the given user ID is the room creator
func (r *Room) IsCreator(userID string) bool {
	return r.CreatorID == userID
}

// ParticipantCount returns the number of participants in the room
func (r *Room) ParticipantCount() int {
	return len(r.Participants)
}

// TimeRemaining returns the time remaining before the room expires
func (r *Room) TimeRemaining() time.Duration {
	if r.IsExpired() {
		return 0
	}
	return time.Until(r.ExpiresAt)
}