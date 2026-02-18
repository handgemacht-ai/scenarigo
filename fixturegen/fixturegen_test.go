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
	fix := fixturegen.Load(t, reg, `{
		"prototypes": {
			"users:default": { "attrs": {"name": "Alice", "role": "viewer"} }
		}
	}`)

	ref := fix.Ref("users:default")
	results := scenarigotest.Run(t, context.Background(), reg, fix.Instance("users:default"))
	scenarigotest.AssertAttr(t, results, ref, "name", "Alice")
	scenarigotest.AssertAttr(t, results, ref, "role", "viewer")
}

func TestLoadWithDepRefs(t *testing.T) {
	reg := scenarigotest.NewMemoryRegistry(t)
	fix := fixturegen.Load(t, reg, `{
		"prototypes": {
			"users:default":  { "attrs": {"name": "Alice"} },
			"blogs:default":  { "attrs": {"title": "My Blog", "owner_id": "$ref:users:default"} }
		}
	}`)

	blog := fix.Instance("blogs:default")
	results := scenarigotest.Run(t, context.Background(), reg, blog)

	userRef := fix.Ref("users:default")
	blogRef := fix.Ref("blogs:default")
	scenarigotest.AssertCreated(t, results, userRef)
	scenarigotest.AssertCreated(t, results, blogRef)

	if results.MustAttr(blogRef, "owner_id") != results.MustAttr(userRef, "id") {
		t.Fatalf("expected blog.owner_id=%v, got %v", results.MustAttr(userRef, "id"), results.MustAttr(blogRef, "owner_id"))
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

	inst := fix.Instance("users:default")
	r1 := scenarigotest.Run(t, context.Background(), reg, inst)
	r2 := scenarigotest.Run(t, context.Background(), reg, inst)

	e1 := r1.MustAttr(ref, "email").(string)
	e2 := r2.MustAttr(ref, "email").(string)
	if e1 == e2 {
		t.Fatalf("expected different emails, both got %s", e1)
	}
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
	fix := fixturegen.LoadFile(t, reg, path)

	ref := fix.Ref("users:default")
	results := scenarigotest.Run(t, context.Background(), reg, fix.Instance("users:default"))
	scenarigotest.AssertAttr(t, results, ref, "name", "FromFile")
}

func TestAddCreateFunc(t *testing.T) {
	reg := scenarigo.NewRegistry()

	fix := fixturegen.Load(t, reg, `{
		"prototypes": {
			"users:default": { "attrs": {"name": "Alice", "tag": "$dynamic"} }
		}
	}`)

	ref := fix.Ref("users:default")
	fix.AddDynamic(ref, "tag", func(vc scenarigo.ValueContext) any {
		return "computed"
	})
	fix.AddCreateFunc("users", func(ctx context.Context, typeName string, attrs scenarigo.Attrs) (scenarigo.Record, error) {
		attrs["id"] = "custom-id"
		return attrs, nil
	})
	fix.Build(t)

	results, err := reg.Run(context.Background(), fix.Instance("users:default"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if results.MustAttr(ref, "id") != "custom-id" {
		t.Fatalf("expected custom-id, got %v", results.MustAttr(ref, "id"))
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
	fix := fixturegen.Load(t, reg, `{
		"prototypes": {
			"users:default": { "attrs": {"name": "Alice"} }
		}
	}`)

	ref := fix.Ref("users:default")
	results := scenarigotest.Run(t, context.Background(), reg, fix.Instance("users:default"))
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
	results := scenarigotest.Run(t, context.Background(), reg, fix.Instance("users:default"))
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
	results := scenarigotest.Run(t, context.Background(), reg, fix.Instance("users:default"))
	scenarigotest.AssertAttr(t, results, ref, "name", "user-0")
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
	results := scenarigotest.Run(t, context.Background(), reg, fix.Instance("users:default"))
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
			"blogs:default":  { "attrs": {"title": "My Blog", "owner_id": "$ref:users:default"} },
			"posts:default":  { "attrs": {"title": "First Post", "blog_id": "$ref:blogs:default"} }
		}
	}`)

	fix.AddDynamic(fix.Ref("users:default"), "email", func(vc scenarigo.ValueContext) any {
		return fmt.Sprintf("user-%d@example.com", vc.SeqIndex)
	})
	fix.Build(t)

	userRef := fix.Ref("users:default")
	blogRef := fix.Ref("blogs:default")
	postRef := fix.Ref("posts:default")

	results := scenarigotest.Run(t, context.Background(), reg,
		fix.Instance("posts:default"),
	)

	scenarigotest.AssertCreated(t, results, userRef)
	scenarigotest.AssertCreated(t, results, blogRef)
	scenarigotest.AssertCreated(t, results, postRef)

	if results.MustAttr(blogRef, "owner_id") != results.MustAttr(userRef, "id") {
		t.Fatal("blog.owner_id should reference user.id")
	}
}
