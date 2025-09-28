package services

import (
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"math/big"

	"github.com/skip2/go-qrcode"
	"go.mongodb.org/mongo-driver/bson/primitive"

	"hyperlocal-chat-app/models"
)

// RoomService provides room management operations
type RoomService struct {
	roomRepo        RoomRepositoryInterface
	userRepo        UserRepositoryInterface
	locationService *LocationService
}

// RoomRepositoryInterface defines the interface for room data operations
type RoomRepositoryInterface interface {
	Create(room *models.Room) error
	GetByID(id primitive.ObjectID) (*models.Room, error)
	GetByRoomID(roomID string) (*models.Room, error)
	Update(room *models.Room) error
	Delete(id primitive.ObjectID) error
	FindNearbyRooms(location models.GeoPoint, maxDistanceMeters int) ([]*models.Room, error)
	FindActiveRooms() ([]*models.Room, error)
	FindExpiredRooms() ([]*models.Room, error)
	AddParticipant(roomID string, userID string) error
	RemoveParticipant(roomID string, userID string) error
	GetRoomsByParticipant(userID string) ([]*models.Room, error)
}

// UserRepositoryInterface defines the interface for user data operations
type UserRepositoryInterface interface {
	GetBySessionID(sessionID string) (*models.User, error)
}

// NewRoomService creates a new RoomService instance
func NewRoomService(roomRepo RoomRepositoryInterface, userRepo UserRepositoryInterface, locationService *LocationService) *RoomService {
	return &RoomService{
		roomRepo:        roomRepo,
		userRepo:        userRepo,
		locationService: locationService,
	}
}

// CreateRoom creates a new room with the specified parameters
func (rs *RoomService) CreateRoom(req models.CreateRoomRequest, creatorSessionID string) (*models.Room, error) {
	// Validate the request
	if err := rs.validateCreateRoomRequest(req); err != nil {
		return nil, err
	}

	// Get the creator user
	creator, err := rs.userRepo.GetBySessionID(creatorSessionID)
	if err != nil {
		return nil, fmt.Errorf("failed to get creator user: %w", err)
	}
	if creator == nil {
		return nil, models.NewValidationError("creator", "creator user not found")
	}

	// Generate unique 6-digit room ID
	roomID, err := rs.generateUniqueRoomID()
	if err != nil {
		return nil, fmt.Errorf("failed to generate room ID: %w", err)
	}

	// Generate QR code for the room
	qrCode, err := rs.generateQRCode(roomID)
	if err != nil {
		return nil, fmt.Errorf("failed to generate QR code: %w", err)
	}

	// Create the room
	room, err := models.NewRoom(roomID, creator.SessionID, req, qrCode)
	if err != nil {
		return nil, fmt.Errorf("failed to create room model: %w", err)
	}

	// Save the room to the database
	if err := rs.roomRepo.Create(room); err != nil {
		return nil, fmt.Errorf("failed to save room: %w", err)
	}

	return room, nil
}

// JoinRoom allows a user to join an existing room
func (rs *RoomService) JoinRoom(roomID, userSessionID string, userLocation models.GeoPoint) (*models.Room, error) {
	// Get the room
	room, err := rs.roomRepo.GetByRoomID(roomID)
	if err != nil {
		return nil, fmt.Errorf("failed to get room: %w", err)
	}
	if room == nil {
		return nil, models.NewValidationError("room_id", "room not found")
	}

	// Validate room is still active and not expired
	if err := rs.validateRoomForJoining(room); err != nil {
		return nil, err
	}

	// Get the user
	user, err := rs.userRepo.GetBySessionID(userSessionID)
	if err != nil {
		return nil, fmt.Errorf("failed to get user: %w", err)
	}
	if user == nil {
		return nil, models.NewValidationError("user", "user not found")
	}

	// Validate user location is within room radius
	if !rs.locationService.IsWithinRadius(userLocation, room.Location, room.Radius) {
		return nil, models.NewValidationError("location", "user is outside room radius")
	}

	// Add user to room participants
	if err := rs.roomRepo.AddParticipant(roomID, user.SessionID); err != nil {
		return nil, fmt.Errorf("failed to add participant: %w", err)
	}

	// Return updated room
	return rs.roomRepo.GetByRoomID(roomID)
}

// LeaveRoom allows a user to leave a room
func (rs *RoomService) LeaveRoom(roomID, userSessionID string) error {
	// Verify room exists
	room, err := rs.roomRepo.GetByRoomID(roomID)
	if err != nil {
		return fmt.Errorf("failed to get room: %w", err)
	}
	if room == nil {
		return models.NewValidationError("room_id", "room not found")
	}

	// Remove user from participants
	if err := rs.roomRepo.RemoveParticipant(roomID, userSessionID); err != nil {
		return fmt.Errorf("failed to remove participant: %w", err)
	}

	return nil
}

// GetRoom retrieves a room by its ID
func (rs *RoomService) GetRoom(roomID string) (*models.Room, error) {
	room, err := rs.roomRepo.GetByRoomID(roomID)
	if err != nil {
		return nil, fmt.Errorf("failed to get room: %w", err)
	}
	if room == nil {
		return nil, models.NewValidationError("room_id", "room not found")
	}

	return room, nil
}

// GetNearbyRooms finds rooms near the specified location
func (rs *RoomService) GetNearbyRooms(location models.GeoPoint, radiusMeters int) ([]*models.Room, error) {
	// Validate location
	if err := rs.locationService.ValidateGeoPoint(location); err != nil {
		return nil, err
	}

	// Validate radius
	if err := rs.locationService.ValidateRadius(radiusMeters); err != nil {
		return nil, err
	}

	return rs.roomRepo.FindNearbyRooms(location, radiusMeters)
}

// GetRecentRooms gets rooms that the user has recently joined
func (rs *RoomService) GetRecentRooms(userSessionID string) ([]*models.Room, error) {
	rooms, err := rs.roomRepo.GetRoomsByParticipant(userSessionID)
	if err != nil {
		return nil, fmt.Errorf("failed to get user rooms: %w", err)
	}

	// Filter out expired rooms
	var activeRooms []*models.Room
	for _, room := range rooms {
		if !room.IsExpired() && room.IsActive {
			activeRooms = append(activeRooms, room)
		}
	}

	return activeRooms, nil
}

// ExpireRoom marks a room as expired and inactive
func (rs *RoomService) ExpireRoom(roomID string) error {
	room, err := rs.roomRepo.GetByRoomID(roomID)
	if err != nil {
		return fmt.Errorf("failed to get room: %w", err)
	}
	if room == nil {
		return models.NewValidationError("room_id", "room not found")
	}

	// Mark room as inactive
	room.IsActive = false

	// Update the room in the database
	if err := rs.roomRepo.Update(room); err != nil {
		return fmt.Errorf("failed to update room: %w", err)
	}

	return nil
}

// GetExpiredRooms retrieves all rooms that have expired but are still marked as active
func (rs *RoomService) GetExpiredRooms() ([]*models.Room, error) {
	return rs.roomRepo.FindExpiredRooms()
}

// ProcessExpiredRooms processes all expired rooms and marks them as inactive
func (rs *RoomService) ProcessExpiredRooms() error {
	expiredRooms, err := rs.GetExpiredRooms()
	if err != nil {
		return fmt.Errorf("failed to get expired rooms: %w", err)
	}

	for _, room := range expiredRooms {
		if err := rs.ExpireRoom(room.RoomID); err != nil {
			// Log error but continue processing other rooms
			fmt.Printf("Failed to expire room %s: %v\n", room.RoomID, err)
		}
	}

	return nil
}

// validateCreateRoomRequest validates the room creation request
func (rs *RoomService) validateCreateRoomRequest(req models.CreateRoomRequest) error {
	// Validate location
	if err := rs.locationService.ValidateGeoPoint(req.Location); err != nil {
		return err
	}

	// Validate radius
	if err := rs.locationService.ValidateRadius(req.Radius); err != nil {
		return err
	}

	// Validate duration
	if req.Duration < 1 || req.Duration > 24 {
		return models.NewValidationError("duration", "duration must be between 1 and 24 hours")
	}

	// Validate mode
	if !req.Mode.IsValid() {
		return models.NewValidationError("mode", "invalid room mode")
	}

	return nil
}

// validateRoomForJoining validates that a room can be joined
func (rs *RoomService) validateRoomForJoining(room *models.Room) error {
	// Check if room is active
	if !room.IsActive {
		return models.NewValidationError("room", "room is not active")
	}

	// Check if room has expired
	if room.IsExpired() {
		return models.NewValidationError("room", "room has expired")
	}

	return nil
}

// generateUniqueRoomID generates a unique 6-digit room ID
func (rs *RoomService) generateUniqueRoomID() (string, error) {
	const maxAttempts = 10

	for attempt := 0; attempt < maxAttempts; attempt++ {
		// Generate random 6-digit number
		roomID, err := rs.generateRoomID()
		if err != nil {
			return "", err
		}

		// Check if this ID already exists
		existingRoom, err := rs.roomRepo.GetByRoomID(roomID)
		if err != nil {
			return "", fmt.Errorf("failed to check room ID uniqueness: %w", err)
		}

		// If no existing room found, this ID is unique
		if existingRoom == nil {
			return roomID, nil
		}
	}

	return "", fmt.Errorf("failed to generate unique room ID after %d attempts", maxAttempts)
}

// generateRoomID generates a random 6-digit room ID
func (rs *RoomService) generateRoomID() (string, error) {
	// Generate random number between 100000 and 999999
	min := big.NewInt(100000)
	max := big.NewInt(999999)
	
	// Calculate the range
	rangeSize := new(big.Int).Sub(max, min)
	rangeSize.Add(rangeSize, big.NewInt(1))
	
	// Generate random number in range
	randomNum, err := rand.Int(rand.Reader, rangeSize)
	if err != nil {
		return "", fmt.Errorf("failed to generate random number: %w", err)
	}
	
	// Add minimum value to get number in desired range
	result := new(big.Int).Add(randomNum, min)
	
	return fmt.Sprintf("%06d", result.Int64()), nil
}

// generateQRCode generates a QR code for the room
func (rs *RoomService) generateQRCode(roomID string) (string, error) {
	// Create QR code content (could be a deep link or just the room ID)
	qrContent := fmt.Sprintf("hyperlocal-chat://join/%s", roomID)
	
	// Generate QR code as PNG bytes
	qrBytes, err := qrcode.Encode(qrContent, qrcode.Medium, 256)
	if err != nil {
		return "", fmt.Errorf("failed to generate QR code: %w", err)
	}
	
	// For now, return the base64 encoded QR code
	// In a real application, you might want to save this to a file or cloud storage
	// and return the URL instead
	return fmt.Sprintf("data:image/png;base64,%s", encodeBase64(qrBytes)), nil
}

// encodeBase64 encodes bytes to base64 string
func encodeBase64(data []byte) string {
	return base64.StdEncoding.EncodeToString(data)
}