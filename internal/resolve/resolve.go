// Package resolve handles dependency attribute resolution for prototypes.
package resolve

import (
	"errors"
	"fmt"
)

// ErrDepNotReady is returned when a dependency reference has not been created yet.
var ErrDepNotReady = errors.New("dependency not ready")

// DepRef describes a dependency between an attribute and a string key into a results map.
type DepRef struct {
	// Attr is the attribute to populate.
	Attr string
	// Key is the key in the results map for the dependency.
	Key string
}

// Attrs resolves dependency references by looking up each DepRef's key in
// results and writing its "id" into a copy of attrs. The original attrs map is
// never mutated.
func Attrs(attrs map[string]any, depRefs []DepRef, results map[string]map[string]any) (map[string]any, error) {
	if len(depRefs) == 0 {
		return attrs, nil
	}

	out := make(map[string]any, len(attrs))
	for k, v := range attrs {
		out[k] = v
	}

	for _, dr := range depRefs {
		record, ok := results[dr.Key]
		if !ok {
			return nil, fmt.Errorf("%w: %s not found in results", ErrDepNotReady, dr.Key)
		}
		id, ok := record["id"]
		if !ok {
			return nil, fmt.Errorf("%w: %s has no id field", ErrDepNotReady, dr.Key)
		}
		out[dr.Attr] = id
	}

	return out, nil
}
