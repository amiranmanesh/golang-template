package repository

// Example file showing how to integrate the repository layer with lifecycle and graceful shutdown
// This is for documentation purposes - copy this pattern to your main.go or service initialization

/*
import (
	"context"
	"fmt"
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

// Example: How to use the repository layer with graceful shutdown
func exampleRepositoryUsage() {
	// 1. Parse configuration
	config.MustParseConfig("./config/config.local.toml", &config.Cfg)

	// 2. Initialize application context
	appCtx := app.InitAppContext()

	// 3. Initialize repository manager
	log.Println("🔧 Initializing database connections...")
	repoManager, err := repository.NewManager(&config.Cfg)
	if err != nil {
		log.Fatalf("❌ Failed to initialize repository manager: %v", err)
	}
	log.Println("✅ Database connections established")

	// 4. Perform initial health check
	ctx := context.Background()
	if err := repoManager.HealthCheck(ctx); err != nil {
		log.Printf("⚠️  Warning: Initial health check failed: %v", err)
	} else {
		log.Println("✅ All databases healthy")
	}

	// 5. Create job group for background tasks
	jobGroup := lifecycle.NewJobGroup(appCtx.BaseCtx)

	// Example background job: Periodic health checks
	jobGroup.Go("health-checker", func(ctx context.Context) {
		ticker := time.NewTicker(30 * time.Second)
		defer ticker.Stop()

		for {
			select {
			case <-ctx.Done():
				log.Println("🛑 Health checker stopping...")
				return
			case <-ticker.C:
				if err := repoManager.HealthCheck(ctx); err != nil {
					log.Printf("⚠️  Health check failed: %v", err)
				} else {
					log.Println("✅ Health check passed")
				}
			}
		}
	})

	// Example background job: Database worker
	jobGroup.Go("database-worker", func(ctx context.Context) {
		ticker := time.NewTicker(10 * time.Second)
		defer ticker.Stop()

		for {
			select {
			case <-ctx.Done():
				log.Println("🛑 Database worker stopping...")
				return
			case <-ticker.C:
				// Example: Use PostgreSQL
				if pg := repoManager.Postgres(); pg != nil {
					row := pg.QueryRow(ctx, "SELECT 1")
					var result int
					if err := row.Scan(&result); err != nil {
						log.Printf("⚠️  Database query failed: %v", err)
					} else {
						log.Printf("📊 Database query successful: %d", result)
					}
				}
			}
		}
	})

	// Example background job: Redis worker
	jobGroup.Go("redis-worker", func(ctx context.Context) {
		ticker := time.NewTicker(15 * time.Second)
		defer ticker.Stop()

		counter := 0
		for {
			select {
			case <-ctx.Done():
				log.Println("🛑 Redis worker stopping...")
				return
			case <-ticker.C:
				// Example: Use Redis
				if redis := repoManager.Redis(); redis != nil {
					key := fmt.Sprintf("example:counter:%d", time.Now().Unix())
					counter++

					// Set value with expiration
					if err := redis.Set(ctx, key, counter, 1*time.Minute); err != nil {
						log.Printf("⚠️  Redis set failed: %v", err)
					} else {
						log.Printf("📝 Redis set successful: %s = %d", key, counter)
					}

					// Get value
					val, err := redis.Get(ctx, key)
					if err != nil {
						log.Printf("⚠️  Redis get failed: %v", err)
					} else {
						log.Printf("📖 Redis get successful: %s = %s", key, val)
					}
				}
			}
		}
	})

	// Example background job: Distributed lock with Redsync
	jobGroup.Go("redsync-worker", func(ctx context.Context) {
		ticker := time.NewTicker(20 * time.Second)
		defer ticker.Stop()

		for {
			select {
			case <-ctx.Done():
				log.Println("🛑 Redsync worker stopping...")
				return
			case <-ticker.C:
				// Example: Use Redsync for distributed locking
				if redsync := repoManager.Redsync(); redsync != nil {
					lockName := "example:critical-section"

					// Method 1: Manual lock/unlock
					lock := redsync.NewLock(lockName)
					if lockTyped, ok := lock.(interface {
						Lock(context.Context) error
						Unlock(context.Context) error
					}); ok {
						if err := lockTyped.Lock(ctx); err != nil {
							log.Printf("⚠️  Failed to acquire lock: %v", err)
							continue
						}
						log.Printf("🔒 Lock acquired: %s", lockName)

						// Simulate critical section work
						time.Sleep(2 * time.Second)

						if err := lockTyped.Unlock(ctx); err != nil {
							log.Printf("⚠️  Failed to release lock: %v", err)
						} else {
							log.Printf("🔓 Lock released: %s", lockName)
						}
					}

					// Method 2: Using LockResource helper (recommended)
					err := redsync.LockResource(ctx, "example:helper-lock", func(ctx context.Context) error {
						log.Println("🔒 Inside locked section (using helper)")
						time.Sleep(1 * time.Second)
						return nil
					})
					if err != nil {
						log.Printf("⚠️  LockResource failed: %v", err)
					} else {
						log.Println("🔓 LockResource completed successfully")
					}

					// Method 3: Using TryLockResource (non-blocking)
					executed, err := redsync.TryLockResource(ctx, "example:try-lock", func(ctx context.Context) error {
						log.Println("🔒 Inside try-locked section")
						return nil
					})
					if err != nil {
						log.Printf("⚠️  TryLockResource error: %v", err)
					} else if !executed {
						log.Println("⏭️  Could not acquire lock, skipping...")
					} else {
						log.Println("🔓 TryLockResource executed successfully")
					}
				}
			}
		}
	})

	// 6. Setup graceful shutdown
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM, syscall.SIGINT)

	log.Println("🚀 Application running... Press Ctrl+C to stop")

	// Wait for shutdown signal
	sig := <-sigChan
	log.Printf("🛑 Received signal: %v - Starting graceful shutdown...", sig)

	// Cancel application context (stops all jobs)
	jobGroup.Cancel()

	// Wait for jobs to finish with timeout
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	log.Println("⏳ Waiting for background jobs to finish...")
	if err := jobGroup.Wait(shutdownCtx); err != nil {
		log.Printf("⚠️  Jobs shutdown timeout: %v", err)
	} else {
		log.Println("✅ All background jobs stopped")
	}

	// Shutdown repository manager
	log.Println("⏳ Closing database connections...")
	if err := repoManager.Shutdown(shutdownCtx); err != nil {
		log.Printf("⚠️  Repository shutdown error: %v", err)
	} else {
		log.Println("✅ All database connections closed")
	}

	// Shutdown application context
	appCtx.Shutdown()

	log.Println("✅ Graceful shutdown complete")
}

// Note: This is an example file showing integration patterns.
// In a real application, this would be in your main.go or service initialization code.
*/
