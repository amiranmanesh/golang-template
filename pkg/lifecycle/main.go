package lifecycle

import (
	"context"
	"fmt"
	"sync"
)

// ============================================================
// Logger Interface
// ============================================================

// Logger defines the minimal logging interface for lifecycle events.
// If not provided, logging is silently skipped.
type Logger interface {
	Error(ctx context.Context, err error)
}

// ============================================================
// JobGroup Implementation
// ============================================================

type jobGroup struct {
	ctx    context.Context
	cancel context.CancelFunc
	wg     sync.WaitGroup
	logger Logger
}

// NewJobGroup creates a new job group with optional logger
func NewJobGroup(parent context.Context) JobGroup {
	return NewJobGroupWithLogger(parent, nil)
}

// NewJobGroupWithLogger creates a new job group with a custom logger
func NewJobGroupWithLogger(parent context.Context, logger Logger) JobGroup {
	ctx, cancel := context.WithCancel(parent)
	return &jobGroup{
		ctx:    ctx,
		cancel: cancel,
		logger: logger,
	}
}

func (g *jobGroup) Context() context.Context {
	return g.ctx
}

func (g *jobGroup) Cancel() {
	g.cancel()
}

func (g *jobGroup) Go(name string, fn func(ctx context.Context)) {
	g.wg.Add(1)

	go func() {
		defer g.wg.Done()

		defer func() {
			if r := recover(); r != nil {
				err := fmt.Errorf("panic in job %s: %v", name, r)
				if g.logger != nil {
					g.logger.Error(g.ctx, err)
				}
				// If no logger, panic is silently recovered
			}
		}()

		fn(g.ctx)
	}()
}

func (g *jobGroup) Wait(ctx context.Context) error {
	done := make(chan struct{})

	go func() {
		defer close(done)
		g.wg.Wait()
	}()

	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-done:
		return nil
	}
}
