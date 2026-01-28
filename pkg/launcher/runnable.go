package launcher

import "context"

// Runnable defines the lifecycle of a runnable component (e.g. server, consumer, scheduler, etc.)
type Runnable interface {
	// Run starts the component and blocks until it stops or an error occurs.
	Run() error

	// Shutdown gracefully stops the component and cleans up its resources.
	Shutdown(ctx context.Context) error
}
