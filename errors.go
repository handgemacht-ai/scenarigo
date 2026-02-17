package scenarigo

import (
	"errors"
	"fmt"
	"sort"
	"strings"
)

var (
	// ErrCycleDetected is returned when prototype dependencies form a cycle.
	ErrCycleDetected = errors.New("cycle detected in prototype dependencies")
	// ErrNotFound is returned when a referenced prototype is not registered.
	ErrNotFound = errors.New("prototype not found")
	// ErrDuplicatePrototype is returned when registering a prototype with a ref that already exists.
	ErrDuplicatePrototype = errors.New("duplicate prototype")
	// ErrDepResolution is returned when a dependency reference cannot be resolved.
	ErrDepResolution = errors.New("dependency resolution failed")
	// ErrCreateFailed is returned when a CreateFunc call fails.
	ErrCreateFailed = errors.New("create failed")
	// ErrNoCreateFunc is returned when no CreateFunc is registered for a type.
	ErrNoCreateFunc = errors.New("no CreateFunc registered")
)

// MissingCreateFuncError is returned when Run encounters an instance whose type
// has no registered CreateFunc.
type MissingCreateFuncError struct {
	TypeName string
	Ref      PrototypeRef
}

func (e *MissingCreateFuncError) Error() string {
	return fmt.Sprintf("no CreateFunc registered for type %q (needed by prototype %s)\n  hint: register with Type.WithCreate(fn) in NewRegistry", e.TypeName, e.Ref)
}

func (e *MissingCreateFuncError) Unwrap() error { return ErrNoCreateFunc }

// NotFoundError is returned when a prototype reference cannot be found.
type NotFoundError struct {
	Ref        PrototypeRef
	ReferencedBy *PrototypeRef // nil if directly requested
	Attr       string         // non-empty if referenced via a dep attr
	Available  []string       // available prototypes of the same type
}

func (e *NotFoundError) Error() string {
	var sb strings.Builder
	fmt.Fprintf(&sb, "prototype %q not found", e.Ref)
	if e.ReferencedBy != nil {
		sb.WriteString(fmt.Sprintf(" (referenced by %s", *e.ReferencedBy))
		if e.Attr != "" {
			sb.WriteString(fmt.Sprintf(" via attr %q", e.Attr))
		}
		sb.WriteString(")")
	}
	if len(e.Available) > 0 {
		sort.Strings(e.Available)
		fmt.Fprintf(&sb, "\n  available %q prototypes: %s", e.Ref.TypeName, strings.Join(e.Available, ", "))
	}
	if e.ReferencedBy != nil && len(e.Available) == 0 {
		fmt.Fprintf(&sb, "\n  hint: register the %q type with Type.WithCreate(fn) in NewRegistry", e.Ref.TypeName)
	}
	return sb.String()
}

func (e *NotFoundError) Unwrap() error { return ErrNotFound }

// CycleError is returned when prototype dependencies form a cycle.
type CycleError struct {
	Path []PrototypeRef
}

func (e *CycleError) Error() string {
	parts := make([]string, len(e.Path))
	for i, r := range e.Path {
		parts[i] = r.String()
	}
	return fmt.Sprintf("dependency cycle detected: %s", strings.Join(parts, " -> "))
}

func (e *CycleError) Unwrap() error { return ErrCycleDetected }
