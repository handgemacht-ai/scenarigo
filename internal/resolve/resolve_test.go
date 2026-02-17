package resolve_test

import (
	"errors"
	"testing"

	"github.com/handgemacht-ai/scenarigo/internal/resolve"
)

func TestAttrsNoDepRefs(t *testing.T) {
	attrs := map[string]any{"name": "Alice"}
	result, err := resolve.Attrs(attrs, nil, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result["name"] != "Alice" {
		t.Fatalf("expected Alice, got %v", result["name"])
	}
}

func TestAttrsSingleDep(t *testing.T) {
	attrs := map[string]any{"title": "Post 1"}
	deps := []resolve.DepRef{{Attr: "blog_id", Key: "blogs:default"}}
	results := map[string]map[string]any{
		"blogs:default": {"id": "blog-123", "name": "My Blog"},
	}

	out, err := resolve.Attrs(attrs, deps, results)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if out["blog_id"] != "blog-123" {
		t.Fatalf("expected blog-123, got %v", out["blog_id"])
	}
	if out["title"] != "Post 1" {
		t.Fatalf("expected Post 1, got %v", out["title"])
	}
}

func TestAttrsMissingDep(t *testing.T) {
	deps := []resolve.DepRef{{Attr: "blog_id", Key: "blogs:default"}}

	_, err := resolve.Attrs(map[string]any{}, deps, map[string]map[string]any{})
	if err == nil {
		t.Fatal("expected error for missing dep")
	}
	if !errors.Is(err, resolve.ErrDepNotReady) {
		t.Fatalf("expected ErrDepNotReady, got %v", err)
	}
}

func TestAttrsOriginalNotMutated(t *testing.T) {
	original := map[string]any{"title": "Post 1"}
	deps := []resolve.DepRef{{Attr: "blog_id", Key: "blogs:default"}}
	results := map[string]map[string]any{
		"blogs:default": {"id": "blog-123"},
	}

	out, err := resolve.Attrs(original, deps, results)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if out["blog_id"] != "blog-123" {
		t.Fatal("expected blog_id in output")
	}
	if _, ok := original["blog_id"]; ok {
		t.Fatal("original map was mutated")
	}
}
