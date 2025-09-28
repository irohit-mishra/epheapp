package services

import (
	"context"
	"time"

	"hyperlocal-chat-app/models"
)

// RoomServiceInterface defines the interface for room service operations
type RoomServiceInterface interface {
	CreateRoom(req models.CreateRoomRequest, creatorSessionID string) (*models.Room, error)
	JoinRoom(roomID, userSessionID string, userLocation models.GeoPoint) (*models.Room, error)
	LeaveRoom(roomID, userSessionID string) error
	GetRoom(roomID string) (*models.Room, error)
	GetNearbyRooms(location models.GeoPoint, radiusMeters int) ([]*models.Room, error)
	GetRecentRooms(userSessionID string) ([]*models.Room, error)
	ExpireRoom(roomID string) error
	GetExpiredRooms() ([]*models.Room, error)
	ProcessExpiredRooms() error
}

// UserService defines the interface for user management operations
type UserService interface {
	GenerateUser(location models.GeoPoint) (*models.User, error)
	UpdateLocation(sessionID string, location models.GeoPoint) error
	GetUser(sessionID string) (*models.User, error)
	ValidateSession(sessionID string) (*models.User, error)
	RefreshSession(sessionID string) error
}

// MessageServiceInterface defines the interface for message service operations
type MessageServiceInterface interface {
	SaveMessage(ctx context.Context, roomID, userID, username, content string) (*models.Message, error)
	GetRoomMessages(ctx context.Context, roomID string, limit int) ([]*models.Message, error)
	GetRecentMessages(ctx context.Context, roomID string, since time.Time, limit int) ([]*models.Message, error)
	GetMessageHistory(ctx context.Context, roomID, userSessionID string, limit int) ([]*models.Message, error)
	GetMessageHistoryForJoiner(ctx context.Context, roomID, userSessionID string, limit int) ([]*models.Message, error)
	DeleteRoomMessages(ctx context.Context, roomID string) error
	CleanupExpiredMessages(ctx context.Context) (int64, error)
	ValidateMessagePermissions(ctx context.Context, roomID, userSessionID string) error
}