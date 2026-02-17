package scenarigo

import "github.com/handgemacht-ai/scenarigo/store"

// Logger is the interface for execution logging.
type Logger interface {
	// Infof logs an informational message.
	Infof(format string, args ...any)
	// Debugf logs a debug message.
	Debugf(format string, args ...any)
	// Errorf logs an error message.
	Errorf(format string, args ...any)
}

// RunOption configures a single Run invocation.
type RunOption func(*runConfig)

type runConfig struct {
	store     store.Store
	logger    Logger
	overrides map[PrototypeRef]map[string]any
}

// WithStore overrides the registry's default store for this run.
func WithStore(s store.Store) RunOption {
	return func(c *runConfig) {
		c.store = s
	}
}

// WithLogger overrides the registry's default logger for this run.
func WithLogger(l Logger) RunOption {
	return func(c *runConfig) {
		c.logger = l
	}
}

// WithOverride sets attribute overrides for a specific prototype in this run.
// Multiple calls for the same ref merge attributes; later calls win per key.
func WithOverride(ref PrototypeRef, attrs map[string]any) RunOption {
	return func(c *runConfig) {
		if c.overrides == nil {
			c.overrides = make(map[PrototypeRef]map[string]any)
		}
		existing, ok := c.overrides[ref]
		if !ok {
			existing = make(map[string]any, len(attrs))
			c.overrides[ref] = existing
		}
		for k, v := range attrs {
			existing[k] = v
		}
	}
}
