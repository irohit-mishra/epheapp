package database

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"

	"hyperlocal-chat-app/config"
)

func TestNewConnection_Success(t *testing.T) {
	// Skip if MongoDB is not available
	if !isMongoDBAvailable() {
		t.Skip("MongoDB not available for testing")
	}

	cfg := &config.Config{
		MongoURI:     "mongodb://localhost:27017",
		DatabaseName: "test_db",
	}

	client, db, err := NewConnection(cfg)
	assert.NoError(t, err)
	assert.NotNil(t, client)
	assert.NotNil(t, db)
	assert.Equal(t, "test_db", db.Name())

	// Clean up
	client.Disconnect(context.Background())
}

func TestNewConnection_InvalidURI(t *testing.T) {
	cfg := &config.Config{
		MongoURI:     "invalid-uri",
		DatabaseName: "test_db",
	}

	client, db, err := NewConnection(cfg)
	assert.Error(t, err)
	assert.Nil(t, client)
	assert.Nil(t, db)
}

func TestNewConnection_EmptyDatabaseName(t *testing.T) {
	cfg := &config.Config{
		MongoURI:     "mongodb://localhost:27017",
		DatabaseName: "",
	}

	client, db, err := NewConnection(cfg)
	assert.Error(t, err)
	assert.Nil(t, client)
	assert.Nil(t, db)
	assert.Contains(t, err.Error(), "database name cannot be empty")
}

func TestPingDatabase_Success(t *testing.T) {
	if !isMongoDBAvailable() {
		t.Skip("MongoDB not available for testing")
	}

	cfg := &config.Config{
		MongoURI:     "mongodb://localhost:27017",
		DatabaseName: "test_db",
	}

	client, _, err := NewConnection(cfg)
	assert.NoError(t, err)
	defer client.Disconnect(context.Background())

	err = PingDatabase(client)
	assert.NoError(t, err)
}

func TestPingDatabase_NilClient(t *testing.T) {
	err := PingDatabase(nil)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "client cannot be nil")
}

func TestPingDatabase_DisconnectedClient(t *testing.T) {
	if !isMongoDBAvailable() {
		t.Skip("MongoDB not available for testing")
	}

	cfg := &config.Config{
		MongoURI:     "mongodb://localhost:27017",
		DatabaseName: "test_db",
	}

	client, _, err := NewConnection(cfg)
	assert.NoError(t, err)

	// Disconnect the client
	client.Disconnect(context.Background())

	// Ping should fail
	err = PingDatabase(client)
	assert.Error(t, err)
}

func TestCloseConnection_Success(t *testing.T) {
	if !isMongoDBAvailable() {
		t.Skip("MongoDB not available for testing")
	}

	cfg := &config.Config{
		MongoURI:     "mongodb://localhost:27017",
		DatabaseName: "test_db",
	}

	client, _, err := NewConnection(cfg)
	assert.NoError(t, err)

	err = CloseConnection(client)
	assert.NoError(t, err)
}

func TestCloseConnection_NilClient(t *testing.T) {
	err := CloseConnection(nil)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "client cannot be nil")
}

func TestCloseConnection_AlreadyDisconnected(t *testing.T) {
	if !isMongoDBAvailable() {
		t.Skip("MongoDB not available for testing")
	}

	cfg := &config.Config{
		MongoURI:     "mongodb://localhost:27017",
		DatabaseName: "test_db",
	}

	client, _, err := NewConnection(cfg)
	assert.NoError(t, err)

	// Disconnect once
	err = CloseConnection(client)
	assert.NoError(t, err)

	// Disconnect again should not error
	err = CloseConnection(client)
	assert.NoError(t, err)
}

func TestGetConnectionOptions(t *testing.T) {
	cfg := &config.Config{
		MongoURI:       "mongodb://localhost:27017",
		MaxConnections: 50,
		ReadTimeout:    30 * time.Second,
		WriteTimeout:   30 * time.Second,
	}

	opts := getConnectionOptions(cfg)
	assert.NotNil(t, opts)

	// Check that options are set correctly
	assert.NotNil(t, opts.MaxPoolSize)
	assert.Equal(t, uint64(50), *opts.MaxPoolSize)
}

func TestValidateConfig(t *testing.T) {
	tests := []struct {
		name        string
		config      *config.Config
		expectError bool
		errorMsg    string
	}{
		{
			name: "valid config",
			config: &config.Config{
				MongoURI:     "mongodb://localhost:27017",
				DatabaseName: "test_db",
			},
			expectError: false,
		},
		{
			name:        "nil config",
			config:      nil,
			expectError: true,
			errorMsg:    "config cannot be nil",
		},
		{
			name: "empty mongo URI",
			config: &config.Config{
				MongoURI:     "",
				DatabaseName: "test_db",
			},
			expectError: true,
			errorMsg:    "mongo URI cannot be empty",
		},
		{
			name: "empty database name",
			config: &config.Config{
				MongoURI:     "mongodb://localhost:27017",
				DatabaseName: "",
			},
			expectError: true,
			errorMsg:    "database name cannot be empty",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateConfig(tt.config)
			if tt.expectError {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), tt.errorMsg)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestConnectionWithTimeout(t *testing.T) {
	if !isMongoDBAvailable() {
		t.Skip("MongoDB not available for testing")
	}

	cfg := &config.Config{
		MongoURI:     "mongodb://localhost:27017",
		DatabaseName: "test_db",
		ReadTimeout:  1 * time.Second,
		WriteTimeout: 1 * time.Second,
	}

	client, db, err := NewConnection(cfg)
	assert.NoError(t, err)
	assert.NotNil(t, client)
	assert.NotNil(t, db)

	// Test that connection works with timeout
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	err = client.Ping(ctx, nil)
	assert.NoError(t, err)

	// Clean up
	client.Disconnect(context.Background())
}

func TestConnectionPooling(t *testing.T) {
	if !isMongoDBAvailable() {
		t.Skip("MongoDB not available for testing")
	}

	cfg := &config.Config{
		MongoURI:       "mongodb://localhost:27017",
		DatabaseName:   "test_db",
		MaxConnections: 10,
	}

	client, _, err := NewConnection(cfg)
	assert.NoError(t, err)
	defer client.Disconnect(context.Background())

	// Test multiple concurrent operations to verify pooling
	done := make(chan bool, 5)
	for i := 0; i < 5; i++ {
		go func() {
			ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
			defer cancel()
			
			err := client.Ping(ctx, nil)
			assert.NoError(t, err)
			done <- true
		}()
	}

	// Wait for all goroutines to complete
	for i := 0; i < 5; i++ {
		<-done
	}
}

// Helper function to check if MongoDB is available
func isMongoDBAvailable() bool {
	client, err := mongo.Connect(context.Background(), options.Client().ApplyURI("mongodb://localhost:27017"))
	if err != nil {
		return false
	}
	defer client.Disconnect(context.Background())

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	err = client.Ping(ctx, nil)
	return err == nil
}

// Benchmark tests
func BenchmarkNewConnection(b *testing.B) {
	if !isMongoDBAvailable() {
		b.Skip("MongoDB not available for benchmarking")
	}

	cfg := &config.Config{
		MongoURI:     "mongodb://localhost:27017",
		DatabaseName: "test_db",
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		client, _, err := NewConnection(cfg)
		if err != nil {
			b.Fatal(err)
		}
		client.Disconnect(context.Background())
	}
}

func BenchmarkPingDatabase(b *testing.B) {
	if !isMongoDBAvailable() {
		b.Skip("MongoDB not available for benchmarking")
	}

	cfg := &config.Config{
		MongoURI:     "mongodb://localhost:27017",
		DatabaseName: "test_db",
	}

	client, _, err := NewConnection(cfg)
	if err != nil {
		b.Fatal(err)
	}
	defer client.Disconnect(context.Background())

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		err := PingDatabase(client)
		if err != nil {
			b.Fatal(err)
		}
	}
}