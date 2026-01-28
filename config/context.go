package config

import (
	"context"
	"sync"
)

// ApplicationContext provides a global context for the application lifecycle
type ApplicationContext struct {
	BaseCtx    context.Context
	cancelFunc context.CancelFunc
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
			BaseCtx:    ctx,
			cancelFunc: cancel,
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

// Shutdown gracefully closes all resources
func (a *ApplicationContext) Shutdown() {
	if a.cancelFunc != nil {
		a.cancelFunc()
	}
}
