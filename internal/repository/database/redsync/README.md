# Redsync - Distributed Locking

## Overview

Redsync provides distributed locking using Redis, implementing the Redlock algorithm. This is essential for coordinating operations across multiple instances of your application.

## Features

- ✅ **Distributed Locks** - Coordinate operations across multiple servers
- ✅ **Automatic Expiry** - Locks expire automatically to prevent deadlocks
- ✅ **Retry Logic** - Configurable retry attempts for lock acquisition
- ✅ **Lock Extension** - Extend lock TTL for long-running operations
- ✅ **Context Support** - All operations respect context cancellation
- ✅ **Helper Methods** - Convenient wrappers for common patterns

## Usage

### Basic Lock/Unlock

```go
import (
    "context"
    "time"
    "template/internal/repository"
)

// Initialize repository manager
repoManager, err := repository.NewManager(&config.Cfg)
if err != nil {
    log.Fatal(err)
}

// Get redsync repository
redsync := repoManager.Redsync()

// Create a lock
lock := redsync.NewLock("my-resource")

// Acquire the lock
ctx := context.Background()
if err := lock.Lock(ctx); err != nil {
    log.Printf("Failed to acquire lock: %v", err)
    return
}

// Always release the lock
defer func() {
    if err := lock.Unlock(context.Background()); err != nil {
        log.Printf("Failed to release lock: %v", err)
    }
}()

// Do your work while holding the lock
processResource()
```

### Try Lock (Non-Blocking)

```go
// Try to acquire lock without blocking
acquired, err := lock.TryLock(ctx)
if err != nil {
    log.Printf("Error trying to acquire lock: %v", err)
    return
}

if !acquired {
    log.Println("Lock is already held by another process")
    return
}

defer lock.Unlock(context.Background())

// Do your work
processResource()
```

### Lock with Custom Options

```go
import (
    "template/internal/repository/database/redsync"
)

// Create lock with custom TTL and retry settings
lock := redsync.NewLock(
    "my-resource",
    redsync.WithTTL(30*time.Second),        // Lock expires after 30 seconds
    redsync.WithRetries(10),                 // Try 10 times to acquire
    redsync.WithRetryDelay(200*time.Millisecond), // Wait 200ms between retries
)

if err := lock.Lock(ctx); err != nil {
    log.Printf("Failed to acquire lock: %v", err)
    return
}
defer lock.Unlock(context.Background())

// Your critical section
```

### Using LockResource Helper

The easiest way to use distributed locks:

```go
redsync := repoManager.Redsync()

err := redsync.LockResource(ctx, "process-orders", func(ctx context.Context) error {
    // This code runs while holding the lock
    return processOrders(ctx)
})

if err != nil {
    log.Printf("Error: %v", err)
}
```

### Using TryLockResource Helper

For non-blocking operations:

```go
executed, err := redsync.TryLockResource(ctx, "send-email", func(ctx context.Context) error {
    // This code runs only if lock was acquired
    return sendBulkEmails(ctx)
})

if err != nil {
    log.Printf("Error: %v", err)
    return
}

if !executed {
    log.Println("Another process is already sending emails")
}
```

### Extending Lock Duration

For long-running operations:

```go
lock := redsync.NewLock("long-task", redsync.WithTTL(10*time.Second))

if err := lock.Lock(ctx); err != nil {
    return err
}
defer lock.Unlock(context.Background())

// Start a goroutine to extend the lock periodically
done := make(chan bool)
go func() {
    ticker := time.NewTicker(5 * time.Second)
    defer ticker.Stop()
    
    for {
        select {
        case <-done:
            return
        case <-ticker.C:
            if err := lock.Extend(ctx); err != nil {
                log.Printf("Failed to extend lock: %v", err)
                return
            }
        }
    }
}()

// Do long-running work
processLongTask()

// Stop the extension goroutine
close(done)
```

### Check Lock Validity

```go
valid, err := lock.Valid(ctx)
if err != nil {
    log.Printf("Error checking lock: %v", err)
}

if !valid {
    log.Println("Lock has expired or was released")
}
```

## Common Use Cases

### 1. Prevent Duplicate Job Execution

```go
func runScheduledJob(ctx context.Context, redsync repository.RedsyncRepository) error {
    lockName := "scheduled-job:daily-report"
    
    executed, err := redsync.TryLockResource(ctx, lockName, func(ctx context.Context) error {
        log.Println("Generating daily report...")
        return generateDailyReport(ctx)
    }, redsync.WithTTL(5*time.Minute))
    
    if err != nil {
        return fmt.Errorf("job execution failed: %w", err)
    }
    
    if !executed {
        log.Println("Job is already running on another instance")
    }
    
    return nil
}
```

### 2. Distributed Rate Limiting

```go
func processRequest(ctx context.Context, userID string, redsync repository.RedsyncRepository) error {
    lockName := fmt.Sprintf("user-request:%s", userID)
    
    // Only allow one request per user at a time
    lock := redsync.NewLock(lockName, redsync.WithTTL(30*time.Second))
    
    acquired, err := lock.TryLock(ctx)
    if err != nil {
        return err
    }
    
    if !acquired {
        return errors.New("please wait, your previous request is still being processed")
    }
    defer lock.Unlock(context.Background())
    
    // Process the request
    return handleUserRequest(ctx, userID)
}
```

### 3. Database Migration Lock

```go
func runMigration(ctx context.Context, redsync repository.RedsyncRepository) error {
    // Ensure only one instance runs migrations
    return redsync.LockResource(
        ctx,
        "db-migration",
        func(ctx context.Context) error {
            log.Println("Running database migrations...")
            return migrate.Up()
        },
        redsync.WithTTL(10*time.Minute),
        redsync.WithRetries(3),
    )
}
```

### 4. Resource Pool Management

```go
func acquireResource(ctx context.Context, resourceID string, redsync repository.RedsyncRepository) (func(), error) {
    lockName := fmt.Sprintf("resource:%s", resourceID)
    lock := redsync.NewLock(lockName, redsync.WithTTL(1*time.Minute))
    
    if err := lock.Lock(ctx); err != nil {
        return nil, fmt.Errorf("resource is in use: %w", err)
    }
    
    // Return cleanup function
    return func() {
        lock.Unlock(context.Background())
    }, nil
}

// Usage
release, err := acquireResource(ctx, "printer-1", redsync)
if err != nil {
    return err
}
defer release()

// Use the resource
usePrinter()
```

### 5. Leader Election

```go
func electLeader(ctx context.Context, redsync repository.RedsyncRepository) (isLeader bool, err error) {
    lock := redsync.NewLock("cluster-leader", redsync.WithTTL(10*time.Second))
    
    acquired, err := lock.TryLock(ctx)
    if err != nil {
        return false, err
    }
    
    if !acquired {
        return false, nil
    }
    
    // This instance is the leader
    // Keep extending the lock while leader
    go func() {
        ticker := time.NewTicker(5 * time.Second)
        defer ticker.Stop()
        
        for {
            select {
            case <-ctx.Done():
                lock.Unlock(context.Background())
                return
            case <-ticker.C:
                if err := lock.Extend(ctx); err != nil {
                    log.Printf("Lost leadership: %v", err)
                    return
                }
            }
        }
    }()
    
    return true, nil
}
```

## Configuration

Default configuration in `internal/repository/manager.go`:

```go
redsyncCfg := redsync.Config{
    DefaultTTL:        8 * time.Second,      // Lock expires after 8 seconds
    DefaultRetries:    32,                    // Try 32 times to acquire lock
    DefaultRetryDelay: 500 * time.Millisecond, // Wait 500ms between retries
}
```

You can override these defaults per-lock:

```go
lock := redsync.NewLock(
    "my-lock",
    redsync.WithTTL(30*time.Second),
    redsync.WithRetries(10),
    redsync.WithRetryDelay(1*time.Second),
)
```

## Best Practices

### 1. Always Use Defer for Unlock

```go
// ✅ Good
lock.Lock(ctx)
defer lock.Unlock(context.Background())
doWork()

// ❌ Bad - might forget to unlock on error
lock.Lock(ctx)
doWork()
lock.Unlock(context.Background())
```

### 2. Use Appropriate TTL

```go
// For quick operations (< 5 seconds)
redsync.WithTTL(10 * time.Second)

// For medium operations (< 1 minute)
redsync.WithTTL(2 * time.Minute)

// For long operations, extend the lock periodically
redsync.WithTTL(30 * time.Second)
// + lock.Extend() in a goroutine
```

### 3. Handle Lock Acquisition Failures

```go
if err := lock.Lock(ctx); err != nil {
    if errors.Is(err, context.Canceled) {
        return errors.New("operation cancelled")
    }
    return fmt.Errorf("failed to acquire lock, try again later: %w", err)
}
```

### 4. Use TryLock for Non-Critical Operations

```go
// For operations that can be skipped if lock is held
acquired, _ := lock.TryLock(ctx)
if !acquired {
    log.Println("Skipping this run, will try next time")
    return nil
}
defer lock.Unlock(context.Background())
```

### 5. Name Locks Consistently

```go
// ✅ Good - clear, hierarchical naming
"job:daily-report"
"user:123:session"
"resource:printer-1"

// ❌ Bad - unclear naming
"lock1"
"mylock"
"xyz"
```

## Error Handling

```go
lock := redsync.NewLock("my-resource")

// Lock can fail due to:
// - Context cancellation
// - Redis connection errors
// - Lock acquisition timeout
if err := lock.Lock(ctx); err != nil {
    if errors.Is(err, context.DeadlineExceeded) {
        return errors.New("timeout waiting for lock")
    }
    if errors.Is(err, context.Canceled) {
        return errors.New("operation cancelled")
    }
    return fmt.Errorf("failed to acquire lock: %w", err)
}

// Unlock can fail if:
// - Lock already expired
// - Redis connection errors
if err := lock.Unlock(ctx); err != nil {
    log.Printf("Warning: failed to release lock: %v", err)
    // Usually not fatal, lock will expire anyway
}
```

## Testing

### Mocking Redsync Repository

```go
type MockRedsyncRepo struct {
    NewLockFunc         func(name string, opts ...repository.LockOption) repository.Lock
    LockResourceFunc    func(ctx context.Context, lockName string, fn func(ctx context.Context) error, opts ...repository.LockOption) error
    TryLockResourceFunc func(ctx context.Context, lockName string, fn func(ctx context.Context) error, opts ...repository.LockOption) (bool, error)
}

func (m *MockRedsyncRepo) NewLock(name string, opts ...repository.LockOption) repository.Lock {
    if m.NewLockFunc != nil {
        return m.NewLockFunc(name, opts...)
    }
    return &MockLock{}
}

// ... implement other methods

type MockLock struct {
    LockFunc   func(ctx context.Context) error
    UnlockFunc func(ctx context.Context) error
}

func (m *MockLock) Lock(ctx context.Context) error {
    if m.LockFunc != nil {
        return m.LockFunc(ctx)
    }
    return nil
}

// ... implement other methods
```

## Performance Considerations

- Lock acquisition involves Redis roundtrips (typically 1-3ms)
- Failed acquisitions retry multiple times (default: 32 retries)
- Total time for failed acquisition ≈ retries × retryDelay
- Keep lock duration as short as possible
- Use TryLock when blocking is not acceptable

## Troubleshooting

### Lock Not Being Acquired

1. Check Redis connectivity
2. Verify lock name is correct
3. Check if TTL is too short
4. Increase retries if network is slow

### Lock Not Being Released

1. Ensure `defer lock.Unlock()` is used
2. Check for panics in critical section
3. Verify context is not cancelled prematurely

### Deadlocks

- Locks automatically expire (TTL)
- Always use defer for unlock
- Consider using TryLock to avoid blocking

## See Also

- [Repository Layer Documentation](../README.md)
- [Redis Repository](../redis/README.md)
- [Redlock Algorithm](https://redis.io/topics/distlock)
