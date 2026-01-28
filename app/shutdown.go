package app

import (
	"context"
	"fmt"
	"log"
	"sync"
	"time"
)

// ShutdownCoordinator coordinates graceful shutdown of multiple components
type ShutdownCoordinator struct {
	components []ShutdownComponent
	mu         sync.Mutex
}

// ShutdownComponent represents a component that can be shut down
type ShutdownComponent struct {
	Name     string
	Priority int // Lower priority shuts down first
	Shutdown func(context.Context) error
}

// NewShutdownCoordinator creates a new shutdown coordinator
func NewShutdownCoordinator() *ShutdownCoordinator {
	return &ShutdownCoordinator{
		components: make([]ShutdownComponent, 0),
	}
}

// Register registers a component for shutdown
func (sc *ShutdownCoordinator) Register(name string, priority int, shutdownFn func(context.Context) error) {
	sc.mu.Lock()
	defer sc.mu.Unlock()

	sc.components = append(sc.components, ShutdownComponent{
		Name:     name,
		Priority: priority,
		Shutdown: shutdownFn,
	})
}

// Shutdown executes shutdown for all registered components in priority order
func (sc *ShutdownCoordinator) Shutdown(ctx context.Context) error {
	sc.mu.Lock()
	components := make([]ShutdownComponent, len(sc.components))
	copy(components, sc.components)
	sc.mu.Unlock()

	// Sort by priority (lower numbers first)
	for i := 0; i < len(components); i++ {
		for j := i + 1; j < len(components); j++ {
			if components[i].Priority > components[j].Priority {
				components[i], components[j] = components[j], components[i]
			}
		}
	}

	var errs []error
	for _, comp := range components {
		log.Printf("🔄 Shutting down: %s (priority: %d)", comp.Name, comp.Priority)
		start := time.Now()

		if err := comp.Shutdown(ctx); err != nil {
			log.Printf("❌ Error shutting down %s: %v", comp.Name, err)
			errs = append(errs, fmt.Errorf("%s: %w", comp.Name, err))
		} else {
			duration := time.Since(start)
			log.Printf("✅ Successfully shut down: %s (took %v)", comp.Name, duration)
		}
	}

	if len(errs) > 0 {
		return fmt.Errorf("shutdown errors: %v", errs)
	}

	return nil
}

// ShutdownPriority defines standard shutdown priorities
const (
	// ShutdownPriorityHTTPServer - HTTP server should stop accepting new requests first
	ShutdownPriorityHTTPServer = 10

	// ShutdownPriorityGRPCServer - gRPC server shutdown
	ShutdownPriorityGRPCServer = 15

	// ShutdownPriorityBackgroundJobs - Background jobs should finish before closing connections
	ShutdownPriorityBackgroundJobs = 20

	// ShutdownPriorityCache - Cache can be closed before database
	ShutdownPriorityCache = 30

	// ShutdownPriorityDatabase - Database connections close last
	ShutdownPriorityDatabase = 40

	// ShutdownPriorityLogger - Logger should be last to catch all logs
	ShutdownPriorityLogger = 50
)
