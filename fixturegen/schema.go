package fixturegen

import (
	"fmt"
	"strings"

	"github.com/handgemacht-ai/scenarigo"
)

// fixtureSchema is the top-level JSON structure.
type fixtureSchema struct {
	Prototypes map[string]prototypeSchema `json:"prototypes"`
}

// prototypeSchema describes a prototype in JSON.
// Attrs may contain:
//   - static values
//   - "$dynamic" placeholder for dynamic values
//   - "$ref:type:name" for dependency references (auto-detected)
type prototypeSchema struct {
	Attrs map[string]any `json:"attrs"`
}

const (
	dynamicPlaceholder = "$dynamic"
	refPrefix          = "$ref:"
)

// parseRef parses a "type:name" key into a PrototypeRef.
func parseRef(key string) (scenarigo.PrototypeRef, error) {
	parts := strings.SplitN(key, ":", 2)
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		return scenarigo.PrototypeRef{}, fmt.Errorf("invalid ref key %q: expected \"type:name\"", key)
	}
	return scenarigo.Ref(parts[0], parts[1]), nil
}
