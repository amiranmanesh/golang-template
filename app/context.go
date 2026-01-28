package app

import (
	"context"
	"log"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"
)

// ApplicationContext provides a global context for the application lifecycle
type ApplicationContext struct {
	BaseCtx         context.Context
	cancelFunc      context.CancelFunc
	shutdownTimeout time.Duration
	mu              sync.RWMutex
	isShuttingDown  bool
}

var (
	instance *ApplicationContext
	once     sync.Once
)

// InitAppContext initializes the singleton ApplicationContext
func InitAppContext() *ApplicationContext {
	once.Do(func() {
		ctx, cancel := context.WithCancel(context.Background())
		instance = &ApplicationContext{
			BaseCtx:         ctx,
			cancelFunc:      cancel,
			shutdownTimeout: 30 * time.Second, // Default shutdown timeout
		}
	})
	return instance
}

// GetAppContext returns the global singleton instance
func GetAppContext() *ApplicationContext {
	if instance == nil {
		instance = InitAppContext()
	}
	return instance
}

// SetShutdownTimeout sets the timeout for graceful shutdown
func (a *ApplicationContext) SetShutdownTimeout(timeout time.Duration) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.shutdownTimeout = timeout
}

// GetShutdownTimeout returns the configured shutdown timeout
func (a *ApplicationContext) GetShutdownTimeout() time.Duration {
	a.mu.RLock()
	defer a.mu.RUnlock()
	return a.shutdownTimeout
}

// IsShuttingDown returns true if shutdown has been initiated
func (a *ApplicationContext) IsShuttingDown() bool {
	a.mu.RLock()
	defer a.mu.RUnlock()
	return a.isShuttingDown
}

// Shutdown gracefully closes all resources
func (a *ApplicationContext) Shutdown() {
	a.mu.Lock()
	if a.isShuttingDown {
		a.mu.Unlock()
		return
	}
	a.isShuttingDown = true
	a.mu.Unlock()

	if a.cancelFunc != nil {
		a.cancelFunc()
	}
}

// WaitForShutdownSignal blocks until an OS signal is received
func (a *ApplicationContext) WaitForShutdownSignal() os.Signal {
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM, syscall.SIGINT, syscall.SIGQUIT)

	sig := <-sigChan
	log.Printf("🛑 Received signal: %v - Starting graceful shutdown...", sig)

	return sig
}

// ShutdownWithTimeout initiates shutdown and waits for completion or timeout
func (a *ApplicationContext) ShutdownWithTimeout(cleanup func(context.Context) error) error {
	a.Shutdown()

	timeout := a.GetShutdownTimeout()
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	if cleanup != nil {
		return cleanup(ctx)
	}

	return nil
}
