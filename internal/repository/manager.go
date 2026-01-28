package repository

import (
	"context"
	"fmt"
	"sync"
	"time"

	"template/config"
	"template/internal/repository/database/mongodb"
	"template/internal/repository/database/postgres"
	"template/internal/repository/database/redis"
	"template/internal/repository/database/redsync"
)

// ============================================================
// Manager Implementation
// ============================================================

// Manager implements RepositoryManager interface
type Manager struct {
	postgresWrite *postgres.Repository
	postgresRead  *postgres.Repository
	redis         *redis.Repository
	mongodb       *mongodb.Repository
	redsync       *redsync.Repository
	mu            sync.RWMutex
	closed        bool
}

// NewManager creates a new repository manager with all database connections
func NewManager(cfg *config.Config) (*Manager, error) {
	manager := &Manager{}

	// Initialize PostgreSQL Write connection
	if cfg.Database.WPostgres.Host != "" {
		pgWriteCfg := postgres.Config{
			Host:            cfg.Database.WPostgres.Host,
			Port:            cfg.Database.WPostgres.Port,
			User:            cfg.Database.WPostgres.User,
			Password:        cfg.Database.WPostgres.Password,
			Database:        cfg.Database.WPostgres.Name,
			SSLMode:         cfg.Database.WPostgres.SSLMode,
			MaxOpenConns:    cfg.Database.WPostgres.MaxOpenConns,
			MaxIdleConns:    cfg.Database.WPostgres.MaxIdleConns,
			ConnMaxLifetime: parseDuration(cfg.Database.WPostgres.ConnMaxLifetime, 5*time.Minute),
			ConnMaxIdleTime: parseDuration(cfg.Database.WPostgres.ConnMaxIdleTime, 1*time.Minute),
		}

		pgWrite, err := postgres.New(pgWriteCfg)
		if err != nil {
			return nil, fmt.Errorf("failed to initialize postgres write: %w", err)
		}
		manager.postgresWrite = pgWrite
	}

	// Initialize PostgreSQL Read connection
	if cfg.Database.RPostgres.Host != "" {
		pgReadCfg := postgres.Config{
			Host:            cfg.Database.RPostgres.Host,
			Port:            cfg.Database.RPostgres.Port,
			User:            cfg.Database.RPostgres.User,
			Password:        cfg.Database.RPostgres.Password,
			Database:        cfg.Database.RPostgres.Name,
			SSLMode:         cfg.Database.RPostgres.SSLMode,
			MaxOpenConns:    cfg.Database.RPostgres.MaxOpenConns,
			MaxIdleConns:    cfg.Database.RPostgres.MaxIdleConns,
			ConnMaxLifetime: parseDuration(cfg.Database.RPostgres.ConnMaxLifetime, 5*time.Minute),
			ConnMaxIdleTime: parseDuration(cfg.Database.RPostgres.ConnMaxIdleTime, 1*time.Minute),
		}

		pgRead, err := postgres.New(pgReadCfg)
		if err != nil {
			// Cleanup already initialized connections
			_ = manager.Shutdown(context.Background())
			return nil, fmt.Errorf("failed to initialize postgres read: %w", err)
		}
		manager.postgresRead = pgRead
	}

	// Initialize Redis connection
	if cfg.Database.Redis.Host != "" {
		redisCfg := redis.Config{
			Host:         cfg.Database.Redis.Host,
			Port:         cfg.Database.Redis.Port,
			Password:     cfg.Database.Redis.Password,
			DB:           cfg.Database.Redis.DB,
			PoolSize:     cfg.Database.Redis.PoolSize,
			MinIdleConns: cfg.Database.Redis.MinIdleConns,
			DialTimeout:  parseDuration(cfg.Database.Redis.DialTimeout, 5*time.Second),
			ReadTimeout:  parseDuration(cfg.Database.Redis.ReadTimeout, 3*time.Second),
			WriteTimeout: parseDuration(cfg.Database.Redis.WriteTimeout, 3*time.Second),
		}

		redisRepo, err := redis.New(redisCfg)
		if err != nil {
			// Cleanup already initialized connections
			_ = manager.Shutdown(context.Background())
			return nil, fmt.Errorf("failed to initialize redis: %w", err)
		}
		manager.redis = redisRepo

		// Initialize Redsync (distributed locking) if Redis is available
		redsyncCfg := redsync.Config{
			DefaultTTL:        8 * time.Second,
			DefaultRetries:    32,
			DefaultRetryDelay: 500 * time.Millisecond,
		}

		// Get the underlying redis client from our repository
		// We need to access the internal client field
		redsyncRepo, err := redsync.New(redisRepo.GetClient(), redsyncCfg)
		if err != nil {
			// Cleanup already initialized connections
			_ = manager.Shutdown(context.Background())
			return nil, fmt.Errorf("failed to initialize redsync: %w", err)
		}
		manager.redsync = redsyncRepo
	}

	// Initialize MongoDB connection
	if cfg.Database.MongoDB.URI != "" {
		mongoCfg := mongodb.Config{
			URI:            cfg.Database.MongoDB.URI,
			Database:       cfg.Database.MongoDB.Database,
			MaxPoolSize:    uint64(cfg.Database.MongoDB.MaxPoolSize),
			MinPoolSize:    uint64(cfg.Database.MongoDB.MinPoolSize),
			ConnectTimeout: parseDuration(cfg.Database.MongoDB.ConnectTimeout, 10*time.Second),
			SocketTimeout:  parseDuration(cfg.Database.MongoDB.SocketTimeout, 5*time.Second),
		}

		mongoRepo, err := mongodb.New(mongoCfg)
		if err != nil {
			// Cleanup already initialized connections
			_ = manager.Shutdown(context.Background())
			return nil, fmt.Errorf("failed to initialize mongodb: %w", err)
		}
		manager.mongodb = mongoRepo
	}

	return manager, nil
}

// Postgres returns the write PostgreSQL repository
func (m *Manager) Postgres() PostgresRepository {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.postgresWrite
}

// PostgresRead returns the read PostgreSQL repository
func (m *Manager) PostgresRead() PostgresRepository {
	m.mu.RLock()
	defer m.mu.RUnlock()
	if m.postgresRead != nil {
		return m.postgresRead
	}
	// Fallback to write connection if read not configured
	return m.postgresWrite
}

// Redis returns the Redis repository
func (m *Manager) Redis() RedisRepository {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.redis
}

// MongoDB returns the MongoDB repository
func (m *Manager) MongoDB() MongoDBRepository {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.mongodb
}

// Redsync returns the Redsync repository for distributed locking
func (m *Manager) Redsync() RedsyncRepository {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.redsync
}

// Shutdown gracefully closes all database connections
func (m *Manager) Shutdown(ctx context.Context) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.closed {
		return nil
	}

	var errs []error
	shutdownStart := time.Now()

	// Close PostgreSQL Write connection
	if m.postgresWrite != nil {
		if err := m.postgresWrite.Close(); err != nil {
			errs = append(errs, fmt.Errorf("postgres write shutdown error: %w", err))
		}
	}

	// Close PostgreSQL Read connection
	if m.postgresRead != nil {
		if err := m.postgresRead.Close(); err != nil {
			errs = append(errs, fmt.Errorf("postgres read shutdown error: %w", err))
		}
	}

	// Close Redis connection (this will also affect Redsync)
	if m.redis != nil {
		if err := m.redis.Close(); err != nil {
			errs = append(errs, fmt.Errorf("redis shutdown error: %w", err))
		}
	}

	// Note: Redsync doesn't need explicit closing as it uses Redis client
	// The Redis client closure above handles the underlying connection

	// Close MongoDB connection
	if m.mongodb != nil {
		// MongoDB needs context for graceful shutdown
		mongoCtx := ctx
		if mongoCtx == nil {
			mongoCtx = context.Background()
		}

		if err := m.mongodb.Close(mongoCtx); err != nil {
			errs = append(errs, fmt.Errorf("mongodb shutdown error: %w", err))
		}
	}

	m.closed = true

	shutdownDuration := time.Since(shutdownStart)

	if len(errs) > 0 {
		return fmt.Errorf("shutdown completed in %v with errors: %v", shutdownDuration, errs)
	}

	return nil
}

// HealthCheck performs health checks on all configured databases
func (m *Manager) HealthCheck(ctx context.Context) error {
	m.mu.RLock()
	defer m.mu.RUnlock()

	var errs []error

	// Check PostgreSQL Write
	if m.postgresWrite != nil {
		if err := m.postgresWrite.HealthCheck(ctx); err != nil {
			errs = append(errs, err)
		}
	}

	// Check PostgreSQL Read
	if m.postgresRead != nil {
		if err := m.postgresRead.HealthCheck(ctx); err != nil {
			errs = append(errs, err)
		}
	}

	// Check Redis
	if m.redis != nil {
		if err := m.redis.HealthCheck(ctx); err != nil {
			errs = append(errs, err)
		}
	}

	// Check MongoDB
	if m.mongodb != nil {
		if err := m.mongodb.HealthCheck(ctx); err != nil {
			errs = append(errs, err)
		}
	}

	if len(errs) > 0 {
		return fmt.Errorf("health check errors: %v", errs)
	}

	return nil
}

// ============================================================
// Helper Functions
// ============================================================

// parseDuration parses a duration string, returns defaultValue on error
func parseDuration(s string, defaultValue time.Duration) time.Duration {
	if s == "" {
		return defaultValue
	}
	d, err := time.ParseDuration(s)
	if err != nil {
		return defaultValue
	}
	return d
}
