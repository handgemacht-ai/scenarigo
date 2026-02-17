package fixturegen_test

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/handgemacht-ai/scenarigo"
	"github.com/handgemacht-ai/scenarigo/fixturegen"
	"github.com/handgemacht-ai/scenarigo/scenarigotest"
)

func TestLoadInlineJSON(t *testing.T) {
	reg := scenarigotest.NewMemoryRegistry(t)

	_ = fixturegen.Load(t, reg, `{
		"prototypes": {
			"users:default": { "attrs": {"name": "Alice", "role": "viewer"} }
		}
	}`)

	results := scenarigotest.RunRefs(t, context.Background(), reg, scenarigo.Ref("users", "default"))
	scenarigotest.AssertAttr(t, results, scenarigo.Ref("users", "default"), "name", "Alice")
	scenarigotest.AssertAttr(t, results, scenarigo.Ref("users", "default"), "role", "viewer")
}

func TestLoadWithDepRefs(t *testing.T) {
	reg := scenarigotest.NewMemoryRegistry(t)

	_ = fixturegen.Load(t, reg, `{
		"prototypes": {
			"users:default":  { "attrs": {"name": "Alice"} },
			"blogs:default":  { "attrs": {"title": "My Blog"}, "dep_refs": {"owner_id": "$ref:users:default"} }
		}
	}`)

	results := scenarigotest.RunRefs(t, context.Background(), reg, scenarigo.Ref("blogs", "default"))
	scenarigotest.AssertCreated(t, results, scenarigo.Ref("users", "default"))
	scenarigotest.AssertCreated(t, results, scenarigo.Ref("blogs", "default"))

	blogRecord := results[scenarigo.Ref("blogs", "default")]
	userRecord := results[scenarigo.Ref("users", "default")]
	if blogRecord["owner_id"] != userRecord["id"] {
		t.Fatalf("expected blog.owner_id=%v, got %v", userRecord["id"], blogRecord["owner_id"])
	}
}

func TestLoadWithDynamic(t *testing.T) {
	reg := scenarigotest.NewMemoryRegistry(t)

	fix := fixturegen.Load(t, reg, `{
		"prototypes": {
			"users:default": { "attrs": {"name": "Alice", "email": "$dynamic"} }
		}
	}`)

	ref := fix.Ref("users:default")
	fix.AddDynamic(ref, "email", func(vc scenarigo.ValueContext) any {
		return fmt.Sprintf("user-%d@example.com", vc.SeqIndex)
	})
	fix.Build(t)

	r1 := scenarigotest.RunRefs(t, context.Background(), reg, ref)
	r2 := scenarigotest.RunRefs(t, context.Background(), reg, ref)

	e1 := r1[ref]["email"].(string)
	e2 := r2[ref]["email"].(string)
	if e1 == e2 {
		t.Fatalf("expected different emails, both got %s", e1)
	}
}

func TestLoadWithScenarios(t *testing.T) {
	reg := scenarigotest.NewMemoryRegistry(t)

	fix := fixturegen.Load(t, reg, `{
		"prototypes": {
			"users:default": { "attrs": {"name": "Alice", "role": "viewer"} }
		},
		"scenarios": {
			"base":  { "overrides": {"users:default": {"role": "editor"}} },
			"admin": { "extends": ["base"], "overrides": {"users:default": {"role": "admin"}} }
		}
	}`)

	ref := scenarigo.Ref("users", "default")
	results := scenarigotest.RunScenario(t, context.Background(), reg, fix.Scenario("admin"))
	scenarigotest.AssertAttr(t, results, ref, "role", "admin")
}

func TestLoadWithScenarioInheritance(t *testing.T) {
	reg := scenarigotest.NewMemoryRegistry(t)

	fix := fixturegen.Load(t, reg, `{
		"prototypes": {
			"users:default": { "attrs": {"name": "Alice", "role": "viewer", "active": true} }
		},
		"scenarios": {
			"base":  { "overrides": {"users:default": {"active": false}} },
			"admin": { "extends": ["base"], "overrides": {"users:default": {"role": "admin"}} }
		}
	}`)

	ref := scenarigo.Ref("users", "default")

	// admin inherits active=false from base, sets role=admin
	results := scenarigotest.RunScenario(t, context.Background(), reg, fix.Scenario("admin"))
	scenarigotest.AssertAttr(t, results, ref, "role", "admin")
	scenarigotest.AssertAttr(t, results, ref, "active", false)
}

func TestLoadFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "fixtures.json")
	data := `{
		"prototypes": {
			"users:default": { "attrs": {"name": "FromFile"} }
		}
	}`
	if err := os.WriteFile(path, []byte(data), 0644); err != nil {
		t.Fatal(err)
	}

	reg := scenarigotest.NewMemoryRegistry(t)
	_ = fixturegen.LoadFile(t, reg, path)

	ref := scenarigo.Ref("users", "default")
	results := scenarigotest.RunRefs(t, context.Background(), reg, ref)
	scenarigotest.AssertAttr(t, results, ref, "name", "FromFile")
}

func TestAddCreateFunc(t *testing.T) {
	reg := scenarigo.NewRegistry() // no store!

	// Use $dynamic to prevent auto-build so we can call AddCreateFunc
	fix := fixturegen.Load(t, reg, `{
		"prototypes": {
			"users:default": { "attrs": {"name": "Alice", "tag": "$dynamic"} }
		}
	}`)

	ref := fix.Ref("users:default")
	fix.AddDynamic(ref, "tag", func(vc scenarigo.ValueContext) any {
		return "computed"
	})
	fix.AddCreateFunc(ref, func(ctx context.Context, typeName string, attrs map[string]any) (map[string]any, error) {
		attrs["id"] = "custom-id"
		return attrs, nil
	})
	fix.Build(t)

	results, err := reg.Run(context.Background(), []scenarigo.PrototypeRef{ref})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if results[ref]["id"] != "custom-id" {
		t.Fatalf("expected custom-id, got %v", results[ref]["id"])
	}
}

func TestRef(t *testing.T) {
	reg := scenarigotest.NewMemoryRegistry(t)
	fix := fixturegen.Load(t, reg, `{
		"prototypes": {
			"users:default": { "attrs": {"name": "Alice"} }
		}
	}`)

	ref := fix.Ref("users:default")
	expected := scenarigo.Ref("users", "default")
	if ref != expected {
		t.Fatalf("expected %v, got %v", expected, ref)
	}
}

func TestAutoBuildWithoutDynamic(t *testing.T) {
	reg := scenarigotest.NewMemoryRegistry(t)

	// No $dynamic, should auto-build
	fix := fixturegen.Load(t, reg, `{
		"prototypes": {
			"users:default": { "attrs": {"name": "Alice"} }
		}
	}`)

	// Should be able to run immediately without explicit Build
	ref := fix.Ref("users:default")
	results := scenarigotest.RunRefs(t, context.Background(), reg, ref)
	scenarigotest.AssertAttr(t, results, ref, "name", "Alice")
}

func TestBuildIdempotent(t *testing.T) {
	reg := scenarigotest.NewMemoryRegistry(t)

	fix := fixturegen.Load(t, reg, `{
		"prototypes": {
			"users:default": { "attrs": {"name": "Alice", "email": "$dynamic"} }
		}
	}`)

	fix.AddDynamic(fix.Ref("users:default"), "email", func(vc scenarigo.ValueContext) any {
		return "test@example.com"
	})
	fix.Build(t)
	fix.Build(t) // should be no-op
}

func TestParseInlineJSON(t *testing.T) {
	reg := scenarigotest.NewMemoryRegistry(t)

	fix, err := fixturegen.Parse(reg, `{
		"prototypes": {
			"users:default": { "attrs": {"name": "Alice", "role": "viewer"} }
		}
	}`)
	if err != nil {
		t.Fatalf("Parse failed: %v", err)
	}

	ref := fix.Ref("users:default")
	results := scenarigotest.RunRefs(t, context.Background(), reg, ref)
	scenarigotest.AssertAttr(t, results, ref, "name", "Alice")
}

func TestParseInvalidJSON(t *testing.T) {
	reg := scenarigotest.NewMemoryRegistry(t)

	_, err := fixturegen.Parse(reg, `{invalid`)
	if err == nil {
		t.Fatal("expected error for invalid JSON")
	}
}

func TestParseWithDynamicAndBuildAll(t *testing.T) {
	reg := scenarigotest.NewMemoryRegistry(t)

	fix, err := fixturegen.Parse(reg, `{
		"prototypes": {
			"users:default": { "attrs": {"name": "$dynamic"} }
		}
	}`)
	if err != nil {
		t.Fatalf("Parse failed: %v", err)
	}

	fix.AddDynamic(fix.Ref("users:default"), "name", func(vc scenarigo.ValueContext) any {
		return fmt.Sprintf("user-%d", vc.SeqIndex)
	})
	if err := fix.BuildAll(); err != nil {
		t.Fatalf("BuildAll failed: %v", err)
	}

	ref := fix.Ref("users:default")
	results := scenarigotest.RunRefs(t, context.Background(), reg, ref)
	scenarigotest.AssertAttr(t, results, ref, "name", "user-0")
}

func TestParseWithScenarios(t *testing.T) {
	reg := scenarigotest.NewMemoryRegistry(t)

	fix, err := fixturegen.Parse(reg, `{
		"prototypes": {
			"users:default": { "attrs": {"name": "Alice", "role": "viewer"} }
		},
		"scenarios": {
			"admin": { "overrides": {"users:default": {"role": "admin"}} }
		}
	}`)
	if err != nil {
		t.Fatalf("Parse failed: %v", err)
	}

	ref := scenarigo.Ref("users", "default")
	results := scenarigotest.RunScenario(t, context.Background(), reg, fix.Scenario("admin"))
	scenarigotest.AssertAttr(t, results, ref, "role", "admin")
}

func TestParseFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "fixtures.json")
	data := `{
		"prototypes": {
			"users:default": { "attrs": {"name": "FromFile"} }
		}
	}`
	if err := os.WriteFile(path, []byte(data), 0644); err != nil {
		t.Fatal(err)
	}

	reg := scenarigotest.NewMemoryRegistry(t)
	fix, err := fixturegen.ParseFile(reg, path)
	if err != nil {
		t.Fatalf("ParseFile failed: %v", err)
	}

	ref := fix.Ref("users:default")
	results := scenarigotest.RunRefs(t, context.Background(), reg, ref)
	scenarigotest.AssertAttr(t, results, ref, "name", "FromFile")
}

func TestParseFileMissing(t *testing.T) {
	reg := scenarigotest.NewMemoryRegistry(t)
	_, err := fixturegen.ParseFile(reg, "/nonexistent/fixtures.json")
	if err == nil {
		t.Fatal("expected error for missing file")
	}
}

func TestFullExample(t *testing.T) {
	reg := scenarigotest.NewMemoryRegistry(t)

	fix := fixturegen.Load(t, reg, `{
		"prototypes": {
			"users:default":  { "attrs": {"name": "Alice", "role": "viewer", "email": "$dynamic"} },
			"blogs:default":  { "attrs": {"title": "My Blog"}, "dep_refs": {"owner_id": "$ref:users:default"} },
			"posts:default":  { "attrs": {"title": "First Post"}, "dep_refs": {"blog_id": "$ref:blogs:default"} }
		},
		"scenarios": {
			"base":  { "overrides": {"posts:default": {"title": "Public Post"}} },
			"admin": { "extends": ["base"], "overrides": {"users:default": {"role": "admin"}} }
		}
	}`)

	fix.AddDynamic(fix.Ref("users:default"), "email", func(vc scenarigo.ValueContext) any {
		return fmt.Sprintf("user-%d@example.com", vc.SeqIndex)
	})
	fix.Build(t)

	results := scenarigotest.RunScenario(t, context.Background(), reg, fix.Scenario("admin"))

	userRef := scenarigo.Ref("users", "default")
	blogRef := scenarigo.Ref("blogs", "default")
	postRef := scenarigo.Ref("posts", "default")

	scenarigotest.AssertCreated(t, results, userRef)
	scenarigotest.AssertCreated(t, results, blogRef)
	scenarigotest.AssertCreated(t, results, postRef)

	scenarigotest.AssertAttr(t, results, userRef, "role", "admin")
	scenarigotest.AssertAttr(t, results, postRef, "title", "Public Post")

	// blog should reference user
	if results[blogRef]["owner_id"] != results[userRef]["id"] {
		t.Fatal("blog.owner_id should reference user.id")
	}
}
