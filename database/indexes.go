package database

import (
	"context"
	"log"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// CollectionNames defines the collection names used in the application
const (
	UsersCollection        = "users"
	RoomsCollection        = "rooms"
	MessagesCollection     = "messages"
	UserRoomHistoryCollection = "user_room_history"
)

// InitializeIndexes creates all necessary indexes for the application
func (db *DB) InitializeIndexes(ctx context.Context) error {
	log.Println("Initializing database indexes...")

	// Initialize indexes for each collection
	if err := db.createUsersIndexes(ctx); err != nil {
		return err
	}

	if err := db.createRoomsIndexes(ctx); err != nil {
		return err
	}

	if err := db.createMessagesIndexes(ctx); err != nil {
		return err
	}

	if err := db.createUserRoomHistoryIndexes(ctx); err != nil {
		return err
	}

	log.Println("Database indexes initialized successfully")
	return nil
}

// createUsersIndexes creates indexes for the users collection
func (db *DB) createUsersIndexes(ctx context.Context) error {
	collection := db.Database.Collection(UsersCollection)

	indexes := []mongo.IndexModel{
		{
			Keys:    bson.D{{Key: "session_id", Value: 1}},
			Options: options.Index().SetUnique(true),
		},
		{
			Keys: bson.D{{Key: "location", Value: "2dsphere"}},
		},
		{
			Keys: bson.D{{Key: "last_active", Value: 1}},
		},
	}

	_, err := collection.Indexes().CreateMany(ctx, indexes)
	if err != nil {
		return err
	}

	log.Println("Users collection indexes created")
	return nil
}

// createRoomsIndexes creates indexes for the rooms collection
func (db *DB) createRoomsIndexes(ctx context.Context) error {
	collection := db.Database.Collection(RoomsCollection)

	indexes := []mongo.IndexModel{
		{
			Keys:    bson.D{{Key: "room_id", Value: 1}},
			Options: options.Index().SetUnique(true),
		},
		{
			Keys: bson.D{{Key: "location", Value: "2dsphere"}},
		},
		{
			Keys: bson.D{
				{Key: "is_active", Value: 1},
				{Key: "expires_at", Value: 1},
			},
		},
		{
			Keys:    bson.D{{Key: "expires_at", Value: 1}},
			Options: options.Index().SetExpireAfterSeconds(0),
		},
		{
			Keys: bson.D{{Key: "creator_id", Value: 1}},
		},
	}

	_, err := collection.Indexes().CreateMany(ctx, indexes)
	if err != nil {
		return err
	}

	log.Println("Rooms collection indexes created")
	return nil
}

// createMessagesIndexes creates indexes for the messages collection
func (db *DB) createMessagesIndexes(ctx context.Context) error {
	collection := db.Database.Collection(MessagesCollection)

	indexes := []mongo.IndexModel{
		{
			Keys: bson.D{{Key: "room_id", Value: 1}},
		},
		{
			Keys: bson.D{
				{Key: "room_id", Value: 1},
				{Key: "timestamp", Value: 1},
			},
		},
		{
			// TTL index for message cleanup (48 hours after creation)
			Keys:    bson.D{{Key: "timestamp", Value: 1}},
			Options: options.Index().SetExpireAfterSeconds(172800), // 48 hours
		},
	}

	_, err := collection.Indexes().CreateMany(ctx, indexes)
	if err != nil {
		return err
	}

	log.Println("Messages collection indexes created")
	return nil
}

// createUserRoomHistoryIndexes creates indexes for the user_room_history collection
func (db *DB) createUserRoomHistoryIndexes(ctx context.Context) error {
	collection := db.Database.Collection(UserRoomHistoryCollection)

	indexes := []mongo.IndexModel{
		{
			Keys: bson.D{
				{Key: "user_id", Value: 1},
				{Key: "last_active", Value: -1},
			},
		},
		{
			Keys: bson.D{
				{Key: "user_id", Value: 1},
				{Key: "room_id", Value: 1},
			},
			Options: options.Index().SetUnique(true),
		},
		{
			// TTL index for history cleanup (7 days after last activity)
			Keys:    bson.D{{Key: "last_active", Value: 1}},
			Options: options.Index().SetExpireAfterSeconds(604800), // 7 days
		},
	}

	_, err := collection.Indexes().CreateMany(ctx, indexes)
	if err != nil {
		return err
	}

	log.Println("User room history collection indexes created")
	return nil
}

// DropAllIndexes drops all indexes (useful for testing)
func (db *DB) DropAllIndexes(ctx context.Context) error {
	collections := []string{
		UsersCollection,
		RoomsCollection,
		MessagesCollection,
		UserRoomHistoryCollection,
	}

	for _, collName := range collections {
		collection := db.Database.Collection(collName)
		if _, err := collection.Indexes().DropAll(ctx); err != nil {
			return err
		}
	}

	log.Println("All indexes dropped")
	return nil
}