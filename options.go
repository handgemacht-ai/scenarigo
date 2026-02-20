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

// LayerExecutionMode controls how independent refs within a topological layer
// are executed. Serial is the default and is safe for single-transaction use.
type LayerExecutionMode string

const (
	// LayerExecutionSerial executes refs within a layer sequentially.
	// This is the default and is safe for use with a single pgx.Tx.
	LayerExecutionSerial LayerExecutionMode = "serial"
	// LayerExecutionParallel executes refs within a layer concurrently
	// using an errgroup. Use this only when the store is safe for concurrent use.
	LayerExecutionParallel LayerExecutionMode = "parallel"
)
