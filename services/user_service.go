package services

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	mathrand "math/rand/v2"
	"time"

	"hyperlocal-chat-app/models"
	"hyperlocal-chat-app/repository"
)



// userService implements the UserService interface
type userService struct {
	userRepo repository.UserRepository
}

// NewUserService creates a new user service instance
func NewUserService(userRepo repository.UserRepository) UserService {
	return &userService{
		userRepo: userRepo,
	}
}

// GenerateUser creates a new user with a random username and session ID
func (s *userService) GenerateUser(location models.GeoPoint) (*models.User, error) {
	// Generate unique username
	username, err := s.generateUniqueUsername()
	if err != nil {
		return nil, fmt.Errorf("failed to generate unique username: %w", err)
	}

	// Generate session ID
	sessionID, err := s.generateSessionID()
	if err != nil {
		return nil, fmt.Errorf("failed to generate session ID: %w", err)
	}

	// Create user
	user, err := models.NewUser(username, sessionID, location)
	if err != nil {
		return nil, fmt.Errorf("failed to create user: %w", err)
	}

	// Save user to repository
	err = s.userRepo.Create(user)
	if err != nil {
		return nil, fmt.Errorf("failed to save user: %w", err)
	}

	return user, nil
}

// UpdateLocation updates the user's location and last active time
func (s *userService) UpdateLocation(sessionID string, location models.GeoPoint) error {
	user, err := s.userRepo.GetBySessionID(sessionID)
	if err != nil {
		return fmt.Errorf("failed to get user: %w", err)
	}

	if user == nil {
		return fmt.Errorf("user not found for session ID: %s", sessionID)
	}

	// Update location
	err = user.UpdateLocation(location)
	if err != nil {
		return fmt.Errorf("failed to update location: %w", err)
	}

	// Save updated user
	err = s.userRepo.Update(user)
	if err != nil {
		return fmt.Errorf("failed to save updated user: %w", err)
	}

	return nil
}

// GetUser retrieves a user by session ID
func (s *userService) GetUser(sessionID string) (*models.User, error) {
	user, err := s.userRepo.GetBySessionID(sessionID)
	if err != nil {
		return nil, fmt.Errorf("failed to get user: %w", err)
	}

	if user == nil {
		return nil, fmt.Errorf("user not found for session ID: %s", sessionID)
	}

	return user, nil
}

// ValidateSession validates a session and returns the user if valid
func (s *userService) ValidateSession(sessionID string) (*models.User, error) {
	user, err := s.GetUser(sessionID)
	if err != nil {
		return nil, err
	}

	// Check if user is still active (within 24 hours)
	if !user.IsActive(24 * time.Hour) {
		return nil, fmt.Errorf("session expired for user: %s", sessionID)
	}

	return user, nil
}

// RefreshSession updates the user's last active time
func (s *userService) RefreshSession(sessionID string) error {
	user, err := s.userRepo.GetBySessionID(sessionID)
	if err != nil {
		return fmt.Errorf("failed to get user: %w", err)
	}

	if user == nil {
		return fmt.Errorf("user not found for session ID: %s", sessionID)
	}

	user.UpdateLastActive()

	err = s.userRepo.Update(user)
	if err != nil {
		return fmt.Errorf("failed to update user: %w", err)
	}

	return nil
}

// generateUniqueUsername generates a unique random username
func (s *userService) generateUniqueUsername() (string, error) {
	adjectives := []string{
		"Happy", "Clever", "Bright", "Swift", "Calm", "Bold", "Kind", "Wise",
		"Cool", "Quick", "Smart", "Brave", "Gentle", "Strong", "Funny", "Lucky",
		"Cheerful", "Friendly", "Creative", "Curious", "Peaceful", "Energetic",
	}

	nouns := []string{
		"Panda", "Tiger", "Eagle", "Dolphin", "Lion", "Fox", "Wolf", "Bear",
		"Owl", "Hawk", "Deer", "Rabbit", "Turtle", "Penguin", "Koala", "Zebra",
		"Elephant", "Giraffe", "Monkey", "Leopard", "Cheetah", "Falcon",
	}

	maxAttempts := 10
	for attempt := 0; attempt < maxAttempts; attempt++ {
		adjective := adjectives[mathrand.IntN(len(adjectives))]
		noun := nouns[mathrand.IntN(len(nouns))]
		number := mathrand.IntN(1000)
		
		username := fmt.Sprintf("%s%s%d", adjective, noun, number)
		
		// Check if username already exists
		exists, err := s.userRepo.UsernameExists(username)
		if err != nil {
			return "", fmt.Errorf("failed to check username existence: %w", err)
		}
		
		if !exists {
			return username, nil
		}
	}

	return "", fmt.Errorf("failed to generate unique username after %d attempts", maxAttempts)
}

// generateSessionID generates a cryptographically secure session ID
func (s *userService) generateSessionID() (string, error) {
	bytes := make([]byte, 32) // 256 bits
	_, err := rand.Read(bytes)
	if err != nil {
		return "", fmt.Errorf("failed to generate random bytes: %w", err)
	}

	return hex.EncodeToString(bytes), nil
}