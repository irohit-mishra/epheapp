package repository

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"hyperlocal-chat-app/models"
)

// setupMessageTestDB creates a test database connection for message tests
func setupMessageTestDB(t *testing.T) *mongo.Database {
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
	db.Collection("messages").Drop(context.Background())
	
	return db
}

func TestMessageRepository(t *testing.T) {
	// Setup test database
	db := setupMessageTestDB(t)
	repo := NewMessageRepository(db)
	ctx := context.Background()

	t.Run("SaveMessage", func(t *testing.T) {
		message := &models.Message{
			RoomID:    "123456",
			UserID:    "user1",
			Username:  "testuser",
			Content:   "Hello, world!",
			Timestamp: time.Now(),
		}

		err := repo.SaveMessage(ctx, message)
		assert.NoError(t, err)
		// MongoDB should set the ID after insertion
		assert.False(t, message.ID.IsZero())
	})

	t.Run("SaveMessage_WithValidation", func(t *testing.T) {
		// Test with invalid message (empty content)
		message := &models.Message{
			RoomID:   "123456",
			UserID:   "user1",
			Username: "testuser",
			Content:  "",
		}

		err := repo.SaveMessage(ctx, message)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "content")
	})

	t.Run("GetMessagesByRoom", func(t *testing.T) {
		roomID := "test-room-1"

		// Create test messages
		messages := []*models.Message{
			{
				RoomID:    roomID,
				UserID:    "user1",
				Username:  "user1",
				Content:   "First message",
				Timestamp: time.Now().Add(-2 * time.Minute),
			},
			{
				RoomID:    roomID,
				UserID:    "user2",
				Username:  "user2",
				Content:   "Second message",
				Timestamp: time.Now().Add(-1 * time.Minute),
			},
			{
				RoomID:    roomID,
				UserID:    "user1",
				Username:  "user1",
				Content:   "Third message",
				Timestamp: time.Now(),
			},
		}

		// Save messages
		for _, msg := range messages {
			err := repo.SaveMessage(ctx, msg)
			require.NoError(t, err)
		}

		// Retrieve messages
		retrieved, err := repo.GetMessagesByRoom(ctx, roomID, 10)
		assert.NoError(t, err)
		assert.Len(t, retrieved, 3)

		// Check chronological order (oldest first)
		assert.Equal(t, "First message", retrieved[0].Content)
		assert.Equal(t, "Second message", retrieved[1].Content)
		assert.Equal(t, "Third message", retrieved[2].Content)
	})

	t.Run("GetMessagesByRoom_WithLimit", func(t *testing.T) {
		roomID := "test-room-2"

		// Create multiple test messages
		for i := 0; i < 5; i++ {
			message := &models.Message{
				RoomID:    roomID,
				UserID:    "user1",
				Username:  "user1",
				Content:   "Message " + string(rune('A'+i)),
				Timestamp: time.Now().Add(time.Duration(i) * time.Minute),
			}
			err := repo.SaveMessage(ctx, message)
			require.NoError(t, err)
		}

		// Retrieve with limit
		retrieved, err := repo.GetMessagesByRoom(ctx, roomID, 3)
		assert.NoError(t, err)
		assert.Len(t, retrieved, 3)

		// Should get the 3 most recent messages in chronological order
		assert.Equal(t, "Message C", retrieved[0].Content)
		assert.Equal(t, "Message D", retrieved[1].Content)
		assert.Equal(t, "Message E", retrieved[2].Content)
	})

	t.Run("GetRecentMessagesByRoom", func(t *testing.T) {
		roomID := "test-room-3"
		baseTime := time.Now().Add(-10 * time.Minute)

		// Create test messages with different timestamps
		messages := []*models.Message{
			{
				RoomID:    roomID,
				UserID:    "user1",
				Username:  "user1",
				Content:   "Old message",
				Timestamp: baseTime,
			},
			{
				RoomID:    roomID,
				UserID:    "user2",
				Username:  "user2",
				Content:   "Recent message 1",
				Timestamp: baseTime.Add(6 * time.Minute),
			},
			{
				RoomID:    roomID,
				UserID:    "user1",
				Username:  "user1",
				Content:   "Recent message 2",
				Timestamp: baseTime.Add(8 * time.Minute),
			},
		}

		// Save messages
		for _, msg := range messages {
			err := repo.SaveMessage(ctx, msg)
			require.NoError(t, err)
		}

		// Get recent messages since 5 minutes ago
		since := baseTime.Add(5 * time.Minute)
		retrieved, err := repo.GetRecentMessagesByRoom(ctx, roomID, since, 10)
		assert.NoError(t, err)
		assert.Len(t, retrieved, 2)

		// Check chronological order
		assert.Equal(t, "Recent message 1", retrieved[0].Content)
		assert.Equal(t, "Recent message 2", retrieved[1].Content)
	})

	t.Run("GetMessageByID", func(t *testing.T) {
		message := &models.Message{
			RoomID:    "123456",
			UserID:    "user1",
			Username:  "testuser",
			Content:   "Test message for ID lookup",
			Timestamp: time.Now(),
		}

		err := repo.SaveMessage(ctx, message)
		require.NoError(t, err)
		require.False(t, message.ID.IsZero(), "Message ID should be set after saving")

		// Retrieve by ID
		retrieved, err := repo.GetMessageByID(ctx, message.ID)
		assert.NoError(t, err)
		if assert.NotNil(t, retrieved) {
			assert.Equal(t, message.Content, retrieved.Content)
			assert.Equal(t, message.UserID, retrieved.UserID)
		}
	})

	t.Run("GetMessageByID_NotFound", func(t *testing.T) {
		nonExistentID := primitive.NewObjectID()
		retrieved, err := repo.GetMessageByID(ctx, nonExistentID)
		assert.NoError(t, err)
		assert.Nil(t, retrieved)
	})

	t.Run("DeleteMessagesByRoom", func(t *testing.T) {
		roomID := "test-room-delete"

		// Create test messages
		for i := 0; i < 3; i++ {
			message := &models.Message{
				RoomID:    roomID,
				UserID:    "user1",
				Username:  "user1",
				Content:   "Message to delete",
				Timestamp: time.Now(),
			}
			err := repo.SaveMessage(ctx, message)
			require.NoError(t, err)
		}

		// Verify messages exist
		messages, err := repo.GetMessagesByRoom(ctx, roomID, 10)
		assert.NoError(t, err)
		assert.Len(t, messages, 3)

		// Delete messages
		err = repo.DeleteMessagesByRoom(ctx, roomID)
		assert.NoError(t, err)

		// Verify messages are deleted
		messages, err = repo.GetMessagesByRoom(ctx, roomID, 10)
		assert.NoError(t, err)
		assert.Len(t, messages, 0)
	})

	t.Run("DeleteExpiredMessages", func(t *testing.T) {
		roomID := "test-room-expired"
		oldTime := time.Now().Add(-2 * time.Hour)
		recentTime := time.Now().Add(-30 * time.Minute)

		// Create old and recent messages
		oldMessage := &models.Message{
			RoomID:    roomID,
			UserID:    "user1",
			Username:  "user1",
			Content:   "Old message",
			Timestamp: oldTime,
		}
		recentMessage := &models.Message{
			RoomID:    roomID,
			UserID:    "user1",
			Username:  "user1",
			Content:   "Recent message",
			Timestamp: recentTime,
		}

		err := repo.SaveMessage(ctx, oldMessage)
		require.NoError(t, err)
		err = repo.SaveMessage(ctx, recentMessage)
		require.NoError(t, err)

		// Delete messages older than 1 hour
		cutoff := time.Now().Add(-1 * time.Hour)
		deletedCount, err := repo.DeleteExpiredMessages(ctx, cutoff)
		assert.NoError(t, err)
		assert.Equal(t, int64(1), deletedCount)

		// Verify only recent message remains
		messages, err := repo.GetMessagesByRoom(ctx, roomID, 10)
		assert.NoError(t, err)
		assert.Len(t, messages, 1)
		assert.Equal(t, "Recent message", messages[0].Content)
	})

	t.Run("GetMessageCount", func(t *testing.T) {
		roomID := "test-room-count"

		// Create test messages
		for i := 0; i < 5; i++ {
			message := &models.Message{
				RoomID:    roomID,
				UserID:    "user1",
				Username:  "user1",
				Content:   "Count test message",
				Timestamp: time.Now(),
			}
			err := repo.SaveMessage(ctx, message)
			require.NoError(t, err)
		}

		// Get count
		count, err := repo.GetMessageCount(ctx, roomID)
		assert.NoError(t, err)
		assert.Equal(t, int64(5), count)
	})

	t.Run("GetMessagesByUser", func(t *testing.T) {
		roomID := "test-room-user"
		user1ID := "user1"
		user2ID := "user2"

		// Create messages from different users
		messages := []*models.Message{
			{
				RoomID:    roomID,
				UserID:    user1ID,
				Username:  "user1",
				Content:   "User 1 message 1",
				Timestamp: time.Now().Add(-2 * time.Minute),
			},
			{
				RoomID:    roomID,
				UserID:    user2ID,
				Username:  "user2",
				Content:   "User 2 message",
				Timestamp: time.Now().Add(-1 * time.Minute),
			},
			{
				RoomID:    roomID,
				UserID:    user1ID,
				Username:  "user1",
				Content:   "User 1 message 2",
				Timestamp: time.Now(),
			},
		}

		// Save messages
		for _, msg := range messages {
			err := repo.SaveMessage(ctx, msg)
			require.NoError(t, err)
		}

		// Get messages by user1
		user1Messages, err := repo.GetMessagesByUser(ctx, roomID, user1ID, 10)
		assert.NoError(t, err)
		assert.Len(t, user1Messages, 2)

		// Get messages by user2
		user2Messages, err := repo.GetMessagesByUser(ctx, roomID, user2ID, 10)
		assert.NoError(t, err)
		assert.Len(t, user2Messages, 1)
		assert.Equal(t, "User 2 message", user2Messages[0].Content)
	})

	t.Run("GetLatestMessageInRoom", func(t *testing.T) {
		roomID := "test-room-latest"

		// Create messages with different timestamps
		messages := []*models.Message{
			{
				RoomID:    roomID,
				UserID:    "user1",
				Username:  "user1",
				Content:   "First message",
				Timestamp: time.Now().Add(-2 * time.Minute),
			},
			{
				RoomID:    roomID,
				UserID:    "user2",
				Username:  "user2",
				Content:   "Latest message",
				Timestamp: time.Now(),
			},
			{
				RoomID:    roomID,
				UserID:    "user1",
				Username:  "user1",
				Content:   "Middle message",
				Timestamp: time.Now().Add(-1 * time.Minute),
			},
		}

		// Save messages
		for _, msg := range messages {
			err := repo.SaveMessage(ctx, msg)
			require.NoError(t, err)
		}

		// Get latest message
		latest, err := repo.GetLatestMessageInRoom(ctx, roomID)
		assert.NoError(t, err)
		assert.NotNil(t, latest)
		assert.Equal(t, "Latest message", latest.Content)
	})

	t.Run("GetLatestMessageInRoom_EmptyRoom", func(t *testing.T) {
		roomID := "empty-room"

		// Get latest message from empty room
		latest, err := repo.GetLatestMessageInRoom(ctx, roomID)
		assert.NoError(t, err)
		assert.Nil(t, latest)
	})
}