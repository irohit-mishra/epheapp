package services

import (
	"context"
	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
	"hyperlocal-chat-app/models"
)

// MessageRepository interface for dependency injection
type MessageRepository interface {
	SaveMessage(ctx context.Context, message *models.Message) error
	GetMessagesByRoom(ctx context.Context, roomID string, limit int) ([]*models.Message, error)
	GetRecentMessagesByRoom(ctx context.Context, roomID string, since time.Time, limit int) ([]*models.Message, error)
	GetMessageByID(ctx context.Context, messageID primitive.ObjectID) (*models.Message, error)
	DeleteMessagesByRoom(ctx context.Context, roomID string) error
	DeleteExpiredMessages(ctx context.Context, olderThan time.Time) (int64, error)
	GetMessageCount(ctx context.Context, roomID string) (int64, error)
	GetMessagesByUser(ctx context.Context, roomID, userID string, limit int) ([]*models.Message, error)
	GetLatestMessageInRoom(ctx context.Context, roomID string) (*models.Message, error)
}

// MessageService handles message-related business logic
type MessageService struct {
	messageRepo MessageRepository
	roomService RoomServiceInterface
	userService UserService
}



// NewMessageService creates a new message service
func NewMessageService(messageRepo MessageRepository, roomService RoomServiceInterface, userService UserService) *MessageService {
	return &MessageService{
		messageRepo: messageRepo,
		roomService: roomService,
		userService: userService,
	}
}

// SaveMessage saves a new message to the database with validation
func (s *MessageService) SaveMessage(ctx context.Context, roomID, userID, username, content string) (*models.Message, error) {
	// Create new message
	message, err := models.NewMessage(roomID, userID, username, content)
	if err != nil {
		return nil, fmt.Errorf("failed to create message: %w", err)
	}

	// Validate that the room exists and is active
	room, err := s.roomService.GetRoom(roomID)
	if err != nil {
		return nil, fmt.Errorf("failed to validate room: %w", err)
	}

	if room == nil {
		return nil, models.NewValidationError("room_id", "Room not found")
	}

	if !room.IsActive {
		return nil, models.NewValidationError("room_id", "Room is not active")
	}

	if time.Now().After(room.ExpiresAt) {
		return nil, models.NewValidationError("room_id", "Room has expired")
	}

	// Check if room allows messages (interactive mode)
	if room.Mode != models.Interactive {
		return nil, models.NewValidationError("room_mode", "Room is read-only")
	}

	// Save message to database
	if err := s.messageRepo.SaveMessage(ctx, message); err != nil {
		return nil, fmt.Errorf("failed to save message: %w", err)
	}

	return message, nil
}

// GetRoomMessages retrieves messages for a specific room
func (s *MessageService) GetRoomMessages(ctx context.Context, roomID string, limit int) ([]*models.Message, error) {
	// Validate that the room exists
	room, err := s.roomService.GetRoom(roomID)
	if err != nil {
		return nil, fmt.Errorf("failed to validate room: %w", err)
	}

	if room == nil {
		return nil, models.NewValidationError("room_id", "Room not found")
	}

	// Get messages from repository
	messages, err := s.messageRepo.GetMessagesByRoom(ctx, roomID, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to get room messages: %w", err)
	}

	return messages, nil
}

// GetRecentMessages retrieves recent messages for a room since a specific time
func (s *MessageService) GetRecentMessages(ctx context.Context, roomID string, since time.Time, limit int) ([]*models.Message, error) {
	// Validate that the room exists
	room, err := s.roomService.GetRoom(roomID)
	if err != nil {
		return nil, fmt.Errorf("failed to validate room: %w", err)
	}

	if room == nil {
		return nil, models.NewValidationError("room_id", "Room not found")
	}

	// Get recent messages from repository
	messages, err := s.messageRepo.GetRecentMessagesByRoom(ctx, roomID, since, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to get recent messages: %w", err)
	}

	return messages, nil
}

// GetMessageHistory retrieves message history for a user joining a room
func (s *MessageService) GetMessageHistory(ctx context.Context, roomID, userSessionID string, limit int) ([]*models.Message, error) {
	// Validate user session
	user, err := s.userService.ValidateSession(userSessionID)
	if err != nil {
		return nil, fmt.Errorf("invalid session: %w", err)
	}

	// Validate room access permissions
	if err := s.ValidateMessagePermissions(ctx, roomID, userSessionID); err != nil {
		return nil, err
	}

	// Get message history
	messages, err := s.GetRoomMessages(ctx, roomID, limit)
	if err != nil {
		return nil, err
	}

	// Log access for audit purposes
	fmt.Printf("User %s (%s) accessed message history for room %s", user.Username, user.ID.Hex(), roomID)

	return messages, nil
}

// DeleteRoomMessages deletes all messages for a specific room
func (s *MessageService) DeleteRoomMessages(ctx context.Context, roomID string) error {
	// Validate that the room exists (or existed)
	room, err := s.roomService.GetRoom(roomID)
	if err != nil {
		// If room doesn't exist, we still want to clean up any orphaned messages
		fmt.Printf("Warning: Cleaning up messages for non-existent room %s", roomID)
	}

	// Delete messages from repository
	if err := s.messageRepo.DeleteMessagesByRoom(ctx, roomID); err != nil {
		return fmt.Errorf("failed to delete room messages: %w", err)
	}

	if room != nil {
		fmt.Printf("Deleted messages for room %s (%s)", room.Name, roomID)
	}

	return nil
}

// CleanupExpiredMessages removes messages older than the specified duration
func (s *MessageService) CleanupExpiredMessages(ctx context.Context) (int64, error) {
	// Messages should be cleaned up 24 hours after room expiration
	// This gives a grace period for users to see final messages
	cleanupThreshold := time.Now().Add(-24 * time.Hour)

	deletedCount, err := s.messageRepo.DeleteExpiredMessages(ctx, cleanupThreshold)
	if err != nil {
		return 0, fmt.Errorf("failed to cleanup expired messages: %w", err)
	}

	if deletedCount > 0 {
		fmt.Printf("Cleaned up %d expired messages", deletedCount)
	}

	return deletedCount, nil
}

// ValidateMessagePermissions validates that a user can access messages in a room
func (s *MessageService) ValidateMessagePermissions(ctx context.Context, roomID, userSessionID string) error {
	// Validate user session
	user, err := s.userService.ValidateSession(userSessionID)
	if err != nil {
		return fmt.Errorf("invalid session: %w", err)
	}

	// Get room information
	room, err := s.roomService.GetRoom(roomID)
	if err != nil {
		return fmt.Errorf("failed to get room: %w", err)
	}

	if room == nil {
		return models.NewValidationError("room_id", "Room not found")
	}

	// Check if room is still active
	if !room.IsActive {
		return models.NewValidationError("room_id", "Room is not active")
	}

	// Check if room has expired
	if time.Now().After(room.ExpiresAt) {
		return models.NewValidationError("room_id", "Room has expired")
	}

	// Check if user is within room radius (for message access)
	locationService := NewLocationServiceWithoutRepo()
	if !locationService.IsWithinRadius(user.Location, room.Location, room.Radius) {
		return models.NewValidationError("location", "User is outside room radius")
	}

	return nil
}

// GetMessageByID retrieves a specific message by ID
func (s *MessageService) GetMessageByID(ctx context.Context, messageID primitive.ObjectID) (*models.Message, error) {
	message, err := s.messageRepo.GetMessageByID(ctx, messageID)
	if err != nil {
		return nil, fmt.Errorf("failed to get message: %w", err)
	}

	return message, nil
}

// GetRoomMessageCount returns the total number of messages in a room
func (s *MessageService) GetRoomMessageCount(ctx context.Context, roomID string) (int64, error) {
	count, err := s.messageRepo.GetMessageCount(ctx, roomID)
	if err != nil {
		return 0, fmt.Errorf("failed to get message count: %w", err)
	}

	return count, nil
}

// GetUserMessagesInRoom retrieves messages sent by a specific user in a room
func (s *MessageService) GetUserMessagesInRoom(ctx context.Context, roomID, userID string, limit int) ([]*models.Message, error) {
	// Validate that the room exists
	room, err := s.roomService.GetRoom(roomID)
	if err != nil {
		return nil, fmt.Errorf("failed to validate room: %w", err)
	}

	if room == nil {
		return nil, models.NewValidationError("room_id", "Room not found")
	}

	// Get user messages from repository
	messages, err := s.messageRepo.GetMessagesByUser(ctx, roomID, userID, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to get user messages: %w", err)
	}

	return messages, nil
}

// GetLatestRoomMessage gets the most recent message in a room
func (s *MessageService) GetLatestRoomMessage(ctx context.Context, roomID string) (*models.Message, error) {
	// Validate that the room exists
	room, err := s.roomService.GetRoom(roomID)
	if err != nil {
		return nil, fmt.Errorf("failed to validate room: %w", err)
	}

	if room == nil {
		return nil, models.NewValidationError("room_id", "Room not found")
	}

	// Get latest message from repository
	message, err := s.messageRepo.GetLatestMessageInRoom(ctx, roomID)
	if err != nil {
		return nil, fmt.Errorf("failed to get latest message: %w", err)
	}

	return message, nil
}

// GetMessageHistoryForJoiner retrieves message history specifically for a user joining a room
// This method provides additional context and validation for new room joiners
func (s *MessageService) GetMessageHistoryForJoiner(ctx context.Context, roomID, userSessionID string, limit int) ([]*models.Message, error) {
	// Validate user session
	user, err := s.userService.ValidateSession(userSessionID)
	if err != nil {
		return nil, fmt.Errorf("invalid session: %w", err)
	}

	// Validate room exists and is accessible
	room, err := s.roomService.GetRoom(roomID)
	if err != nil {
		return nil, fmt.Errorf("failed to validate room: %w", err)
	}

	if room == nil {
		return nil, models.NewValidationError("room_id", "Room not found")
	}

	// Check if room is still active
	if !room.IsActive {
		return nil, models.NewValidationError("room_id", "Room is not active")
	}

	// Check if room has expired
	if time.Now().After(room.ExpiresAt) {
		return nil, models.NewValidationError("room_id", "Room has expired")
	}

	// Check if user is within room radius
	locationService := NewLocationServiceWithoutRepo()
	if !locationService.IsWithinRadius(user.Location, room.Location, room.Radius) {
		return nil, models.NewValidationError("location", "User is outside room radius")
	}

	// Set default limit if not specified
	if limit <= 0 {
		limit = 50
	}

	// Get message history
	messages, err := s.messageRepo.GetMessagesByRoom(ctx, roomID, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to get message history: %w", err)
	}

	// Log access for audit purposes
	fmt.Printf("User %s (%s) accessed message history for room %s (%d messages)", 
		user.Username, user.ID.Hex(), roomID, len(messages))

	return messages, nil
}