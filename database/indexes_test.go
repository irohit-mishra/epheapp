package database

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"

	"hyperlocal-chat-app/config"
)

func TestCreateIndexes_Success(t *testing.T) {
	if !isMongoDBAvailable() {
		t.Skip("MongoDB not available for testing")
	}

	cfg := &config.Config{
		MongoURI:     "mongodb://localhost:27017",
		DatabaseName: "test_indexes_db",
	}

	client, db, err := NewConnection(cfg)
	assert.NoError(t, err)
	defer client.Disconnect(context.Background())
	defer db.Drop(context.Background())

	err = CreateIndexes(db)
	assert.NoError(t, err)
}

func TestCreateIndexes_NilDatabase(t *testing.T) {
	err := CreateIndexes(nil)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "database cannot be nil")
}

func TestCreateRoomIndexes(t *testing.T) {
	if !isMongoDBAvailable() {
		t.Skip("MongoDB not available for testing")
	}

	cfg := &config.Config{
		MongoURI:     "mongodb://localhost:27017",
		DatabaseName: "test_room_indexes_db",
	}

	client, db, err := NewConnection(cfg)
	assert.NoError(t, err)
	defer client.Disconnect(context.Background())
	defer db.Drop(context.Background())

	collection := db.Collection("rooms")
	err = createRoomIndexes(collection)
	assert.NoError(t, err)

	// Verify indexes were created
	indexes := collection.Indexes()
	cursor, err := indexes.List(context.Background())
	assert.NoError(t, err)
	defer cursor.Close(context.Background())

	var indexSpecs []bson.M
	err = cursor.All(context.Background(), &indexSpecs)
	assert.NoError(t, err)

	// Should have at least the default _id index plus our custom indexes
	assert.GreaterOrEqual(t, len(indexSpecs), 1)

	// Check for specific indexes
	hasGeospatialIndex := false
	hasTTLIndex := false
	hasRoomIDIndex := false
	hasActiveIndex := false

	for _, spec := range indexSpecs {
		if key, ok := spec["key"].(bson.M); ok {
			if _, hasLocation := key["location"]; hasLocation {
				hasGeospatialIndex = true
			}
			if _, hasExpiresAt := key["expires_at"]; hasExpiresAt {
				hasTTLIndex = true
			}
			if _, hasRoomID := key["room_id"]; hasRoomID {
				hasRoomIDIndex = true
			}
			if _, hasActive := key["is_active"]; hasActive {
				hasActiveIndex = true
			}
		}
	}

	assert.True(t, hasGeospatialIndex, "Should have geospatial index on location")
	assert.True(t, hasTTLIndex, "Should have TTL index on expires_at")
	assert.True(t, hasRoomIDIndex, "Should have unique index on room_id")
	assert.True(t, hasActiveIndex, "Should have compound index including is_active")
}

func TestCreateUserIndexes(t *testing.T) {
	if !isMongoDBAvailable() {
		t.Skip("MongoDB not available for testing")
	}

	cfg := &config.Config{
		MongoURI:     "mongodb://localhost:27017",
		DatabaseName: "test_user_indexes_db",
	}

	client, db, err := NewConnection(cfg)
	assert.NoError(t, err)
	defer client.Disconnect(context.Background())
	defer db.Drop(context.Background())

	collection := db.Collection("users")
	err = createUserIndexes(collection)
	assert.NoError(t, err)

	// Verify indexes were created
	indexes := collection.Indexes()
	cursor, err := indexes.List(context.Background())
	assert.NoError(t, err)
	defer cursor.Close(context.Background())

	var indexSpecs []bson.M
	err = cursor.All(context.Background(), &indexSpecs)
	assert.NoError(t, err)

	// Should have at least the default _id index plus our custom indexes
	assert.GreaterOrEqual(t, len(indexSpecs), 1)

	// Check for specific indexes
	hasSessionIDIndex := false
	hasUsernameIndex := false

	for _, spec := range indexSpecs {
		if key, ok := spec["key"].(bson.M); ok {
			if _, hasSessionID := key["session_id"]; hasSessionID {
				hasSessionIDIndex = true
			}
			if _, hasUsername := key["username"]; hasUsername {
				hasUsernameIndex = true
			}
		}
	}

	assert.True(t, hasSessionIDIndex, "Should have unique index on session_id")
	assert.True(t, hasUsernameIndex, "Should have index on username")
}

func TestCreateMessageIndexes(t *testing.T) {
	if !isMongoDBAvailable() {
		t.Skip("MongoDB not available for testing")
	}

	cfg := &config.Config{
		MongoURI:     "mongodb://localhost:27017",
		DatabaseName: "test_message_indexes_db",
	}

	client, db, err := NewConnection(cfg)
	assert.NoError(t, err)
	defer client.Disconnect(context.Background())
	defer db.Drop(context.Background())

	collection := db.Collection("messages")
	err = createMessageIndexes(collection)
	assert.NoError(t, err)

	// Verify indexes were created
	indexes := collection.Indexes()
	cursor, err := indexes.List(context.Background())
	assert.NoError(t, err)
	defer cursor.Close(context.Background())

	var indexSpecs []bson.M
	err = cursor.All(context.Background(), &indexSpecs)
	assert.NoError(t, err)

	// Should have at least the default _id index plus our custom indexes
	assert.GreaterOrEqual(t, len(indexSpecs), 1)

	// Check for specific indexes
	hasRoomTimestampIndex := false
	hasTTLIndex := false

	for _, spec := range indexSpecs {
		if key, ok := spec["key"].(bson.M); ok {
			if roomID, hasRoomID := key["room_id"]; hasRoomID {
				if timestamp, hasTimestamp := key["timestamp"]; hasTimestamp && roomID == 1 && timestamp == 1 {
					hasRoomTimestampIndex = true
				}
			}
			if _, hasTimestamp := key["timestamp"]; hasTimestamp {
				if expireAfterSeconds, ok := spec["expireAfterSeconds"]; ok && expireAfterSeconds != nil {
					hasTTLIndex = true
				}
			}
		}
	}

	assert.True(t, hasRoomTimestampIndex, "Should have compound index on room_id and timestamp")
	assert.True(t, hasTTLIndex, "Should have TTL index on timestamp")
}

func TestCreateUserRoomHistoryIndexes(t *testing.T) {
	if !isMongoDBAvailable() {
		t.Skip("MongoDB not available for testing")
	}

	cfg := &config.Config{
		MongoURI:     "mongodb://localhost:27017",
		DatabaseName: "test_history_indexes_db",
	}

	client, db, err := NewConnection(cfg)
	assert.NoError(t, err)
	defer client.Disconnect(context.Background())
	defer db.Drop(context.Background())

	collection := db.Collection("user_room_history")
	err = createUserRoomHistoryIndexes(collection)
	assert.NoError(t, err)

	// Verify indexes were created
	indexes := collection.Indexes()
	cursor, err := indexes.List(context.Background())
	assert.NoError(t, err)
	defer cursor.Close(context.Background())

	var indexSpecs []bson.M
	err = cursor.All(context.Background(), &indexSpecs)
	assert.NoError(t, err)

	// Should have at least the default _id index plus our custom indexes
	assert.GreaterOrEqual(t, len(indexSpecs), 1)

	// Check for specific indexes
	hasUserIDIndex := false
	hasCompoundIndex := false

	for _, spec := range indexSpecs {
		if key, ok := spec["key"].(bson.M); ok {
			if userID, hasUserID := key["user_id"]; hasUserID {
				if lastActive, hasLastActive := key["last_active"]; hasLastActive && userID == 1 && lastActive == -1 {
					hasCompoundIndex = true
				} else if len(key) == 1 {
					hasUserIDIndex = true
				}
			}
		}
	}

	assert.True(t, hasUserIDIndex, "Should have index on user_id")
	assert.True(t, hasCompoundIndex, "Should have compound index on user_id and last_active")
}

func TestCreateIndexes_ExistingIndexes(t *testing.T) {
	if !isMongoDBAvailable() {
		t.Skip("MongoDB not available for testing")
	}

	cfg := &config.Config{
		MongoURI:     "mongodb://localhost:27017",
		DatabaseName: "test_existing_indexes_db",
	}

	client, db, err := NewConnection(cfg)
	assert.NoError(t, err)
	defer client.Disconnect(context.Background())
	defer db.Drop(context.Background())

	// Create indexes first time
	err = CreateIndexes(db)
	assert.NoError(t, err)

	// Create indexes second time - should not error
	err = CreateIndexes(db)
	assert.NoError(t, err)
}

func TestCreateIndexes_InvalidCollection(t *testing.T) {
	if !isMongoDBAvailable() {
		t.Skip("MongoDB not available for testing")
	}

	cfg := &config.Config{
		MongoURI:     "mongodb://localhost:27017",
		DatabaseName: "test_invalid_indexes_db",
	}

	client, db, err := NewConnection(cfg)
	assert.NoError(t, err)
	defer client.Disconnect(context.Background())
	defer db.Drop(context.Background())

	// Test with invalid collection name (empty string)
	collection := db.Collection("")
	err = createRoomIndexes(collection)
	assert.Error(t, err)
}

func TestGetIndexInfo(t *testing.T) {
	if !isMongoDBAvailable() {
		t.Skip("MongoDB not available for testing")
	}

	cfg := &config.Config{
		MongoURI:     "mongodb://localhost:27017",
		DatabaseName: "test_index_info_db",
	}

	client, db, err := NewConnection(cfg)
	assert.NoError(t, err)
	defer client.Disconnect(context.Background())
	defer db.Drop(context.Background())

	// Create indexes first
	err = CreateIndexes(db)
	assert.NoError(t, err)

	info, err := GetIndexInfo(db)
	assert.NoError(t, err)
	assert.NotNil(t, info)

	// Check that info contains expected collections
	assert.Contains(t, info, "rooms")
	assert.Contains(t, info, "users")
	assert.Contains(t, info, "messages")
	assert.Contains(t, info, "user_room_history")

	// Check that each collection has index information
	roomsInfo := info["rooms"].(map[string]interface{})
	assert.Contains(t, roomsInfo, "count")
	assert.Contains(t, roomsInfo, "indexes")

	indexCount := roomsInfo["count"].(int)
	assert.Greater(t, indexCount, 0)
}

func TestGetIndexInfo_NilDatabase(t *testing.T) {
	info, err := GetIndexInfo(nil)
	assert.Error(t, err)
	assert.Nil(t, info)
	assert.Contains(t, err.Error(), "database cannot be nil")
}

func TestDropIndexes(t *testing.T) {
	if !isMongoDBAvailable() {
		t.Skip("MongoDB not available for testing")
	}

	cfg := &config.Config{
		MongoURI:     "mongodb://localhost:27017",
		DatabaseName: "test_drop_indexes_db",
	}

	client, db, err := NewConnection(cfg)
	assert.NoError(t, err)
	defer client.Disconnect(context.Background())
	defer db.Drop(context.Background())

	// Create indexes first
	err = CreateIndexes(db)
	assert.NoError(t, err)

	// Drop indexes
	err = DropIndexes(db)
	assert.NoError(t, err)

	// Verify indexes were dropped (except _id indexes which can't be dropped)
	collections := []string{"rooms", "users", "messages", "user_room_history"}
	for _, collName := range collections {
		collection := db.Collection(collName)
		indexes := collection.Indexes()
		cursor, err := indexes.List(context.Background())
		assert.NoError(t, err)

		var indexSpecs []bson.M
		err = cursor.All(context.Background(), &indexSpecs)
		cursor.Close(context.Background())
		assert.NoError(t, err)

		// Should only have the default _id index
		assert.Equal(t, 1, len(indexSpecs))
		
		// Verify it's the _id index
		if len(indexSpecs) > 0 {
			key := indexSpecs[0]["key"].(bson.M)
			_, hasID := key["_id"]
			assert.True(t, hasID)
		}
	}
}

func TestDropIndexes_NilDatabase(t *testing.T) {
	err := DropIndexes(nil)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "database cannot be nil")
}

// Benchmark tests
func BenchmarkCreateIndexes(b *testing.B) {
	if !isMongoDBAvailable() {
		b.Skip("MongoDB not available for benchmarking")
	}

	cfg := &config.Config{
		MongoURI:     "mongodb://localhost:27017",
		DatabaseName: "benchmark_indexes_db",
	}

	client, db, err := NewConnection(cfg)
	if err != nil {
		b.Fatal(err)
	}
	defer client.Disconnect(context.Background())
	defer db.Drop(context.Background())

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		// Drop and recreate for each iteration
		DropIndexes(db)
		err := CreateIndexes(db)
		if err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkGetIndexInfo(b *testing.B) {
	if !isMongoDBAvailable() {
		b.Skip("MongoDB not available for benchmarking")
	}

	cfg := &config.Config{
		MongoURI:     "mongodb://localhost:27017",
		DatabaseName: "benchmark_indexes_db",
	}

	client, db, err := NewConnection(cfg)
	if err != nil {
		b.Fatal(err)
	}
	defer client.Disconnect(context.Background())
	defer db.Drop(context.Background())

	// Create indexes once
	err = CreateIndexes(db)
	if err != nil {
		b.Fatal(err)
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := GetIndexInfo(db)
		if err != nil {
			b.Fatal(err)
		}
	}
}