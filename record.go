package scenarigo

import (
	"context"
	"encoding/json"
	"fmt"
	"reflect"
	"strings"
	"unicode"
)

// AttrsTo converts an Attrs map to a typed struct pointer.
// It JSON-marshals the attrs and then unmarshals into *T.
func AttrsTo[T any](attrs Attrs) (*T, error) {
	b, err := json.Marshal(attrs)
	if err != nil {
		return nil, fmt.Errorf("scenarigo: marshal attrs: %w", err)
	}
	var out T
	if err := json.Unmarshal(b, &out); err != nil {
		return nil, fmt.Errorf("scenarigo: unmarshal attrs into %T: %w", out, err)
	}
	return &out, nil
}

// TypedCreate wraps a typed service method into a scenarigo CreateFunc.
// In is the input struct (populated from attrs via AttrsTo), Out is the return type.
func TypedCreate[In, Out any](fn func(context.Context, *In) (*Out, error)) CreateFunc {
	return func(ctx context.Context, typeName string, attrs Attrs) (Record, error) {
		in, err := AttrsTo[In](attrs)
		if err != nil {
			return nil, err
		}
		return fn(ctx, in)
	}
}

// ToAttrs converts a Record to an Attrs map.
//   - map[string]any / Attrs: returned as a shallow copy.
//   - struct or *struct: builds attrs from exported fields using JSON tag names;
//     fields without a JSON tag use the snake_case form of the field name.
//     Unexported fields and fields tagged json:"-" are ignored.
//   - nil: returns nil.
func ToAttrs(record Record) Attrs {
	if record == nil {
		return nil
	}
	if m, ok := record.(map[string]any); ok {
		out := make(Attrs, len(m))
		for k, v := range m {
			out[k] = v
		}
		return out
	}

	v := reflect.ValueOf(record)
	for v.Kind() == reflect.Ptr {
		if v.IsNil() {
			return nil
		}
		v = v.Elem()
	}
	if v.Kind() != reflect.Struct {
		return nil
	}

	return structToAttrs(v)
}

// structToAttrs extracts attrs from a struct value using JSON tag names or snake_case.
func structToAttrs(v reflect.Value) Attrs {
	t := v.Type()
	out := make(Attrs, t.NumField())
	for i := 0; i < t.NumField(); i++ {
		f := t.Field(i)
		if !f.IsExported() {
			continue
		}
		key := fieldKey(f)
		if key == "-" {
			continue
		}
		out[key] = v.Field(i).Interface()
	}
	return out
}

// ResolveField extracts a named field value from a Record.
//
// Resolution order:
//  1. map key lookup (if record is map[string]any)
//  2. IDProvider.GetID() (if field is "id" and record implements IDProvider)
//  3. struct JSON tag match
//  4. struct exported field name match (case-insensitive)
func ResolveField(record Record, field string) (any, bool) {
	if record == nil {
		return nil, false
	}
	// Map path
	if m, ok := record.(map[string]any); ok {
		v, found := m[field]
		return v, found
	}

	// IDProvider shortcut for "id"
	if field == "id" {
		if idp, ok := record.(IDProvider); ok {
			return idp.GetID(), true
		}
	}

	v := reflect.ValueOf(record)
	for v.Kind() == reflect.Ptr {
		if v.IsNil() {
			return nil, false
		}
		v = v.Elem()
	}
	if v.Kind() != reflect.Struct {
		return nil, false
	}

	return resolveStructField(v, field)
}

// resolveStructField looks up a field on a struct value by JSON tag, then by name.
func resolveStructField(v reflect.Value, field string) (any, bool) {
	t := v.Type()
	// Pass 1: JSON tag match
	for i := 0; i < t.NumField(); i++ {
		f := t.Field(i)
		if !f.IsExported() {
			continue
		}
		key := fieldKey(f)
		if key == "-" {
			continue
		}
		if key == field {
			return v.Field(i).Interface(), true
		}
	}
	// Pass 2: case-insensitive field name
	lowerField := strings.ToLower(field)
	for i := 0; i < t.NumField(); i++ {
		f := t.Field(i)
		if !f.IsExported() {
			continue
		}
		if strings.ToLower(f.Name) == lowerField {
			return v.Field(i).Interface(), true
		}
	}
	return nil, false
}

// fieldKey returns the attrs key for a struct field:
// JSON tag name if present, otherwise snake_case of the Go field name.
func fieldKey(f reflect.StructField) string {
	tag := f.Tag.Get("json")
	if tag == "-" {
		return "-"
	}
	if tag != "" {
		name, _, _ := strings.Cut(tag, ",")
		if name != "" {
			return name
		}
	}
	return toSnakeCase(f.Name)
}

// toSnakeCase converts a CamelCase name to snake_case.
func toSnakeCase(s string) string {
	var b strings.Builder
	for i, r := range s {
		if unicode.IsUpper(r) {
			if i > 0 {
				prev := rune(s[i-1])
				if unicode.IsLower(prev) || (i+1 < len(s) && unicode.IsLower(rune(s[i+1]))) {
					b.WriteByte('_')
				}
			}
			b.WriteRune(unicode.ToLower(r))
		} else {
			b.WriteRune(r)
		}
	}
	return b.String()
}

// resolveDepField is the internal helper used by the executor for dependency
// resolution. It returns a descriptive error when the field cannot be found.
func resolveDepField(record Record, depRef PrototypeRef, field, dependentAttr string, ref PrototypeRef) (any, error) {
	if record == nil {
		return nil, fmt.Errorf("%w: %s returned nil record (needed by %s attr %q)",
			ErrDepResolution, depRef, ref, dependentAttr)
	}
	val, found := ResolveField(record, field)
	if !found {
		return nil, fmt.Errorf("%w: %s has no %q field (needed by %s attr %q)",
			ErrDepResolution, depRef, field, ref, dependentAttr)
	}
	return val, nil
}
