package repository

import (
	"context"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"hyperlocal-chat-app/models"
)

// MessageRepository handles message data operations
type MessageRepository struct {
	collection *mongo.Collection
}

// NewMessageRepository creates a new message repository
func NewMessageRepository(db *mongo.Database) *MessageRepository {
	return &MessageRepository{
		collection: db.Collection("messages"),
	}
}

// SaveMessage saves a message to the database
func (r *MessageRepository) SaveMessage(ctx context.Context, message *models.Message) error {
	// Ensure message has a timestamp
	if message.Timestamp.IsZero() {
		message.Timestamp = time.Now()
	}

	// Sanitize content before saving
	message.SanitizeContent()

	// Validate message before saving
	if err := message.Validate(); err != nil {
		return err
	}

	result, err := r.collection.InsertOne(ctx, message)
	if err != nil {
		return err
	}

	// Set the ID from the insert result
	if oid, ok := result.InsertedID.(primitive.ObjectID); ok {
		message.ID = oid
	}

	return nil
}

// GetMessagesByRoom retrieves messages for a specific room
func (r *MessageRepository) GetMessagesByRoom(ctx context.Context, roomID string, limit int) ([]*models.Message, error) {
	// Set default limit if not specified
	if limit <= 0 {
		limit = 50
	}

	// Create filter for room ID
	filter := bson.M{"room_id": roomID}

	// Create options with sorting by timestamp (newest first) and limit
	opts := options.Find().
		SetSort(bson.D{{Key: "timestamp", Value: -1}}).
		SetLimit(int64(limit))

	cursor, err := r.collection.Find(ctx, filter, opts)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var messages []*models.Message
	if err := cursor.All(ctx, &messages); err != nil {
		return nil, err
	}

	// Reverse the slice to get chronological order (oldest first)
	for i, j := 0, len(messages)-1; i < j; i, j = i+1, j-1 {
		messages[i], messages[j] = messages[j], messages[i]
	}

	return messages, nil
}

// GetRecentMessagesByRoom retrieves recent messages for a room since a specific time
func (r *MessageRepository) GetRecentMessagesByRoom(ctx context.Context, roomID string, since time.Time, limit int) ([]*models.Message, error) {
	// Set default limit if not specified
	if limit <= 0 {
		limit = 50
	}

	// Create filter for room ID and timestamp
	filter := bson.M{
		"room_id": roomID,
		"timestamp": bson.M{"$gte": since},
	}

	// Create options with sorting by timestamp (oldest first) and limit
	opts := options.Find().
		SetSort(bson.D{{Key: "timestamp", Value: 1}}).
		SetLimit(int64(limit))

	cursor, err := r.collection.Find(ctx, filter, opts)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var messages []*models.Message
	if err := cursor.All(ctx, &messages); err != nil {
		return nil, err
	}

	return messages, nil
}

// GetMessageByID retrieves a specific message by ID
func (r *MessageRepository) GetMessageByID(ctx context.Context, messageID primitive.ObjectID) (*models.Message, error) {
	filter := bson.M{"_id": messageID}

	var message models.Message
	err := r.collection.FindOne(ctx, filter).Decode(&message)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, nil
		}
		return nil, err
	}

	return &message, nil
}

// DeleteMessagesByRoom deletes all messages for a specific room
func (r *MessageRepository) DeleteMessagesByRoom(ctx context.Context, roomID string) error {
	filter := bson.M{"room_id": roomID}
	_, err := r.collection.DeleteMany(ctx, filter)
	return err
}

// DeleteExpiredMessages deletes messages older than the specified duration
func (r *MessageRepository) DeleteExpiredMessages(ctx context.Context, olderThan time.Time) (int64, error) {
	filter := bson.M{
		"timestamp": bson.M{"$lt": olderThan},
	}

	result, err := r.collection.DeleteMany(ctx, filter)
	if err != nil {
		return 0, err
	}

	return result.DeletedCount, nil
}

// GetMessageCount returns the total number of messages in a room
func (r *MessageRepository) GetMessageCount(ctx context.Context, roomID string) (int64, error) {
	filter := bson.M{"room_id": roomID}
	return r.collection.CountDocuments(ctx, filter)
}

// GetMessagesByUser retrieves messages sent by a specific user in a room
func (r *MessageRepository) GetMessagesByUser(ctx context.Context, roomID, userID string, limit int) ([]*models.Message, error) {
	// Set default limit if not specified
	if limit <= 0 {
		limit = 50
	}

	// Create filter for room ID and user ID
	filter := bson.M{
		"room_id": roomID,
		"user_id": userID,
	}

	// Create options with sorting by timestamp (newest first) and limit
	opts := options.Find().
		SetSort(bson.D{{Key: "timestamp", Value: -1}}).
		SetLimit(int64(limit))

	cursor, err := r.collection.Find(ctx, filter, opts)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var messages []*models.Message
	if err := cursor.All(ctx, &messages); err != nil {
		return nil, err
	}

	return messages, nil
}

// UpdateMessage updates an existing message (for moderation purposes)
func (r *MessageRepository) UpdateMessage(ctx context.Context, messageID primitive.ObjectID, updates bson.M) error {
	filter := bson.M{"_id": messageID}
	update := bson.M{"$set": updates}

	_, err := r.collection.UpdateOne(ctx, filter, update)
	return err
}

// GetLatestMessageInRoom gets the most recent message in a room
func (r *MessageRepository) GetLatestMessageInRoom(ctx context.Context, roomID string) (*models.Message, error) {
	filter := bson.M{"room_id": roomID}
	opts := options.FindOne().SetSort(bson.D{{Key: "timestamp", Value: -1}})

	var message models.Message
	err := r.collection.FindOne(ctx, filter, opts).Decode(&message)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, nil
		}
		return nil, err
	}

	return &message, nil
}