package ratelimiter

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"time"
)

// ============================================================
// Redis Interface
// ============================================================

// RedisClient defines the minimal Redis operations needed for rate limiting.
// Implement this interface with your preferred Redis client.
type RedisClient interface {
	Get(ctx context.Context, key string) (string, error)
	Set(ctx context.Context, key string, value interface{}, expiration time.Duration) error
	Delete(ctx context.Context, keys ...string) error
}

// ============================================================
// Errors
// ============================================================

var (
	// ErrTooManyRequests indicates the account is locked due to too many failed attempts
	ErrTooManyRequests = errors.New("too many failed login attempts")
)

// RateLimitError represents a rate limit error with additional context
type RateLimitError struct {
	Err              error
	RemainingSeconds int
}

func (e *RateLimitError) Error() string {
	return fmt.Sprintf("%s: retry after %d seconds", e.Err.Error(), e.RemainingSeconds)
}

func (e *RateLimitError) Unwrap() error {
	return e.Err
}

// IsRateLimitError checks if an error is a rate limit error
func IsRateLimitError(err error) bool {
	var rateLimitErr *RateLimitError
	return errors.As(err, &rateLimitErr)
}

// ============================================================
// LoginAttemptLimiter
// ============================================================
// Rate limiter for failed login attempts with exponential backoff.
// Tracks failed attempts and locks accounts temporarily after threshold.
//
// Lock duration increases exponentially:
//   - 1-2 attempts: No lock (counter only)
//   - 3 attempts: 1 minute lock
//   - 4 attempts: 5 minutes lock
//   - 5 attempts: 15 minutes lock
//   - 6+ attempts: 60 minutes lock
// ============================================================

type LoginAttemptLimiter struct {
	redis RedisClient
}

type LoginAttemptType string

const (
	LoginAttemptTypeOrganization LoginAttemptType = "org"
	LoginAttemptTypeUser         LoginAttemptType = "user"
	LoginAttemptTypeOTP          LoginAttemptType = "otp"
)

// ------------------------------------------------------------
// Configuration
// ------------------------------------------------------------

// attemptCounterTTL defines how long failed attempts are tracked
// regardless of lock duration.
const attemptCounterTTL = 30 * time.Minute

// lockDurations defines lock duration per attempt count.
var lockDurations = map[int]time.Duration{
	3: 1 * time.Minute,
	4: 5 * time.Minute,
	5: 15 * time.Minute,
	6: 60 * time.Minute,
}

// ------------------------------------------------------------
// Constructor
// ------------------------------------------------------------

// NewLoginAttemptLimiter creates a new LoginAttemptLimiter.
func NewLoginAttemptLimiter(redis RedisClient) *LoginAttemptLimiter {
	return &LoginAttemptLimiter{
		redis: redis,
	}
}

// ------------------------------------------------------------
// Core API
// ------------------------------------------------------------

// CheckAndIncrementFailedAttempts checks if login is allowed and increments failed attempts.
// Returns an error if the account is currently locked.
func (l *LoginAttemptLimiter) CheckAndIncrementFailedAttempts(
	ctx context.Context,
	attemptType LoginAttemptType,
	identifier string,
) error {
	counterKey := l.getAttemptKey(attemptType, identifier)
	lockKey := l.getLockKey(attemptType, identifier)

	// --------------------------------------------------------
	// Check lock state
	// --------------------------------------------------------
	locked, unlockTime, err := l.IsLocked(ctx, attemptType, identifier)
	if err != nil {
		return err
	}

	if locked {
		remainingSeconds := int(time.Until(unlockTime).Seconds())
		if remainingSeconds < 0 {
			remainingSeconds = 0
		}
		return &RateLimitError{
			Err:              ErrTooManyRequests,
			RemainingSeconds: remainingSeconds,
		}
	}

	// --------------------------------------------------------
	// Increment attempt counter (non-fatal on Redis failure)
	// --------------------------------------------------------
	attemptCount := 1

	val, err := l.redis.Get(ctx, counterKey)
	if err == nil && val != "" {
		if parsed, err := strconv.Atoi(val); err == nil {
			attemptCount = parsed + 1
		}
	}

	_ = l.redis.Set(ctx, counterKey, attemptCount, attemptCounterTTL)

	// --------------------------------------------------------
	// Apply lock if threshold reached
	// --------------------------------------------------------
	lockDuration := l.getLockDuration(attemptCount)
	if lockDuration > 0 && attemptCount >= 3 {
		lockUntil := time.Now().Add(lockDuration).Unix()
		_ = l.redis.Set(ctx, lockKey, lockUntil, lockDuration)
	}

	return nil
}

// IsLocked checks whether the account is currently locked.
// Returns isLocked, unlockTime, error.
func (l *LoginAttemptLimiter) IsLocked(
	ctx context.Context,
	attemptType LoginAttemptType,
	identifier string,
) (bool, time.Time, error) {
	lockKey := l.getLockKey(attemptType, identifier)

	val, err := l.redis.Get(ctx, lockKey)
	if err != nil || val == "" {
		return false, time.Time{}, nil
	}

	unixTs, err := strconv.ParseInt(val, 10, 64)
	if err != nil {
		return false, time.Time{}, nil
	}

	unlockTime := time.Unix(unixTs, 0)
	if time.Now().After(unlockTime) {
		return false, time.Time{}, nil
	}

	return true, unlockTime, nil
}

// ResetFailedAttempts clears failed attempt counter and lock state.
// Should be called after a successful login.
func (l *LoginAttemptLimiter) ResetFailedAttempts(
	ctx context.Context,
	attemptType LoginAttemptType,
	identifier string,
) {
	l.redis.Delete(ctx, l.getAttemptKey(attemptType, identifier))
	l.redis.Delete(ctx, l.getLockKey(attemptType, identifier))
}

// GetRemainingAttempts returns remaining attempts before the first lock occurs.
// If the account is already locked, it returns 0.
func (l *LoginAttemptLimiter) GetRemainingAttempts(
	ctx context.Context,
	attemptType LoginAttemptType,
	identifier string,
) int {
	locked, _, _ := l.IsLocked(ctx, attemptType, identifier)
	if locked {
		return 0
	}

	val, err := l.redis.Get(ctx, l.getAttemptKey(attemptType, identifier))
	if err != nil || val == "" {
		return 3
	}

	attemptCount, _ := strconv.Atoi(val)
	remaining := 3 - attemptCount
	if remaining < 0 {
		return 0
	}

	return remaining
}

// ------------------------------------------------------------
// Helpers
// ------------------------------------------------------------

// getLockDuration returns lock duration based on attempt count.
func (l *LoginAttemptLimiter) getLockDuration(attemptCount int) time.Duration {
	if attemptCount < 3 {
		return 0
	}
	if d, ok := lockDurations[attemptCount]; ok {
		return d
	}
	return 60 * time.Minute
}

// getAttemptKey generates Redis key for attempt counter.
func (l *LoginAttemptLimiter) getAttemptKey(
	attemptType LoginAttemptType,
	identifier string,
) string {
	return fmt.Sprintf("login:attempt:%s:%s", attemptType, identifier)
}

// getLockKey generates Redis key for lock timestamp.
func (l *LoginAttemptLimiter) getLockKey(
	attemptType LoginAttemptType,
	identifier string,
) string {
	return fmt.Sprintf("login:lock:%s:%s", attemptType, identifier)
}
