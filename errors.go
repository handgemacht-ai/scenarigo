package scenarigo

import "errors"

var (
	// ErrCycleDetected is returned when prototype dependencies form a cycle.
	ErrCycleDetected = errors.New("cycle detected in prototype dependencies")
	// ErrNotFound is returned when a referenced prototype is not registered.
	ErrNotFound = errors.New("prototype not found")
	// ErrDuplicatePrototype is returned when registering a prototype with a ref that already exists.
	ErrDuplicatePrototype = errors.New("duplicate prototype")
	// ErrDepResolution is returned when a dependency reference cannot be resolved.
	ErrDepResolution = errors.New("dependency resolution failed")
	// ErrStoreFailed is returned when a store Create call fails.
	ErrStoreFailed = errors.New("store create failed")
)
