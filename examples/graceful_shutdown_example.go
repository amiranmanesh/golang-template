package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"template/app"
	"template/config"
	"template/internal/repository"
	"template/pkg/lifecycle"
)

// This is a complete example showing graceful shutdown with repository layer
func main() {
	// 1. Parse configuration
	log.Println("📋 Loading configuration...")
	config.MustParseConfig("./config/config.local.toml", &config.Cfg)

	// 2. Initialize application context with shutdown timeout
	log.Println("🔧 Initializing application context...")
	appCtx := app.InitAppContext()
	appCtx.SetShutdownTimeout(30 * time.Second)

	// 3. Initialize shutdown coordinator
	shutdownCoordinator := app.NewShutdownCoordinator()

	// 4. Initialize repository manager
	log.Println("🔧 Initializing database connections...")
	repoManager, err := repository.NewManager(&config.Cfg)
	if err != nil {
		log.Fatalf("❌ Failed to initialize repository manager: %v", err)
	}
	log.Println("✅ Database connections established")

	// Register repository for shutdown (priority 40 - databases close before logger)
	shutdownCoordinator.Register("Repository Manager", app.ShutdownPriorityDatabase, func(ctx context.Context) error {
		log.Println("⏳ Closing database connections...")
		if err := repoManager.Shutdown(ctx); err != nil {
			return fmt.Errorf("repository shutdown error: %w", err)
		}
		log.Println("✅ Database connections closed successfully")
		return nil
	})

	// 5. Perform initial health check
	log.Println("🏥 Running initial health check...")
	ctx := context.Background()
	if err := repoManager.HealthCheck(ctx); err != nil {
		log.Printf("⚠️  Warning: Initial health check failed: %v", err)
		log.Println("   Application will continue, but some services may be unavailable")
	} else {
		log.Println("✅ All databases are healthy")
	}

	// 6. Create job group for background tasks
	jobGroup := lifecycle.NewJobGroup(appCtx.BaseCtx)

	// Register job group for shutdown (priority 20 - jobs stop before databases)
	shutdownCoordinator.Register("Background Jobs", app.ShutdownPriorityBackgroundJobs, func(ctx context.Context) error {
		log.Println("⏳ Stopping background jobs...")
		jobGroup.Cancel()

		if err := jobGroup.Wait(ctx); err != nil {
			return fmt.Errorf("jobs shutdown timeout: %w", err)
		}
		log.Println("✅ All background jobs stopped")
		return nil
	})

	// 7. Start background jobs

	// Health check job
	jobGroup.Go("health-checker", func(ctx context.Context) {
		ticker := time.NewTicker(30 * time.Second)
		defer ticker.Stop()

		log.Println("🏥 Health checker started")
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

	// Database worker job
	jobGroup.Go("database-worker", func(ctx context.Context) {
		ticker := time.NewTicker(10 * time.Second)
		defer ticker.Stop()

		log.Println("💼 Database worker started")
		for {
			select {
			case <-ctx.Done():
				log.Println("🛑 Database worker stopping...")
				return
			case <-ticker.C:
				// Example: Use PostgreSQL
				if pg := repoManager.Postgres(); pg != nil {
					row := pg.QueryRow(ctx, "SELECT 1 as test")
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

	// Redis worker job
	jobGroup.Go("redis-worker", func(ctx context.Context) {
		ticker := time.NewTicker(15 * time.Second)
		defer ticker.Stop()

		log.Println("📝 Redis worker started")
		counter := 0
		for {
			select {
			case <-ctx.Done():
				log.Println("🛑 Redis worker stopping...")
				return
			case <-ticker.C:
				if redis := repoManager.Redis(); redis != nil {
					key := fmt.Sprintf("example:counter:%d", time.Now().Unix())
					counter++

					// Set value with expiration
					if err := redis.Set(ctx, key, counter, 1*time.Minute); err != nil {
						log.Printf("⚠️  Redis set failed: %v", err)
					} else {
						log.Printf("📝 Redis set successful: %s = %d", key, counter)
					}
				}
			}
		}
	})

	// Redsync distributed lock job
	jobGroup.Go("redsync-worker", func(ctx context.Context) {
		ticker := time.NewTicker(20 * time.Second)
		defer ticker.Stop()

		log.Println("🔒 Redsync worker started")
		for {
			select {
			case <-ctx.Done():
				log.Println("🛑 Redsync worker stopping...")
				return
			case <-ticker.C:
				if rs := repoManager.Redsync(); rs != nil {
					lockName := "example:distributed-lock"

					// Using LockResource helper (recommended)
					err := rs.LockResource(ctx, lockName, func(ctx context.Context) error {
						log.Printf("🔒 Lock acquired: %s", lockName)
						log.Println("   Performing critical section work...")
						time.Sleep(2 * time.Second)
						log.Printf("🔓 Critical section complete: %s", lockName)
						return nil
					})

					if err != nil {
						log.Printf("⚠️  Lock operation failed: %v", err)
					} else {
						log.Printf("✅ Lock operation completed: %s", lockName)
					}
				}
			}
		}
	})

	// 8. Application is now running
	log.Println("")
	log.Println("╔════════════════════════════════════════════╗")
	log.Println("║  🚀 Application is running successfully!  ║")
	log.Println("║  Press Ctrl+C to initiate shutdown        ║")
	log.Println("╚════════════════════════════════════════════╝")
	log.Println("")

	// 9. Wait for shutdown signal (blocks here until signal received)
	sig := appCtx.WaitForShutdownSignal()
	log.Printf("🛑 Shutdown initiated by signal: %v", sig)

	// 10. Execute coordinated shutdown
	log.Println("")
	log.Println("╔════════════════════════════════════════════╗")
	log.Println("║  🔄 Starting graceful shutdown sequence   ║")
	log.Println("╚════════════════════════════════════════════╝")
	log.Println("")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), appCtx.GetShutdownTimeout())
	defer cancel()

	shutdownStart := time.Now()
	if err := shutdownCoordinator.Shutdown(shutdownCtx); err != nil {
		log.Printf("⚠️  Shutdown completed with errors: %v", err)
	} else {
		shutdownDuration := time.Since(shutdownStart)
		log.Printf("✅ Graceful shutdown complete (took %v)", shutdownDuration)
	}

	// 11. Final cleanup
	appCtx.Shutdown()

	log.Println("")
	log.Println("╔════════════════════════════════════════════╗")
	log.Println("║  👋 Application stopped successfully      ║")
	log.Println("╚════════════════════════════════════════════╝")
}
