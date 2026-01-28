# Repository Layer Documentation

## Overview

This repository layer provides a clean interface to interact with multiple databases (PostgreSQL, Redis, MongoDB) with graceful shutdown support and connection pooling.

## Architecture

```
internal/repository/
├── interfaces.go              # Repository interfaces
├── manager.go                 # Repository manager with graceful shutdown
└── database/
    ├── postgres/
    │   └── postgres.go        # PostgreSQL implementation
    ├── redis/
    │   └── redis.go           # Redis implementation
    └── mongodb/
        └── mongodb.go         # MongoDB implementation
```

## Features

- ✅ **Multi-database support**: PostgreSQL, Redis, MongoDB
- ✅ **Connection pooling**: Configurable pool sizes and timeouts
- ✅ **Graceful shutdown**: Proper cleanup of all connections
- ✅ **Health checks**: Built-in health check for all databases
- ✅ **Read/Write separation**: Separate PostgreSQL connections for read and write
- ✅ **Interface-based**: Easy to mock for testing
- ✅ **Context support**: All operations support context for cancellation

## Configuration

Add the following to your `config.local.toml`:

```toml
[database.write_postgres]
host = "localhost"
port = 5432
user = "postgres"
password = "postgres"
name = "template_db"
ssl_mode = "disable"
max_open_conns = 25
max_idle_conns = 5
conn_max_lifetime = "5m"
conn_max_idle_time = "1m"

[database.read_postgres]
host = "localhost"
port = 5432
user = "postgres"
password = "postgres"
name = "template_db"
ssl_mode = "disable"
max_open_conns = 25
max_idle_conns = 5
conn_max_lifetime = "5m"
conn_max_idle_time = "1m"

[database.redis]
host = "localhost"
port = 6379
password = ""
db = 0
pool_size = 10
min_idle_conns = 2
dial_timeout = "5s"
read_timeout = "3s"
write_timeout = "3s"

[database.mongodb]
uri = "mongodb://localhost:27017"
database = "template_db"
max_pool_size = 100
min_pool_size = 10
connect_timeout = "10s"
socket_timeout = "5s"
```

## Usage

### Initialization

```go
package main

import (
    "context"
    "log"
    "os"
    "os/signal"
    "syscall"
    "time"

    "template/app"
    "template/config"
    "template/internal/repository"
)

func main() {
    // Parse configuration
    config.MustParseConfig("./config/config.local.toml", &config.Cfg)

    // Initialize application context
    appCtx := app.InitAppContext()

    // Initialize repository manager
    repoManager, err := repository.NewManager(&config.Cfg)
    if err != nil {
        log.Fatalf("Failed to initialize repository manager: %v", err)
    }

    // Health check
    ctx := context.Background()
    if err := repoManager.HealthCheck(ctx); err != nil {
        log.Printf("Warning: Health check failed: %v", err)
    }

    // Setup graceful shutdown
    sigChan := make(chan os.Signal, 1)
    signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)

    go func() {
        <-sigChan
        log.Println("Shutting down gracefully...")
        
        // Cancel application context
        appCtx.Shutdown()

        // Shutdown repository manager with timeout
        shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
        defer cancel()

        if err := repoManager.Shutdown(shutdownCtx); err != nil {
            log.Printf("Error during shutdown: %v", err)
        }

        os.Exit(0)
    }()

    // Use repositories...
    // Your application code here

    select {}
}
```

### PostgreSQL Usage

```go
// Get write connection
pg := repoManager.Postgres()

// Simple query
ctx := context.Background()
row := pg.QueryRow(ctx, "SELECT id, name FROM users WHERE id = $1", 1)

var id int
var name string
if err := row.Scan(&id, &name); err != nil {
    log.Printf("Query error: %v", err)
}

// Execute query
result, err := pg.Exec(ctx, "UPDATE users SET name = $1 WHERE id = $2", "John", 1)
if err != nil {
    log.Printf("Exec error: %v", err)
}

// Transaction
tx, err := pg.BeginTx(ctx, nil)
if err != nil {
    log.Fatal(err)
}
defer tx.Rollback()

_, err = tx.ExecContext(ctx, "INSERT INTO users (name) VALUES ($1)", "Jane")
if err != nil {
    log.Fatal(err)
}

if err := tx.Commit(); err != nil {
    log.Fatal(err)
}

// Get read connection (for read replicas)
pgRead := repoManager.PostgresRead()
rows, err := pgRead.Query(ctx, "SELECT id, name FROM users LIMIT 10")
if err != nil {
    log.Fatal(err)
}
defer rows.Close()

for rows.Next() {
    var id int
    var name string
    if err := rows.Scan(&id, &name); err != nil {
        log.Printf("Scan error: %v", err)
        continue
    }
    log.Printf("User: %d - %s", id, name)
}
```

### Redis Usage

```go
redis := repoManager.Redis()
ctx := context.Background()

// String operations
err := redis.Set(ctx, "user:1:name", "John Doe", 5*time.Minute)
if err != nil {
    log.Printf("Set error: %v", err)
}

name, err := redis.Get(ctx, "user:1:name")
if err != nil {
    log.Printf("Get error: %v", err)
}

// Hash operations
err = redis.HSet(ctx, "user:1", "name", "John", "age", "30")
if err != nil {
    log.Printf("HSet error: %v", err)
}

userData, err := redis.HGetAll(ctx, "user:1")
if err != nil {
    log.Printf("HGetAll error: %v", err)
}

// Set operations
err = redis.SAdd(ctx, "user:1:tags", "developer", "golang", "backend")
if err != nil {
    log.Printf("SAdd error: %v", err)
}

tags, err := redis.SMembers(ctx, "user:1:tags")
if err != nil {
    log.Printf("SMembers error: %v", err)
}

// Sorted set operations
err = redis.ZAdd(ctx, "leaderboard", 100.0, "user1", 200.0, "user2")
if err != nil {
    log.Printf("ZAdd error: %v", err)
}

top10, err := redis.ZRange(ctx, "leaderboard", 0, 9)
if err != nil {
    log.Printf("ZRange error: %v", err)
}

// Expiration
err = redis.Expire(ctx, "session:123", 1*time.Hour)
if err != nil {
    log.Printf("Expire error: %v", err)
}

ttl, err := redis.TTL(ctx, "session:123")
if err != nil {
    log.Printf("TTL error: %v", err)
}
log.Printf("TTL: %v", ttl)
```

### MongoDB Usage

```go
mongo := repoManager.MongoDB()
ctx := context.Background()

// Get typed database
db := mongo.GetDatabase().(*mongodriver.Database)

// Get typed collection
collection := mongo.GetCollection("users").(*mongodriver.Collection)

// Insert document
doc := bson.M{"name": "John Doe", "age": 30, "email": "john@example.com"}
result, err := collection.InsertOne(ctx, doc)
if err != nil {
    log.Printf("Insert error: %v", err)
}

// Find one
var user bson.M
err = collection.FindOne(ctx, bson.M{"email": "john@example.com"}).Decode(&user)
if err != nil {
    log.Printf("FindOne error: %v", err)
}

// Find many
cursor, err := collection.Find(ctx, bson.M{"age": bson.M{"$gte": 18}})
if err != nil {
    log.Printf("Find error: %v", err)
}
defer cursor.Close(ctx)

var users []bson.M
if err := cursor.All(ctx, &users); err != nil {
    log.Printf("Cursor error: %v", err)
}

// Update
update := bson.M{"$set": bson.M{"age": 31}}
_, err = collection.UpdateOne(ctx, bson.M{"email": "john@example.com"}, update)
if err != nil {
    log.Printf("Update error: %v", err)
}

// Delete
_, err = collection.DeleteOne(ctx, bson.M{"email": "john@example.com"})
if err != nil {
    log.Printf("Delete error: %v", err)
}
```

## Integration with Lifecycle

```go
package main

import (
    "context"
    "log"
    "os"
    "os/signal"
    "syscall"
    "time"

    "template/app"
    "template/config"
    "template/internal/repository"
    "template/pkg/lifecycle"
)

func main() {
    // Parse configuration
    config.MustParseConfig("./config/config.local.toml", &config.Cfg)

    // Initialize application context
    appCtx := app.InitAppContext()

    // Initialize repository manager
    repoManager, err := repository.NewManager(&config.Cfg)
    if err != nil {
        log.Fatalf("Failed to initialize repository manager: %v", err)
    }

    // Create job group for background tasks
    jobGroup := lifecycle.NewJobGroup(appCtx.BaseCtx)

    // Example background job using database
    jobGroup.Go("database-worker", func(ctx context.Context) {
        ticker := time.NewTicker(10 * time.Second)
        defer ticker.Stop()

        for {
            select {
            case <-ctx.Done():
                log.Println("Database worker stopping...")
                return
            case <-ticker.C:
                // Perform periodic database task
                if err := repoManager.HealthCheck(ctx); err != nil {
                    log.Printf("Health check failed: %v", err)
                } else {
                    log.Println("All databases healthy")
                }
            }
        }
    })

    // Setup graceful shutdown
    sigChan := make(chan os.Signal, 1)
    signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)

    <-sigChan
    log.Println("🛑 Shutting down gracefully...")

    // Cancel application context (stops all jobs)
    jobGroup.Cancel()

    // Wait for jobs to finish with timeout
    shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
    defer cancel()

    if err := jobGroup.Wait(shutdownCtx); err != nil {
        log.Printf("⚠️  Jobs shutdown timeout: %v", err)
    }

    // Shutdown repository manager
    if err := repoManager.Shutdown(shutdownCtx); err != nil {
        log.Printf("⚠️  Repository shutdown error: %v", err)
    }

    log.Println("✅ Shutdown complete")
}
```

## Health Check Endpoint

```go
// Example health check handler
func HealthCheckHandler(repoManager repository.RepositoryManager) http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) {
        ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
        defer cancel()

        if err := repoManager.HealthCheck(ctx); err != nil {
            w.WriteHeader(http.StatusServiceUnavailable)
            json.NewEncoder(w).Encode(map[string]string{
                "status": "unhealthy",
                "error":  err.Error(),
            })
            return
        }

        w.WriteHeader(http.StatusOK)
        json.NewEncoder(w).Encode(map[string]string{
            "status": "healthy",
        })
    }
}
```

## Testing

### Mock Repository Example

```go
package mypackage_test

import (
    "context"
    "database/sql"
    "testing"
    "time"

    "template/internal/repository"
)

// Mock PostgreSQL Repository
type MockPostgresRepo struct {
    PingFunc      func(ctx context.Context) error
    QueryRowFunc  func(ctx context.Context, query string, args ...interface{}) *sql.Row
    // ... other methods
}

func (m *MockPostgresRepo) Ping(ctx context.Context) error {
    if m.PingFunc != nil {
        return m.PingFunc(ctx)
    }
    return nil
}

func (m *MockPostgresRepo) QueryRow(ctx context.Context, query string, args ...interface{}) *sql.Row {
    if m.QueryRowFunc != nil {
        return m.QueryRowFunc(ctx, query, args...)
    }
    return nil
}

// ... implement other interface methods

func TestMyFunction(t *testing.T) {
    mockPG := &MockPostgresRepo{
        PingFunc: func(ctx context.Context) error {
            return nil
        },
    }

    // Use mockPG in your tests
    // ...
}
```

## Best Practices

1. **Always use context**: Pass context to all database operations for proper cancellation
2. **Handle errors**: Check and log all database errors
3. **Use transactions**: For multiple related operations in PostgreSQL
4. **Connection pooling**: Configure appropriate pool sizes based on your workload
5. **Graceful shutdown**: Always shutdown repositories properly to avoid connection leaks
6. **Health checks**: Implement periodic health checks in production
7. **Read/Write separation**: Use PostgresRead() for read-heavy operations
8. **Timeouts**: Set appropriate timeouts for all operations
9. **Monitoring**: Monitor connection pool metrics in production

## Troubleshooting

### Connection Issues

```go
// Check if database is reachable
ctx := context.Background()
if err := repoManager.Postgres().Ping(ctx); err != nil {
    log.Printf("PostgreSQL ping failed: %v", err)
}

if err := repoManager.Redis().Ping(ctx); err != nil {
    log.Printf("Redis ping failed: %v", err)
}

if err := repoManager.MongoDB().Ping(ctx); err != nil {
    log.Printf("MongoDB ping failed: %v", err)
}
```

### Pool Exhaustion

If you see "too many connections" errors, increase pool sizes in configuration:

```toml
[database.write_postgres]
max_open_conns = 50  # Increase from default 25
max_idle_conns = 10  # Increase from default 5
```

### Memory Leaks

Always close connections and result sets:

```go
rows, err := pg.Query(ctx, "SELECT * FROM users")
if err != nil {
    log.Fatal(err)
}
defer rows.Close() // Important!

for rows.Next() {
    // Process rows
}
```
