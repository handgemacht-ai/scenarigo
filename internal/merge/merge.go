// Package merge implements scenario inheritance merging with child-wins semantics.
package merge

import "fmt"

// PrototypeOverride pairs a prototype key with attribute overrides.
type PrototypeOverride struct {
	// TypeName is the prototype's type name.
	TypeName string
	// Name is the prototype's instance name.
	Name string
	// Attrs are the attribute overrides.
	Attrs map[string]any
}

// Key returns a string key for the override.
func (o PrototypeOverride) Key() string {
	return o.TypeName + ":" + o.Name
}

// Attrs merges two attribute maps. Overlay values win on conflict. Neither
// input map is mutated.
func MergeAttrs(base, overlay map[string]any) map[string]any {
	out := make(map[string]any, len(base)+len(overlay))
	for k, v := range base {
		out[k] = v
	}
	for k, v := range overlay {
		out[k] = v
	}
	return out
}

// Overrides merges two slices of PrototypeOverride. Parent overrides not in
// child survive; shared refs merge with child-wins per attribute; child-only
// are appended.
func MergeOverrides(parent, child []PrototypeOverride) []PrototypeOverride {
	childMap := make(map[string]PrototypeOverride, len(child))
	for _, o := range child {
		childMap[o.Key()] = o
	}

	parentMap := make(map[string]PrototypeOverride, len(parent))
	for _, o := range parent {
		parentMap[o.Key()] = o
	}

	var result []PrototypeOverride

	// Process parent overrides: merge with child if shared, keep as-is otherwise
	seen := make(map[string]bool)
	for _, po := range parent {
		key := po.Key()
		seen[key] = true
		if co, ok := childMap[key]; ok {
			// Merge: child wins
			result = append(result, PrototypeOverride{
				TypeName: po.TypeName,
				Name:     po.Name,
				Attrs:    MergeAttrs(po.Attrs, co.Attrs),
			})
		} else {
			result = append(result, po)
		}
	}

	// Append child-only overrides
	for _, co := range child {
		if !seen[co.Key()] {
			result = append(result, co)
		}
	}

	return result
}

// ResolveInheritance resolves a scenario's inheritance chain using DFS.
// It returns the fully merged overrides with child-wins semantics.
// visited is used to detect circular inheritance.
type Scenario struct {
	Name      string
	Parents   []*Scenario
	Overrides []PrototypeOverride
}

// ResolveInheritance resolves inheritance for a scenario. Returns an error
// if circular inheritance is detected.
func ResolveInheritance(s *Scenario, visited map[*Scenario]bool) ([]PrototypeOverride, error) {
	if visited[s] {
		return nil, fmt.Errorf("circular scenario inheritance detected: %s", s.Name)
	}
	visited[s] = true
	defer func() { delete(visited, s) }()

	if len(s.Parents) == 0 {
		return s.Overrides, nil
	}

	// First, merge all parents left-to-right. Right parent wins over left.
	var merged []PrototypeOverride
	for _, parent := range s.Parents {
		resolved, err := ResolveInheritance(parent, visited)
		if err != nil {
			return nil, err
		}
		// Each successive parent's values win over previous parents
		merged = MergeOverrides(merged, resolved)
	}

	// Then apply child's own overrides on top (child always wins)
	return MergeOverrides(merged, s.Overrides), nil
}
