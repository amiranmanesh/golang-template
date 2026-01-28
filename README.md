# Golang Backend Template

<div dir="rtl">

یک قالب آماده برای ساخت برنامه‌های بکند با Go که شامل ابزارهای پرکاربرد و معماری مدولار است.

</div>

A production-ready backend application template for Go with modular architecture and zero-dependency utilities.

## 🎯 Features

- **Zero-Dependency Packages**: All utilities in `pkg/` are completely independent with no internal project dependencies
- **CLI with Cobra**: Full-featured command-line interface for server management, migrations, and more
- **Modular Architecture**: Clean separation between packages, internal code, and application logic
- **Production Ready**: Includes Makefile, .gitignore, and deployment configurations
- **Type-Safe Utilities**: Rate limiting, validation, encryption, and more

## 📦 Package Structure

### Independent Packages (`pkg/`)
All packages in this directory have **ZERO** dependencies on the project. They can be copied to any project.

- **`customerrors/`** - Custom error handling with stack traces, HTTP/gRPC status mapping
- **`encryptionkit/`** - Encryption utilities
- **`errkit/`** - Error wrapping with stack traces (Go 1.13+ compatible)
- **`generator/`** - ID and token generation utilities
- **`geoip/`** - GeoIP lookup functionality
- **`httpkit/`** - HTTP client utilities ⚠️ *Needs refactoring to remove internal deps*
- **`langkit/`** - Persian/Finglish language utilities
- **`launcher/`** - Application launcher ⚠️ *Needs refactoring to remove internal deps*
- **`lifecycle/`** - Goroutine lifecycle management ⚠️ *Needs refactoring to remove internal deps*
- **`logger/`** - Structured logging ⚠️ *Should move to internal/*
- **`numberkit/`** - Number formatting and utilities
- **`ratelimiter/`** - ✅ Rate limiting with Redis (fully independent with interface)
- **`sqlkit/`** - SQL utilities
- **`startupbanner/`** - ✅ Startup banner with interface (fully independent)
- **`stringkit/`** - String manipulation utilities
- **`timekit/`** - Time and date utilities
- **`validationkit/`** - ✅ Input validation (fully independent)

### Project Structure
```
.
├── cmd/                    # CLI commands (Cobra)
│   ├── root.go            # Root command
│   ├── start.go           # Start server command
│   ├── migrate.go         # Database migration commands
│   └── version.go         # Version command
├── config/                # Configuration files
├── internal/              # Internal application code
│   └── repository/        # Database repository layer
│       ├── interfaces.go       # Repository interfaces
│       ├── manager.go          # Repository manager with graceful shutdown
│       └── database/
│           ├── postgres/       # PostgreSQL implementation
│           ├── redis/          # Redis implementation
│           └── mongodb/        # MongoDB implementation
├── migrations/            # Database migrations
├── pkg/                   # Independent, reusable packages
├── src/                   # Application source code
├── static/                # Static assets
├── main.go               # Application entry point
├── Makefile              # Build and development commands
└── .gitignore            # Git ignore rules
```

## 🚀 Quick Start

### Installation

```bash
# Clone the repository
git clone <your-repo-url>
cd golang-template

# Install dependencies
make install

# Or manually
go mod download
go mod tidy
```

### Development

```bash
# Show available commands
make help

# Run the application
make run

# Or with go run
go run main.go start

# Build the application
make build

# Run tests
make test

# Format code
make fmt

# Run linter
make lint
```

## 📋 Available Commands

### Make Commands

```bash
make help          # Show all available commands
make build         # Build the application
make run           # Run the application
make test          # Run tests
make test-coverage # Run tests with coverage report
make fmt           # Format code
make lint          # Run linter
make vet           # Run go vet
make install       # Install dependencies
make clean         # Clean build artifacts
make tools         # Install development tools
```

### CLI Commands

```bash
# Start the server
./template start
./template start --port 8080 --env production

# Database migrations
./template migrate up              # Run all pending migrations
./template migrate down            # Rollback last migration
./template migrate create <name>  # Create new migration
./template migrate status          # Show migration status

# Version info
./template version

# Help
./template --help
```

## 🔧 Configuration

Configuration can be provided via:
- Config file: `--config path/to/config.yaml`
- Environment variables
- Command-line flags

## 🗄️ Database Repository Layer

The template includes a comprehensive repository layer with support for multiple databases and graceful shutdown.

### Supported Databases
- **PostgreSQL** - With read/write separation and connection pooling
- **Redis** - Full feature set (strings, hashes, sets, sorted sets)
- **MongoDB** - With connection pooling and typed collections

### Quick Start

```go
import (
    "template/config"
    "template/internal/repository"
)

// Initialize repository manager
repoManager, err := repository.NewManager(&config.Cfg)
if err != nil {
    log.Fatal(err)
}
defer repoManager.Shutdown(context.Background())

// Use PostgreSQL
pg := repoManager.Postgres()
row := pg.QueryRow(ctx, "SELECT * FROM users WHERE id = $1", userID)

// Use Redis
redis := repoManager.Redis()
err = redis.Set(ctx, "session:"+sessionID, userData, 1*time.Hour)

// Use MongoDB
mongo := repoManager.MongoDB()
collection := mongo.GetCollection("users")

// Use Redsync (Distributed Locking)
redsync := repoManager.Redsync()
lock := redsync.NewLock("my-resource")
if err := lock.Lock(ctx); err == nil {
    defer lock.Unlock(ctx)
    // Do work while holding distributed lock
}
```

### Features
- ✅ Connection pooling for all databases
- ✅ Graceful shutdown with timeout support
- ✅ Health checks
- ✅ Context-aware operations
- ✅ Read/Write separation for PostgreSQL
- ✅ **Distributed locking with Redsync**
- ✅ Thread-safe access
- ✅ Automatic cleanup on errors

📚 **Full Documentation**: See [internal/repository/README.md](internal/repository/README.md)  
🔒 **Redsync Guide**: See [internal/repository/database/redsync/README.md](internal/repository/database/redsync/README.md)

## 📝 Package Usage Examples

### Rate Limiter (pkg/ratelimiter)

```go
// Implement the RedisClient interface with your Redis client
type MyRedisClient struct {
    client *redis.Client
}

func (r *MyRedisClient) Get(ctx context.Context, key string) (string, error) {
    return r.client.Get(ctx, key).Result()
}

// ... implement other methods

// Use the rate limiter
limiter := ratelimiter.NewLoginAttemptLimiter(myRedisClient)
err := limiter.CheckAndIncrementFailedAttempts(
    ctx,
    ratelimiter.LoginAttemptTypeUser,
    "user@example.com",
)
if err != nil {
    if ratelimiter.IsRateLimitError(err) {
        // Handle rate limit exceeded
    }
}
```

### Startup Banner (pkg/startupbanner)

```go
config := &startupbanner.SimpleConfig{
    AppName:     "My App",
    Version:     "1.0.0",
    Environment: "production",
    Port:        "8080",
}
startupbanner.Print(config)
```

### Validation (pkg/validationkit)

```go
// Validate non-empty values
err := validationkit.ValidateNonEmpty("test", 123, []string{"a", "b"})

// Validate email
if !validationkit.ValidateEmail("user@example.com") {
    // Invalid email
}

// Validate mobile (Iran format)
if !validationkit.ValidateMobile("09123456789") {
    // Invalid mobile
}
```

### Custom Errors (pkg/customerrors)

```go
var ErrUserNotFound = &customerrors.CustomError{
    // Define your custom errors
}

err := ErrUserNotFound.New()
// or
err := ErrUserNotFound.Wrap(originalErr)
```

## ⚠️ TODO / Refactoring Needed

The following packages still have internal dependencies and need refactoring:

1. **`pkg/httpkit/`** - Remove dependencies on `logger`, `errkit`, `customerrors`
2. **`pkg/launcher/`** - Remove dependencies on `logger`, `errkit`
3. **`pkg/lifecycle/`** - Remove dependency on `logger`
4. **`pkg/logger/`** - Should be moved to `internal/` or refactored to be independent

These packages should either:
- Be refactored to accept dependencies via interfaces (like `ratelimiter` does)
- Be moved to `internal/` if they're project-specific

## 🛠️ Development Tools

Install recommended development tools:

```bash
make tools
```

This installs:
- `golangci-lint` - Comprehensive linter
- `air` - Live reload for development

## 📄 License

[Your License Here]

## 🤝 Contributing

Contributions are welcome! Please ensure:
- All `pkg/` packages remain independent
- Code is properly formatted (`make fmt`)
- Tests pass (`make test`)
- No linter errors (`make lint`)

---

<div dir="rtl">

## نکات مهم

### قوانین پکیج‌ها
- همه پکیج‌های داخل `pkg/` باید کاملا مستقل باشند
- هیچ وابستگی‌ای به پروژه اصلی نداشته باشند  
- برای وابستگی‌ها از interface استفاده کنید
- خطاهای عمومی را درون خود پکیج تعریف کنید

### استفاده از CLI
برای راه‌اندازی سرور:
```bash
./template start --port 8080
```

برای مدیریت migration:
```bash
./template migrate up
```

</div>
