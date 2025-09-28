package database

import (
	"context"
	"fmt"
	"time"

	"hyperlocal-chat-app/config"
)

// Manager handles database operations and lifecycle
type Manager struct {
	DB     *DB
	config *config.Config
}

// NewManager creates a new database manager
func NewManager(cfg *config.Config) *Manager {
	return &Manager{
		config: cfg,
	}
}

// Initialize connects to the database and sets up indexes
func (m *Manager) Initialize() error {
	// Create connection configuration from enhanced config
	connConfig := ConnectionConfig{
		URI:             m.config.Database.URI,
		Database:        m.config.Database.Database,
		MaxPoolSize:     m.config.Database.MaxPoolSize,
		MinPoolSize:     m.config.Database.MinPoolSize,
		MaxConnIdleTime: m.config.Database.MaxConnIdleTime,
		Timeout:         m.config.Database.ConnectTimeout,
	}

	// Establish database connection
	db, err := NewConnection(connConfig)
	if err != nil {
		return fmt.Errorf("failed to initialize database connection: %w", err)
	}

	m.DB = db

	// Initialize indexes
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := m.DB.InitializeIndexes(ctx); err != nil {
		return fmt.Errorf("failed to initialize database indexes: %w", err)
	}

	return nil
}

// Close gracefully closes the database connection
func (m *Manager) Close() error {
	if m.DB != nil {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		return m.DB.Close(ctx)
	}
	return nil
}

// HealthCheck performs a health check on the database connection
func (m *Manager) HealthCheck() error {
	if m.DB == nil {
		return fmt.Errorf("database not initialized")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	return m.DB.Ping(ctx)
}