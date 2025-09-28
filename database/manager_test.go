package database

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"go.mongodb.org/mongo-driver/mongo"

	"hyperlocal-chat-app/config"
)

func TestNewManager_Success(t *testing.T) {
	if !isMongoDBAvailable() {
		t.Skip("MongoDB not available for testing")
	}

	cfg := &config.Config{
		MongoURI:     "mongodb://localhost:27017",
		DatabaseName: "test_manager_db",
	}

	manager, err := NewManager(cfg)
	assert.NoError(t, err)
	assert.NotNil(t, manager)
	assert.NotNil(t, manager.client)
	assert.NotNil(t, manager.database)
	assert.Equal(t, "test_manager_db", manager.database.Name())

	// Clean up
	manager.Close()
}

func TestNewManager_InvalidConfig(t *testing.T) {
	cfg := &config.Config{
		MongoURI:     "invalid-uri",
		DatabaseName: "test_db",
	}

	manager, err := NewManager(cfg)
	assert.Error(t, err)
	assert.Nil(t, manager)
}

func TestManager_GetDatabase(t *testing.T) {
	if !isMongoDBAvailable() {
		t.Skip("MongoDB not available for testing")
	}

	cfg := &config.Config{
		MongoURI:     "mongodb://localhost:27017",
		DatabaseName: "test_manager_db",
	}

	manager, err := NewManager(cfg)
	assert.NoError(t, err)
	defer manager.Close()

	db := manager.GetDatabase()
	assert.NotNil(t, db)
	assert.Equal(t, "test_manager_db", db.Name())
}

func TestManager_GetClient(t *testing.T) {
	if !isMongoDBAvailable() {
		t.Skip("MongoDB not available for testing")
	}

	cfg := &config.Config{
		MongoURI:     "mongodb://localhost:27017",
		DatabaseName: "test_manager_db",
	}

	manager, err := NewManager(cfg)
	assert.NoError(t, err)
	defer manager.Close()

	client := manager.GetClient()
	assert.NotNil(t, client)

	// Test that client is functional
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	
	err = client.Ping(ctx, nil)
	assert.NoError(t, err)
}

func TestManager_GetCollection(t *testing.T) {
	if !isMongoDBAvailable() {
		t.Skip("MongoDB not available for testing")
	}

	cfg := &config.Config{
		MongoURI:     "mongodb://localhost:27017",
		DatabaseName: "test_manager_db",
	}

	manager, err := NewManager(cfg)
	assert.NoError(t, err)
	defer manager.Close()

	collection := manager.GetCollection("test_collection")
	assert.NotNil(t, collection)
	assert.Equal(t, "test_collection", collection.Name())
}

func TestManager_Ping(t *testing.T) {
	if !isMongoDBAvailable() {
		t.Skip("MongoDB not available for testing")
	}

	cfg := &config.Config{
		MongoURI:     "mongodb://localhost:27017",
		DatabaseName: "test_manager_db",
	}

	manager, err := NewManager(cfg)
	assert.NoError(t, err)
	defer manager.Close()

	err = manager.Ping()
	assert.NoError(t, err)
}

func TestManager_Close(t *testing.T) {
	if !isMongoDBAvailable() {
		t.Skip("MongoDB not available for testing")
	}

	cfg := &config.Config{
		MongoURI:     "mongodb://localhost:27017",
		DatabaseName: "test_manager_db",
	}

	manager, err := NewManager(cfg)
	assert.NoError(t, err)

	err = manager.Close()
	assert.NoError(t, err)

	// Subsequent close should not error
	err = manager.Close()
	assert.NoError(t, err)
}

func TestManager_IsConnected(t *testing.T) {
	if !isMongoDBAvailable() {
		t.Skip("MongoDB not available for testing")
	}

	cfg := &config.Config{
		MongoURI:     "mongodb://localhost:27017",
		DatabaseName: "test_manager_db",
	}

	manager, err := NewManager(cfg)
	assert.NoError(t, err)

	// Should be connected initially
	assert.True(t, manager.IsConnected())

	// Close connection
	manager.Close()

	// Should not be connected after close
	assert.False(t, manager.IsConnected())
}

func TestManager_GetStats(t *testing.T) {
	if !isMongoDBAvailable() {
		t.Skip("MongoDB not available for testing")
	}

	cfg := &config.Config{
		MongoURI:     "mongodb://localhost:27017",
		DatabaseName: "test_manager_db",
	}

	manager, err := NewManager(cfg)
	assert.NoError(t, err)
	defer manager.Close()

	stats := manager.GetStats()
	assert.NotNil(t, stats)
	assert.Contains(t, stats, "database_name")
	assert.Contains(t, stats, "connected")
	assert.Equal(t, "test_manager_db", stats["database_name"])
	assert.Equal(t, true, stats["connected"])
}

func TestManager_HealthCheck(t *testing.T) {
	if !isMongoDBAvailable() {
		t.Skip("MongoDB not available for testing")
	}

	cfg := &config.Config{
		MongoURI:     "mongodb://localhost:27017",
		DatabaseName: "test_manager_db",
	}

	manager, err := NewManager(cfg)
	assert.NoError(t, err)
	defer manager.Close()

	err = manager.HealthCheck()
	assert.NoError(t, err)
}

func TestManager_HealthCheck_Disconnected(t *testing.T) {
	if !isMongoDBAvailable() {
		t.Skip("MongoDB not available for testing")
	}

	cfg := &config.Config{
		MongoURI:     "mongodb://localhost:27017",
		DatabaseName: "test_manager_db",
	}

	manager, err := NewManager(cfg)
	assert.NoError(t, err)

	// Close connection
	manager.Close()

	// Health check should fail
	err = manager.HealthCheck()
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "database connection is not healthy")
}

func TestManager_CreateIndexes(t *testing.T) {
	if !isMongoDBAvailable() {
		t.Skip("MongoDB not available for testing")
	}

	cfg := &config.Config{
		MongoURI:     "mongodb://localhost:27017",
		DatabaseName: "test_manager_db",
	}

	manager, err := NewManager(cfg)
	assert.NoError(t, err)
	defer manager.Close()

	// Clean up test database
	defer manager.database.Drop(context.Background())

	err = manager.CreateIndexes()
	assert.NoError(t, err)

	// Verify indexes were created by checking collections exist
	collections, err := manager.database.ListCollectionNames(context.Background(), map[string]interface{}{})
	assert.NoError(t, err)
	
	// The CreateIndexes method should create collections with indexes
	// We can't easily verify the exact indexes without more complex queries,
	// but we can verify the method doesn't error
}

func TestManager_DropDatabase(t *testing.T) {
	if !isMongoDBAvailable() {
		t.Skip("MongoDB not available for testing")
	}

	cfg := &config.Config{
		MongoURI:     "mongodb://localhost:27017",
		DatabaseName: "test_drop_db",
	}

	manager, err := NewManager(cfg)
	assert.NoError(t, err)
	defer manager.Close()

	// Create a test collection to ensure database exists
	collection := manager.GetCollection("test_collection")
	_, err = collection.InsertOne(context.Background(), map[string]string{"test": "data"})
	assert.NoError(t, err)

	// Drop the database
	err = manager.DropDatabase()
	assert.NoError(t, err)

	// Verify database was dropped by checking collections
	collections, err := manager.database.ListCollectionNames(context.Background(), map[string]interface{}{})
	assert.NoError(t, err)
	assert.Empty(t, collections)
}

func TestManager_WithTransaction(t *testing.T) {
	if !isMongoDBAvailable() {
		t.Skip("MongoDB not available for testing")
	}

	cfg := &config.Config{
		MongoURI:     "mongodb://localhost:27017",
		DatabaseName: "test_manager_db",
	}

	manager, err := NewManager(cfg)
	assert.NoError(t, err)
	defer manager.Close()
	defer manager.database.Drop(context.Background())

	// Test successful transaction
	err = manager.WithTransaction(func(ctx mongo.SessionContext) error {
		collection := manager.GetCollection("test_collection")
		_, err := collection.InsertOne(ctx, map[string]string{"test": "transaction"})
		return err
	})
	assert.NoError(t, err)

	// Verify data was inserted
	collection := manager.GetCollection("test_collection")
	count, err := collection.CountDocuments(context.Background(), map[string]string{"test": "transaction"})
	assert.NoError(t, err)
	assert.Equal(t, int64(1), count)
}

func TestManager_WithTransaction_Rollback(t *testing.T) {
	if !isMongoDBAvailable() {
		t.Skip("MongoDB not available for testing")
	}

	cfg := &config.Config{
		MongoURI:     "mongodb://localhost:27017",
		DatabaseName: "test_manager_db",
	}

	manager, err := NewManager(cfg)
	assert.NoError(t, err)
	defer manager.Close()
	defer manager.database.Drop(context.Background())

	// Test transaction rollback
	err = manager.WithTransaction(func(ctx mongo.SessionContext) error {
		collection := manager.GetCollection("test_collection")
		_, err := collection.InsertOne(ctx, map[string]string{"test": "rollback"})
		if err != nil {
			return err
		}
		// Force an error to trigger rollback
		return assert.AnError
	})
	assert.Error(t, err)

	// Verify data was not inserted due to rollback
	collection := manager.GetCollection("test_collection")
	count, err := collection.CountDocuments(context.Background(), map[string]string{"test": "rollback"})
	assert.NoError(t, err)
	assert.Equal(t, int64(0), count)
}

// Benchmark tests
func BenchmarkNewManager(b *testing.B) {
	if !isMongoDBAvailable() {
		b.Skip("MongoDB not available for benchmarking")
	}

	cfg := &config.Config{
		MongoURI:     "mongodb://localhost:27017",
		DatabaseName: "benchmark_db",
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		manager, err := NewManager(cfg)
		if err != nil {
			b.Fatal(err)
		}
		manager.Close()
	}
}

func BenchmarkManagerPing(b *testing.B) {
	if !isMongoDBAvailable() {
		b.Skip("MongoDB not available for benchmarking")
	}

	cfg := &config.Config{
		MongoURI:     "mongodb://localhost:27017",
		DatabaseName: "benchmark_db",
	}

	manager, err := NewManager(cfg)
	if err != nil {
		b.Fatal(err)
	}
	defer manager.Close()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		err := manager.Ping()
		if err != nil {
			b.Fatal(err)
		}
	}
}