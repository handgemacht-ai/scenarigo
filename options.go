package scenarigo

// Logger is the interface for execution logging.
type Logger interface {
	// Infof logs an informational message.
	Infof(format string, args ...any)
	// Debugf logs a debug message.
	Debugf(format string, args ...any)
	// Errorf logs an error message.
	Errorf(format string, args ...any)
}
