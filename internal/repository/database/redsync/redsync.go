package redsync

import (
	"context"
	"fmt"
	"time"

	"github.com/go-redsync/redsync/v4"
	goredislib "github.com/go-redsync/redsync/v4/redis/goredis/v9"
	"github.com/redis/go-redis/v9"
)

// ============================================================
// Redsync Configuration
// ============================================================

// Lock represents a distributed lock
type Lock interface {
	// Lock acquires the lock (blocking until acquired or context cancelled)
	Lock(ctx context.Context) error

	// TryLock attempts to acquire the lock without blocking
	TryLock(ctx context.Context) (bool, error)

	// Unlock releases the lock
	Unlock(ctx context.Context) error

	// Extend extends the lock TTL
	Extend(ctx context.Context) error

	// Valid checks if the lock is still valid
	Valid(ctx context.Context) (bool, error)
}

// Config holds Redsync configuration
type Config struct {
	// DefaultTTL is the default lock expiry time
	DefaultTTL time.Duration
	// DefaultRetries is the number of retries to acquire a lock
	DefaultRetries int
	// DefaultRetryDelay is the delay between retries
	DefaultRetryDelay time.Duration
}

// ============================================================
// Lock Options
// ============================================================

// LockOption configures lock behavior
type LockOption func(*lockOptions)

type lockOptions struct {
	ttl        time.Duration
	retries    int
	retryDelay time.Duration
}

// WithTTL sets the lock expiry time
func WithTTL(ttl time.Duration) LockOption {
	return func(o *lockOptions) {
		o.ttl = ttl
	}
}

// WithRetries sets the number of retries to acquire a lock
func WithRetries(retries int) LockOption {
	return func(o *lockOptions) {
		o.retries = retries
	}
}

// WithRetryDelay sets the delay between retries
func WithRetryDelay(delay time.Duration) LockOption {
	return func(o *lockOptions) {
		o.retryDelay = delay
	}
}

// ============================================================
// Redsync Repository Implementation
// ============================================================

// Repository implements distributed locking using Redsync
type Repository struct {
	redsync *redsync.Redsync
	config  Config
}

// New creates a new Redsync repository instance
func New(redisClient *redis.Client, cfg Config) (*Repository, error) {
	if redisClient == nil {
		return nil, fmt.Errorf("redis client cannot be nil")
	}

	// Set defaults
	if cfg.DefaultTTL == 0 {
		cfg.DefaultTTL = 8 * time.Second
	}
	if cfg.DefaultRetries == 0 {
		cfg.DefaultRetries = 32
	}
	if cfg.DefaultRetryDelay == 0 {
		cfg.DefaultRetryDelay = 500 * time.Millisecond
	}

	// Create redsync pool
	pool := goredislib.NewPool(redisClient)
	rs := redsync.New(pool)

	return &Repository{
		redsync: rs,
		config:  cfg,
	}, nil
}

// NewLock creates a new distributed lock with the given name
func (r *Repository) NewLock(name string, opts ...interface{}) interface{} {
	options := &lockOptions{
		ttl:        r.config.DefaultTTL,
		retries:    r.config.DefaultRetries,
		retryDelay: r.config.DefaultRetryDelay,
	}

	// Apply custom options
	for _, opt := range opts {
		if lockOpt, ok := opt.(LockOption); ok {
			lockOpt(options)
		}
	}

	// Create redsync mutex
	mutex := r.redsync.NewMutex(
		name,
		redsync.WithExpiry(options.ttl),
		redsync.WithTries(options.retries),
		redsync.WithRetryDelay(options.retryDelay),
	)

	return &distributedLock{
		mutex: mutex,
		name:  name,
	}
}

// ============================================================
// Distributed Lock Implementation
// ============================================================

type distributedLock struct {
	mutex *redsync.Mutex
	name  string
}

// Lock acquires the lock (blocking until acquired or context cancelled)
func (l *distributedLock) Lock(ctx context.Context) error {
	// Use a loop to respect context cancellation
	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return fmt.Errorf("failed to acquire lock %s: %w", l.name, ctx.Err())
		default:
			if err := l.mutex.LockContext(ctx); err != nil {
				// If lock failed but context is still valid, retry
				if ctx.Err() != nil {
					return fmt.Errorf("failed to acquire lock %s: %w", l.name, err)
				}
				// Wait a bit before retry
				select {
				case <-ctx.Done():
					return fmt.Errorf("failed to acquire lock %s: %w", l.name, ctx.Err())
				case <-ticker.C:
					continue
				}
			}
			return nil
		}
	}
}

// TryLock attempts to acquire the lock without blocking
func (l *distributedLock) TryLock(ctx context.Context) (bool, error) {
	err := l.mutex.LockContext(ctx)
	if err != nil {
		if err == redsync.ErrFailed {
			return false, nil
		}
		return false, fmt.Errorf("error trying to acquire lock %s: %w", l.name, err)
	}
	return true, nil
}

// Unlock releases the lock
func (l *distributedLock) Unlock(ctx context.Context) error {
	ok, err := l.mutex.UnlockContext(ctx)
	if err != nil {
		return fmt.Errorf("failed to unlock %s: %w", l.name, err)
	}
	if !ok {
		return fmt.Errorf("lock %s was not held or already expired", l.name)
	}
	return nil
}

// Extend extends the lock TTL
func (l *distributedLock) Extend(ctx context.Context) error {
	ok, err := l.mutex.ExtendContext(ctx)
	if err != nil {
		return fmt.Errorf("failed to extend lock %s: %w", l.name, err)
	}
	if !ok {
		return fmt.Errorf("lock %s could not be extended (may have expired)", l.name)
	}
	return nil
}

// Valid checks if the lock is still valid
func (l *distributedLock) Valid(ctx context.Context) (bool, error) {
	// Try to extend with minimal timeout to check validity
	ok, err := l.mutex.ExtendContext(ctx)
	if err != nil {
		return false, fmt.Errorf("failed to check lock validity %s: %w", l.name, err)
	}
	return ok, nil
}

// ============================================================
// Helper Functions
// ============================================================

// LockResource is a helper function to acquire a lock, execute a function, and release the lock
func (r *Repository) LockResource(ctx context.Context, lockName string, fn func(ctx context.Context) error, opts ...interface{}) error {
	lockInterface := r.NewLock(lockName, opts...)

	// Type assert to Lock interface
	lock, ok := lockInterface.(Lock)
	if !ok {
		return fmt.Errorf("failed to create lock: invalid lock type")
	}

	// Acquire lock
	if err := lock.Lock(ctx); err != nil {
		return fmt.Errorf("failed to acquire lock: %w", err)
	}
	defer func() {
		// Release lock with a timeout context
		unlockCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = lock.Unlock(unlockCtx)
	}()

	// Execute function
	return fn(ctx)
}

// TryLockResource is a helper function to try acquiring a lock, execute a function if successful
func (r *Repository) TryLockResource(ctx context.Context, lockName string, fn func(ctx context.Context) error, opts ...interface{}) (executed bool, err error) {
	lockInterface := r.NewLock(lockName, opts...)

	// Type assert to Lock interface
	lock, ok := lockInterface.(Lock)
	if !ok {
		return false, fmt.Errorf("failed to create lock: invalid lock type")
	}

	// Try to acquire lock
	acquired, err := lock.TryLock(ctx)
	if err != nil {
		return false, fmt.Errorf("error trying to acquire lock: %w", err)
	}
	if !acquired {
		return false, nil
	}

	defer func() {
		// Release lock with a timeout context
		unlockCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = lock.Unlock(unlockCtx)
	}()

	// Execute function
	return true, fn(ctx)
}
