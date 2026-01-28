package launcher

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"
)

// ============================================================
// Logger Interface
// ============================================================

// Logger defines the minimal logging interface needed by the launcher.
// Implement this interface to provide logging capabilities.
type Logger interface {
	Info(ctx context.Context, msg string, args ...interface{})
	Warn(ctx context.Context, msg string, args ...interface{})
	Error(ctx context.Context, err error)
}

// noopLogger is a default logger that does nothing
type noopLogger struct{}

func (n *noopLogger) Info(ctx context.Context, msg string, args ...interface{}) {}
func (n *noopLogger) Warn(ctx context.Context, msg string, args ...interface{}) {}
func (n *noopLogger) Error(ctx context.Context, err error)                      {}

// ============================================================
// Launcher Options
// ============================================================

// Options configures the launcher behavior
type Options struct {
	Logger          Logger
	ShutdownTimeout time.Duration
}

// DefaultOptions returns default launcher options
func DefaultOptions() Options {
	return Options{
		Logger:          &noopLogger{},
		ShutdownTimeout: 10 * time.Second,
	}
}

// ============================================================
// Start Function
// ============================================================

// Start initializes and runs all Runnable components concurrently.
// It blocks until a shutdown signal is received, then gracefully stops all components in reverse order.
func Start(ctx context.Context, components ...Runnable) {
	StartWithOptions(ctx, DefaultOptions(), components...)
}

// StartWithOptions starts the launcher with custom options
func StartWithOptions(ctx context.Context, opts Options, components ...Runnable) {
	logger := opts.Logger
	if logger == nil {
		logger = &noopLogger{}
	}

	defer logger.Info(ctx, "✅ Graceful shutdown completed.")

	if len(components) == 0 {
		logger.Warn(ctx, "No components provided to launcher.")
		return
	}

	var wg sync.WaitGroup
	stopOnce := sync.Once{}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// 🧩 Run all components concurrently
	for _, comp := range components {
		wg.Add(1)
		go func(c Runnable) {
			defer wg.Done()
			if err := c.Run(); err != nil {
				logger.Error(ctx, fmt.Errorf("component run error: %w", err))
				stopOnce.Do(func() { cancel() })
			}
		}(comp)
	}

	// 🛑 Capture system signals (SIGINT, SIGTERM)
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM, syscall.SIGHUP)

	select {
	case <-sigChan:
		logger.Info(ctx, "🧨 Shutdown signal received.")
	case <-ctx.Done():
		logger.Warn(ctx, "⚠️  Context canceled, shutting down.")
	}

	// Gracefully stop components in reverse order
	for i := len(components) - 1; i >= 0; i-- {
		comp := components[i]

		shutdownCtx, cancel := context.WithTimeout(context.Background(), opts.ShutdownTimeout)
		logger.Info(ctx, "⬇️ Shutting down component: %d", i+1)

		if err := comp.Shutdown(shutdownCtx); err != nil {
			logger.Warn(ctx, "Component #%d shutdown error: %v", i+1, err)
		}
		cancel()
	}

	wg.Wait()
}
