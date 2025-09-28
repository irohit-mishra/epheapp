package repository

import (
	"context"
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"

	"hyperlocal-chat-app/models"
)

// setupTestDB creates a test database connection
func setupTestDB(t *testing.T) *mongo.Database {
	// Use a test database
	client, err := mongo.Connect(context.Background(), options.Client().ApplyURI("mongodb://localhost:27017"))
	if err != nil {
		t.Skip("MongoDB not available for testing")
	}

	// Test connection
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	
	err = client.Ping(ctx, nil)
	if err != nil {
		t.Skip("MongoDB not available for testing")
	}

	db := client.Database("hyperlocal_chat_test")
	
	// Clean up any existing test data
	db.Collection("users").Drop(context.Background())
	
	return db
}

func TestUserRepository_Create(t *testing.T) {
	db := setupTestDB(t)
	repo := NewUserRepository(db)

	location, err := models.NewGeoPoint(-122.4194, 37.7749)
	if err != nil {
		t.Fatalf("Failed to create test location: %v", err)
	}

	user, err := models.NewUser("TestUser123", "test-session-id-123", *location)
	if err != nil {
		t.Fatalf("Failed to create test user: %v", err)
	}

	err = repo.Create(user)
	if err != nil {
		t.Fatalf("Create failed: %v", err)
	}

	if user.ID.IsZero() {
		t.Error("User ID was not set after creation")
	}
}

func TestUserRepository_GetByID(t *testing.T) {
	db := setupTestDB(t)
	repo := NewUserRepository(db)

	location, _ := models.NewGeoPoint(-122.4194, 37.7749)
	user, _ := models.NewUser("TestUser123", "test-session-id-123", *location)

	// Create user first
	err := repo.Create(user)
	if err != nil {
		t.Fatalf("Failed to create user: %v", err)
	}

	// Get user by ID
	retrievedUser, err := repo.GetByID(user.ID)
	if err != nil {
		t.Fatalf("GetByID failed: %v", err)
	}

	if retrievedUser == nil {
		t.Fatal("Retrieved user is nil")
	}

	if retrievedUser.Username != user.Username {
		t.Errorf("Username mismatch: got %s, want %s", retrievedUser.Username, user.Username)
	}

	if retrievedUser.SessionID != user.SessionID {
		t.Errorf("SessionID mismatch: got %s, want %s", retrievedUser.SessionID, user.SessionID)
	}
}

func TestUserRepository_GetByID_NotFound(t *testing.T) {
	db := setupTestDB(t)
	repo := NewUserRepository(db)

	nonExistentID := primitive.NewObjectID()
	user, err := repo.GetByID(nonExistentID)
	if err != nil {
		t.Fatalf("GetByID failed: %v", err)
	}

	if user != nil {
		t.Error("Expected nil user for non-existent ID")
	}
}

func TestUserRepository_GetBySessionID(t *testing.T) {
	db := setupTestDB(t)
	repo := NewUserRepository(db)

	location, _ := models.NewGeoPoint(-122.4194, 37.7749)
	user, _ := models.NewUser("TestUser123", "test-session-id-123", *location)

	// Create user first
	err := repo.Create(user)
	if err != nil {
		t.Fatalf("Failed to create user: %v", err)
	}

	// Get user by session ID
	retrievedUser, err := repo.GetBySessionID(user.SessionID)
	if err != nil {
		t.Fatalf("GetBySessionID failed: %v", err)
	}

	if retrievedUser == nil {
		t.Fatal("Retrieved user is nil")
	}

	if retrievedUser.Username != user.Username {
		t.Errorf("Username mismatch: got %s, want %s", retrievedUser.Username, user.Username)
	}
}

func TestUserRepository_GetBySessionID_NotFound(t *testing.T) {
	db := setupTestDB(t)
	repo := NewUserRepository(db)

	user, err := repo.GetBySessionID("non-existent-session")
	if err != nil {
		t.Fatalf("GetBySessionID failed: %v", err)
	}

	if user != nil {
		t.Error("Expected nil user for non-existent session ID")
	}
}

func TestUserRepository_Update(t *testing.T) {
	db := setupTestDB(t)
	repo := NewUserRepository(db)

	location, _ := models.NewGeoPoint(-122.4194, 37.7749)
	user, _ := models.NewUser("TestUser123", "test-session-id-123", *location)

	// Create user first
	err := repo.Create(user)
	if err != nil {
		t.Fatalf("Failed to create user: %v", err)
	}

	// Update user
	newLocation, _ := models.NewGeoPoint(-122.4094, 37.7849)
	user.UpdateLocation(*newLocation)
	user.Username = "UpdatedUser123"

	err = repo.Update(user)
	if err != nil {
		t.Fatalf("Update failed: %v", err)
	}

	// Verify update
	updatedUser, err := repo.GetByID(user.ID)
	if err != nil {
		t.Fatalf("Failed to get updated user: %v", err)
	}

	if updatedUser.Username != "UpdatedUser123" {
		t.Errorf("Username not updated: got %s, want %s", updatedUser.Username, "UpdatedUser123")
	}

	if updatedUser.Location != *newLocation {
		t.Error("Location not updated")
	}
}

func TestUserRepository_Delete(t *testing.T) {
	db := setupTestDB(t)
	repo := NewUserRepository(db)

	location, _ := models.NewGeoPoint(-122.4194, 37.7749)
	user, _ := models.NewUser("TestUser123", "test-session-id-123", *location)

	// Create user first
	err := repo.Create(user)
	if err != nil {
		t.Fatalf("Failed to create user: %v", err)
	}

	// Delete user
	err = repo.Delete(user.ID)
	if err != nil {
		t.Fatalf("Delete failed: %v", err)
	}

	// Verify deletion
	deletedUser, err := repo.GetByID(user.ID)
	if err != nil {
		t.Fatalf("Failed to check deleted user: %v", err)
	}

	if deletedUser != nil {
		t.Error("User was not deleted")
	}
}

func TestUserRepository_UsernameExists(t *testing.T) {
	db := setupTestDB(t)
	repo := NewUserRepository(db)

	location, _ := models.NewGeoPoint(-122.4194, 37.7749)
	user, _ := models.NewUser("TestUser123", "test-session-id-123", *location)

	// Check non-existent username
	exists, err := repo.UsernameExists("TestUser123")
	if err != nil {
		t.Fatalf("UsernameExists failed: %v", err)
	}
	if exists {
		t.Error("Username should not exist before creation")
	}

	// Create user
	err = repo.Create(user)
	if err != nil {
		t.Fatalf("Failed to create user: %v", err)
	}

	// Check existing username
	exists, err = repo.UsernameExists("TestUser123")
	if err != nil {
		t.Fatalf("UsernameExists failed: %v", err)
	}
	if !exists {
		t.Error("Username should exist after creation")
	}
}

func TestUserRepository_GetActiveUsers(t *testing.T) {
	db := setupTestDB(t)
	repo := NewUserRepository(db)

	location, _ := models.NewGeoPoint(-122.4194, 37.7749)

	// Create active user
	activeUser, _ := models.NewUser("ActiveUser", "active-session", *location)
	err := repo.Create(activeUser)
	if err != nil {
		t.Fatalf("Failed to create active user: %v", err)
	}

	// Create inactive user
	inactiveUser, _ := models.NewUser("InactiveUser", "inactive-session", *location)
	inactiveUser.LastActive = time.Now().Add(-2 * time.Hour)
	err = repo.Create(inactiveUser)
	if err != nil {
		t.Fatalf("Failed to create inactive user: %v", err)
	}

	// Get active users from 1 hour ago
	since := time.Now().Add(-1 * time.Hour)
	activeUsers, err := repo.GetActiveUsers(since)
	if err != nil {
		t.Fatalf("GetActiveUsers failed: %v", err)
	}

	if len(activeUsers) != 1 {
		t.Errorf("Expected 1 active user, got %d", len(activeUsers))
	}

	if len(activeUsers) > 0 && activeUsers[0].Username != "ActiveUser" {
		t.Errorf("Expected ActiveUser, got %s", activeUsers[0].Username)
	}
}

func TestUserRepository_UpdateLocation(t *testing.T) {
	db := setupTestDB(t)
	repo := NewUserRepository(db)

	location, _ := models.NewGeoPoint(-122.4194, 37.7749)
	user, _ := models.NewUser("TestUser123", "test-session-id-123", *location)

	// Create user first
	err := repo.Create(user)
	if err != nil {
		t.Fatalf("Failed to create user: %v", err)
	}

	// Update location
	newLocation, _ := models.NewGeoPoint(-122.4094, 37.7849)
	err = repo.UpdateLocation(user.SessionID, *newLocation)
	if err != nil {
		t.Fatalf("UpdateLocation failed: %v", err)
	}

	// Verify location update
	updatedUser, err := repo.GetBySessionID(user.SessionID)
	if err != nil {
		t.Fatalf("Failed to get updated user: %v", err)
	}

	if updatedUser.Location != *newLocation {
		t.Error("Location was not updated")
	}

	if !updatedUser.LastActive.After(user.LastActive) {
		t.Error("LastActive was not updated")
	}
}