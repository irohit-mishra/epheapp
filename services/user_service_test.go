package services

import (
	"errors"
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"

	"hyperlocal-chat-app/models"
)

// mockUserRepository is a mock implementation of UserRepository for testing
type mockUserRepository struct {
	users           map[string]*models.User
	usersBySession  map[string]*models.User
	usernameExists  map[string]bool
	shouldFailCreate bool
	shouldFailGet    bool
	shouldFailUpdate bool
}

func newMockUserRepository() *mockUserRepository {
	return &mockUserRepository{
		users:          make(map[string]*models.User),
		usersBySession: make(map[string]*models.User),
		usernameExists: make(map[string]bool),
	}
}

func (m *mockUserRepository) Create(user *models.User) error {
	if m.shouldFailCreate {
		return errors.New("mock create error")
	}
	m.users[user.ID.Hex()] = user
	m.usersBySession[user.SessionID] = user
	m.usernameExists[user.Username] = true
	return nil
}

func (m *mockUserRepository) GetByID(id primitive.ObjectID) (*models.User, error) {
	if m.shouldFailGet {
		return nil, errors.New("mock get error")
	}
	return m.users[id.Hex()], nil
}

func (m *mockUserRepository) GetBySessionID(sessionID string) (*models.User, error) {
	if m.shouldFailGet {
		return nil, errors.New("mock get error")
	}
	return m.usersBySession[sessionID], nil
}

func (m *mockUserRepository) Update(user *models.User) error {
	if m.shouldFailUpdate {
		return errors.New("mock update error")
	}
	m.users[user.ID.Hex()] = user
	m.usersBySession[user.SessionID] = user
	return nil
}

func (m *mockUserRepository) Delete(id primitive.ObjectID) error {
	delete(m.users, id.Hex())
	return nil
}

func (m *mockUserRepository) UsernameExists(username string) (bool, error) {
	return m.usernameExists[username], nil
}

func (m *mockUserRepository) GetActiveUsers(since time.Time) ([]*models.User, error) {
	var users []*models.User
	for _, user := range m.users {
		if user.LastActive.After(since) {
			users = append(users, user)
		}
	}
	return users, nil
}

func (m *mockUserRepository) UpdateLocation(sessionID string, location models.GeoPoint) error {
	if user, exists := m.usersBySession[sessionID]; exists {
		user.Location = location
		user.LastActive = time.Now()
		return nil
	}
	return errors.New("user not found")
}

func TestGenerateUser(t *testing.T) {
	mockRepo := newMockUserRepository()
	service := NewUserService(mockRepo)

	location, err := models.NewGeoPoint(-122.4194, 37.7749) // San Francisco
	if err != nil {
		t.Fatalf("Failed to create test location: %v", err)
	}

	user, err := service.GenerateUser(*location)
	if err != nil {
		t.Fatalf("GenerateUser failed: %v", err)
	}

	if user == nil {
		t.Fatal("Generated user is nil")
	}

	if user.Username == "" {
		t.Error("Generated username is empty")
	}

	if user.SessionID == "" {
		t.Error("Generated session ID is empty")
	}

	if len(user.SessionID) != 64 { // 32 bytes * 2 (hex encoding)
		t.Errorf("Session ID length is %d, expected 64", len(user.SessionID))
	}

	if user.Location != *location {
		t.Error("User location doesn't match provided location")
	}

	if user.CreatedAt.IsZero() {
		t.Error("CreatedAt is zero")
	}

	if user.LastActive.IsZero() {
		t.Error("LastActive is zero")
	}
}

func TestGenerateUser_RepositoryError(t *testing.T) {
	mockRepo := newMockUserRepository()
	mockRepo.shouldFailCreate = true
	service := NewUserService(mockRepo)

	location, _ := models.NewGeoPoint(-122.4194, 37.7749)
	
	_, err := service.GenerateUser(*location)
	if err == nil {
		t.Error("Expected error when repository fails, got nil")
	}
}

func TestUpdateLocation(t *testing.T) {
	mockRepo := newMockUserRepository()
	service := NewUserService(mockRepo)

	// Create a user first
	location, _ := models.NewGeoPoint(-122.4194, 37.7749)
	user, err := service.GenerateUser(*location)
	if err != nil {
		t.Fatalf("Failed to generate user: %v", err)
	}

	// Update location
	newLocation, _ := models.NewGeoPoint(-122.4094, 37.7849)
	err = service.UpdateLocation(user.SessionID, *newLocation)
	if err != nil {
		t.Fatalf("UpdateLocation failed: %v", err)
	}

	// Verify location was updated
	updatedUser, err := service.GetUser(user.SessionID)
	if err != nil {
		t.Fatalf("Failed to get updated user: %v", err)
	}

	if updatedUser.Location != *newLocation {
		t.Error("Location was not updated correctly")
	}
}

func TestUpdateLocation_UserNotFound(t *testing.T) {
	mockRepo := newMockUserRepository()
	service := NewUserService(mockRepo)

	location, _ := models.NewGeoPoint(-122.4194, 37.7749)
	err := service.UpdateLocation("nonexistent-session", *location)
	
	if err == nil {
		t.Error("Expected error for nonexistent user, got nil")
	}
}

func TestGetUser(t *testing.T) {
	mockRepo := newMockUserRepository()
	service := NewUserService(mockRepo)

	// Create a user first
	location, _ := models.NewGeoPoint(-122.4194, 37.7749)
	originalUser, err := service.GenerateUser(*location)
	if err != nil {
		t.Fatalf("Failed to generate user: %v", err)
	}

	// Get the user
	retrievedUser, err := service.GetUser(originalUser.SessionID)
	if err != nil {
		t.Fatalf("GetUser failed: %v", err)
	}

	if retrievedUser.SessionID != originalUser.SessionID {
		t.Error("Retrieved user session ID doesn't match")
	}

	if retrievedUser.Username != originalUser.Username {
		t.Error("Retrieved user username doesn't match")
	}
}

func TestGetUser_NotFound(t *testing.T) {
	mockRepo := newMockUserRepository()
	service := NewUserService(mockRepo)

	_, err := service.GetUser("nonexistent-session")
	if err == nil {
		t.Error("Expected error for nonexistent user, got nil")
	}
}

func TestValidateSession(t *testing.T) {
	mockRepo := newMockUserRepository()
	service := NewUserService(mockRepo)

	// Create a user
	location, _ := models.NewGeoPoint(-122.4194, 37.7749)
	user, err := service.GenerateUser(*location)
	if err != nil {
		t.Fatalf("Failed to generate user: %v", err)
	}

	// Validate session
	validatedUser, err := service.ValidateSession(user.SessionID)
	if err != nil {
		t.Fatalf("ValidateSession failed: %v", err)
	}

	if validatedUser.SessionID != user.SessionID {
		t.Error("Validated user doesn't match original user")
	}
}

func TestValidateSession_Expired(t *testing.T) {
	mockRepo := newMockUserRepository()
	service := NewUserService(mockRepo)

	// Create a user with old last active time
	location, _ := models.NewGeoPoint(-122.4194, 37.7749)
	user, err := service.GenerateUser(*location)
	if err != nil {
		t.Fatalf("Failed to generate user: %v", err)
	}

	// Manually set last active to 25 hours ago
	user.LastActive = time.Now().Add(-25 * time.Hour)
	mockRepo.Update(user)

	// Validate session should fail
	_, err = service.ValidateSession(user.SessionID)
	if err == nil {
		t.Error("Expected error for expired session, got nil")
	}
}

func TestRefreshSession(t *testing.T) {
	mockRepo := newMockUserRepository()
	service := NewUserService(mockRepo)

	// Create a user
	location, _ := models.NewGeoPoint(-122.4194, 37.7749)
	user, err := service.GenerateUser(*location)
	if err != nil {
		t.Fatalf("Failed to generate user: %v", err)
	}

	originalLastActive := user.LastActive
	time.Sleep(10 * time.Millisecond) // Small delay to ensure time difference

	// Refresh session
	err = service.RefreshSession(user.SessionID)
	if err != nil {
		t.Fatalf("RefreshSession failed: %v", err)
	}

	// Get updated user
	updatedUser, err := service.GetUser(user.SessionID)
	if err != nil {
		t.Fatalf("Failed to get updated user: %v", err)
	}

	if !updatedUser.LastActive.After(originalLastActive) {
		t.Error("LastActive was not updated")
	}
}

func TestGenerateUniqueUsername(t *testing.T) {
	mockRepo := newMockUserRepository()
	service := NewUserService(mockRepo).(*userService)

	// Generate multiple usernames and check they're different
	usernames := make(map[string]bool)
	for i := 0; i < 10; i++ {
		username, err := service.generateUniqueUsername()
		if err != nil {
			t.Fatalf("Failed to generate username: %v", err)
		}

		if usernames[username] {
			t.Errorf("Duplicate username generated: %s", username)
		}
		usernames[username] = true
		mockRepo.usernameExists[username] = true
	}
}

func TestGenerateSessionID(t *testing.T) {
	mockRepo := newMockUserRepository()
	service := NewUserService(mockRepo).(*userService)

	sessionID, err := service.generateSessionID()
	if err != nil {
		t.Fatalf("Failed to generate session ID: %v", err)
	}

	if len(sessionID) != 64 { // 32 bytes * 2 (hex encoding)
		t.Errorf("Session ID length is %d, expected 64", len(sessionID))
	}

	// Generate another and ensure they're different
	sessionID2, err := service.generateSessionID()
	if err != nil {
		t.Fatalf("Failed to generate second session ID: %v", err)
	}

	if sessionID == sessionID2 {
		t.Error("Generated identical session IDs")
	}
}