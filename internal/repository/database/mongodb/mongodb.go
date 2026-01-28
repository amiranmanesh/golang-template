package mongodb

import (
	"context"
	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"go.mongodb.org/mongo-driver/mongo/readpref"
)

// ============================================================
// MongoDB Configuration
// ============================================================

// Config holds MongoDB connection configuration
type Config struct {
	URI            string
	Database       string
	MaxPoolSize    uint64
	MinPoolSize    uint64
	ConnectTimeout time.Duration
	SocketTimeout  time.Duration
}

// ============================================================
// MongoDB Repository Implementation
// ============================================================

// Repository implements MongoDBRepository interface
type Repository struct {
	client   *mongo.Client
	database *mongo.Database
	dbName   string
}

// New creates a new MongoDB repository instance
func New(cfg Config) (*Repository, error) {
	// Set defaults
	if cfg.MaxPoolSize == 0 {
		cfg.MaxPoolSize = 100
	}
	if cfg.MinPoolSize == 0 {
		cfg.MinPoolSize = 10
	}
	if cfg.ConnectTimeout == 0 {
		cfg.ConnectTimeout = 10 * time.Second
	}
	if cfg.SocketTimeout == 0 {
		cfg.SocketTimeout = 5 * time.Second
	}

	// Configure client options
	clientOptions := options.Client().
		ApplyURI(cfg.URI).
		SetMaxPoolSize(cfg.MaxPoolSize).
		SetMinPoolSize(cfg.MinPoolSize).
		SetConnectTimeout(cfg.ConnectTimeout).
		SetSocketTimeout(cfg.SocketTimeout)

	// Create context with timeout
	ctx, cancel := context.WithTimeout(context.Background(), cfg.ConnectTimeout)
	defer cancel()

	// Connect to MongoDB
	client, err := mongo.Connect(ctx, clientOptions)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to mongodb: %w", err)
	}

	// Ping to verify connection
	if err := client.Ping(ctx, readpref.Primary()); err != nil {
		_ = client.Disconnect(ctx)
		return nil, fmt.Errorf("failed to ping mongodb: %w", err)
	}

	database := client.Database(cfg.Database)

	return &Repository{
		client:   client,
		database: database,
		dbName:   cfg.Database,
	}, nil
}

// Ping checks the MongoDB connection
func (r *Repository) Ping(ctx context.Context) error {
	return r.client.Ping(ctx, readpref.Primary())
}

// Close closes the MongoDB connection
func (r *Repository) Close(ctx context.Context) error {
	if r.client != nil {
		return r.client.Disconnect(ctx)
	}
	return nil
}

// GetDatabase returns the database instance as interface{}
func (r *Repository) GetDatabase() interface{} {
	return r.database
}

// GetCollection returns a collection instance as interface{}
func (r *Repository) GetCollection(name string) interface{} {
	return r.database.Collection(name)
}

// GetDatabaseTyped returns the typed *mongo.Database (helper for internal use)
func (r *Repository) GetDatabaseTyped() *mongo.Database {
	return r.database
}

// GetCollectionTyped returns a typed *mongo.Collection (helper for internal use)
func (r *Repository) GetCollectionTyped(name string) *mongo.Collection {
	return r.database.Collection(name)
}

// HealthCheck performs a health check on MongoDB
func (r *Repository) HealthCheck(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()

	if err := r.Ping(ctx); err != nil {
		return fmt.Errorf("mongodb health check failed: %w", err)
	}

	return nil
}
