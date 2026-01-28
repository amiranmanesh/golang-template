# Package Development Guidelines

<div dir="rtl">

## راهنمای توسعه پکیج‌های مستقل

این سند راهنمای کامل برای نوشتن پکیج‌های مستقل در پروژه است.

</div>

## Overview

All packages in the `pkg/` directory **MUST** be completely independent and have **ZERO** dependencies on the project's internal code. This ensures:
- Packages can be copied to any other project
- Easy testing and maintenance
- Clear separation of concerns
- Reusability across projects

## ✅ Rules for `pkg/` Packages

### 1. Zero Internal Dependencies
**DO NOT** import any internal project packages:
```go
// ❌ WRONG - Internal dependency
import "template/internal/database"
import "hubchain/config"
import "myproject/pkg/logger"

// ✅ CORRECT - Only standard library and external packages
import "errors"
import "context"
import "github.com/some/external-package"
```

### 2. Use Interfaces for External Dependencies
If your package needs external functionality (like database, cache, logger), define an interface:

```go
// ✅ CORRECT - Define your own interface
package ratelimiter

// RedisClient defines the minimal operations needed
type RedisClient interface {
    Get(ctx context.Context, key string) (string, error)
    Set(ctx context.Context, key string, value interface{}, expiration time.Duration) error
    Delete(ctx context.Context, keys ...string) error
}

func NewRateLimiter(redis RedisClient) *RateLimiter {
    return &RateLimiter{redis: redis}
}
```

Users can then implement this interface with their preferred Redis client:
```go
// In your application code
type MyRedisAdapter struct {
    client *redis.Client
}

func (r *MyRedisAdapter) Get(ctx context.Context, key string) (string, error) {
    return r.client.Get(ctx, key).Result()
}
// ... implement other methods

limiter := ratelimiter.NewRateLimiter(&MyRedisAdapter{client: redisClient})
```

### 3. Define Errors Within Package
Don't depend on external error packages. Define your own:

```go
// ✅ CORRECT - Define errors in the package
package mypackage

import "errors"

var (
    ErrNotFound      = errors.New("item not found")
    ErrInvalidInput  = errors.New("invalid input")
    ErrUnauthorized  = errors.New("unauthorized")
)

// Custom error types when needed
type ValidationError struct {
    Field   string
    Message string
}

func (e *ValidationError) Error() string {
    return fmt.Sprintf("%s: %s", e.Field, e.Message)
}
```

### 4. Configuration via Structs/Interfaces
Use structs or interfaces for configuration:

```go
// ✅ CORRECT - Accept configuration via interface
package startupbanner

type AppConfig interface {
    GetAppName() string
    GetVersion() string
    GetEnvironment() string
}

func Print(cfg AppConfig) {
    // Use the config
}

// Provide a simple implementation
type SimpleConfig struct {
    AppName     string
    Version     string
    Environment string
}

func (c *SimpleConfig) GetAppName() string { return c.AppName }
```

### 5. Avoid Global State
```go
// ❌ WRONG - Global state
var globalLogger *Logger
var globalDB *Database

func Init() {
    globalLogger = NewLogger()
}

// ✅ CORRECT - Dependency injection
type Service struct {
    logger Logger
    db     Database
}

func NewService(logger Logger, db Database) *Service {
    return &Service{logger: logger, db: db}
}
```

### 6. Package Structure Example

```go
// pkg/ratelimiter/ratelimiter.go
package ratelimiter

import (
    "context"
    "errors"
    "time"
)

// ============================================================
// Interfaces - Define what you need from external dependencies
// ============================================================

type RedisClient interface {
    Get(ctx context.Context, key string) (string, error)
    Set(ctx context.Context, key string, value interface{}, expiration time.Duration) error
}

// ============================================================
// Errors - Define package-specific errors
// ============================================================

var (
    ErrRateLimitExceeded = errors.New("rate limit exceeded")
)

// ============================================================
// Types - Main package types
// ============================================================

type RateLimiter struct {
    redis RedisClient
}

// ============================================================
// Constructor - Accept dependencies
// ============================================================

func NewRateLimiter(redis RedisClient) *RateLimiter {
    return &RateLimiter{redis: redis}
}

// ============================================================
// Public API - Package functionality
// ============================================================

func (r *RateLimiter) Check(ctx context.Context, key string) error {
    // Implementation
    return nil
}
```

## 🔄 Migration Guide

If you have a package with internal dependencies, here's how to fix it:

### Before (❌ Wrong)
```go
package mypackage

import (
    "myproject/pkg/logger"
    "myproject/pkg/customerrors"
    "myproject/internal/database"
)

type Service struct {
    db database.DB
}

func (s *Service) DoSomething() error {
    logger.Info("doing something")
    
    if err := s.db.Query(); err != nil {
        return customerrors.DatabaseError.Wrap(err)
    }
    
    return nil
}
```

### After (✅ Correct)
```go
package mypackage

import (
    "context"
    "errors"
)

// Define your own interface
type Database interface {
    Query(ctx context.Context, sql string) error
}

// Define your own logger interface (optional)
type Logger interface {
    Info(msg string)
    Error(err error)
}

// Define your own errors
var ErrDatabaseQuery = errors.New("database query failed")

type Service struct {
    db     Database
    logger Logger
}

// Accept dependencies via constructor
func NewService(db Database, logger Logger) *Service {
    return &Service{
        db:     db,
        logger: logger,
    }
}

func (s *Service) DoSomething(ctx context.Context) error {
    if s.logger != nil {
        s.logger.Info("doing something")
    }
    
    if err := s.db.Query(ctx, "SELECT ..."); err != nil {
        return fmt.Errorf("%w: %v", ErrDatabaseQuery, err)
    }
    
    return nil
}
```

## 📝 Checklist for New Packages

Before adding a new package to `pkg/`, ensure:

- [ ] No imports from `template/`, `hubchain/`, or any project-specific path
- [ ] All external dependencies are defined as interfaces
- [ ] Errors are defined within the package
- [ ] No global variables (except constants and errors)
- [ ] Configuration is passed via structs/interfaces
- [ ] Package has clear documentation
- [ ] Package can be copy-pasted to another project and work independently

## 📚 Examples of Good Packages

### ✅ ratelimiter
```go
- Defines RedisClient interface
- Has its own error types
- Zero internal dependencies
- Can work with any Redis client
```

### ✅ validationkit
```go
- Pure validation logic
- No external dependencies
- Returns standard errors
- Easy to test
```

### ✅ startupbanner
```go
- Defines AppConfig interface
- No internal dependencies
- Simple and focused
```

## 🚫 Examples of Packages That Need Refactoring

### ⚠️ logger
**Issue**: Too project-specific, should be in `internal/`

**Solution**: 
- Move to `internal/logger/`
- Or refactor to be a generic logger wrapper with interfaces

### ⚠️ httpkit
**Issue**: Depends on logger, customerrors, errkit

**Solution**:
- Define Logger interface
- Define ErrorHandler interface
- Remove customerrors dependency, use standard errors

### ⚠️ launcher
**Issue**: Depends on logger

**Solution**:
- Accept logger via interface
- Or move to `internal/`

## 🎯 Best Practices

1. **Keep it Simple**: Packages should do one thing well
2. **Document Everything**: Add clear godoc comments
3. **Test Independently**: Write tests without project dependencies
4. **Version Carefully**: Breaking changes should be avoided
5. **Examples**: Include example usage in godoc

## 📖 Additional Resources

- [Go Package Best Practices](https://golang.org/doc/effective_go#packages)
- [Interface Design](https://go.dev/doc/effective_go#interfaces)
- [Error Handling](https://go.dev/blog/error-handling-and-go)

---

<div dir="rtl">

## خلاصه به فارسی

### قوانین اصلی:
1. **هیچ وابستگی داخلی نداشته باشید** - فقط کتابخانه استاندارد و پکیج‌های خارجی
2. **از interface استفاده کنید** - برای وابستگی‌های خارجی
3. **خطاها را درون پکیج تعریف کنید** - از errors استاندارد استفاده کنید
4. **از تزریق وابستگی استفاده کنید** - نه متغیرهای سراسری
5. **مستندسازی کامل** - همه چیز را توضیح دهید

### مثال ساده:
```go
// ✅ درست
package mypkg

type Config interface {
    GetValue() string
}

func Process(cfg Config) error {
    // ...
}

// ❌ غلط
import "myproject/internal/config"

func Process() error {
    cfg := config.Load() // وابستگی داخلی!
}
```

</div>
