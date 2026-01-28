package repository

import (
	"context"
	"database/sql"
	"time"
)

// ============================================================
// Database Interfaces
// ============================================================

// PostgresRepository defines the interface for PostgreSQL database operations
type PostgresRepository interface {
	// Connection management
	GetDB() *sql.DB
	Ping(ctx context.Context) error
	Close() error

	// Transaction support
	BeginTx(ctx context.Context, opts *sql.TxOptions) (*sql.Tx, error)

	// Query operations
	QueryRow(ctx context.Context, query string, args ...interface{}) *sql.Row
	Query(ctx context.Context, query string, args ...interface{}) (*sql.Rows, error)
	Exec(ctx context.Context, query string, args ...interface{}) (sql.Result, error)

	// Health check
	HealthCheck(ctx context.Context) error
}

// RedisRepository defines the interface for Redis operations
type RedisRepository interface {
	// Connection management
	Ping(ctx context.Context) error
	Close() error

	// String operations
	Get(ctx context.Context, key string) (string, error)
	Set(ctx context.Context, key string, value interface{}, expiration time.Duration) error
	Del(ctx context.Context, keys ...string) error
	Exists(ctx context.Context, keys ...string) (int64, error)

	// Hash operations
	HGet(ctx context.Context, key, field string) (string, error)
	HSet(ctx context.Context, key string, values ...interface{}) error
	HGetAll(ctx context.Context, key string) (map[string]string, error)
	HDel(ctx context.Context, key string, fields ...string) error

	// Set operations
	SAdd(ctx context.Context, key string, members ...interface{}) error
	SMembers(ctx context.Context, key string) ([]string, error)
	SRem(ctx context.Context, key string, members ...interface{}) error

	// Sorted set operations
	ZAdd(ctx context.Context, key string, members ...interface{}) error
	ZRange(ctx context.Context, key string, start, stop int64) ([]string, error)
	ZRem(ctx context.Context, key string, members ...interface{}) error

	// Key operations
	Expire(ctx context.Context, key string, expiration time.Duration) error
	TTL(ctx context.Context, key string) (time.Duration, error)

	// Health check
	HealthCheck(ctx context.Context) error
}

// MongoDBRepository defines the interface for MongoDB operations
type MongoDBRepository interface {
	// Connection management
	Ping(ctx context.Context) error
	Close(ctx context.Context) error

	// Database operations
	GetDatabase() interface{} // Returns *mongo.Database but kept as interface to avoid dependency

	// Collection operations
	GetCollection(name string) interface{} // Returns *mongo.Collection

	// Health check
	HealthCheck(ctx context.Context) error
}

// ============================================================
// Distributed Lock Interfaces
// ============================================================

// RedsyncRepository defines the interface for distributed locking operations
type RedsyncRepository interface {
	// NewLock creates a new distributed lock with the given name
	// Returns a lock interface defined in the redsync package
	// opts are implementation-specific lock options
	NewLock(name string, opts ...interface{}) interface{}

	// LockResource is a helper to acquire lock, execute function, and release lock
	LockResource(ctx context.Context, lockName string, fn func(ctx context.Context) error, opts ...interface{}) error

	// TryLockResource tries to acquire lock and execute function if successful
	TryLockResource(ctx context.Context, lockName string, fn func(ctx context.Context) error, opts ...interface{}) (executed bool, err error)
}

// ============================================================
// Repository Manager Interface
// ============================================================

// RepositoryManager manages all database connections with graceful shutdown
type RepositoryManager interface {
	// Getters
	Postgres() PostgresRepository
	PostgresRead() PostgresRepository
	Redis() RedisRepository
	MongoDB() MongoDBRepository
	Redsync() RedsyncRepository

	// Lifecycle
	Shutdown(ctx context.Context) error
	HealthCheck(ctx context.Context) error
}
