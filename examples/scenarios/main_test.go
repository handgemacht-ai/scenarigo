package scenarios_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/handgemacht-ai/scenarigo"
	"github.com/handgemacht-ai/scenarigo/scenarigotest"
)

var (
	userType = scenarigo.NewType("users")
	blogType = scenarigo.NewType("blogs")
	postType = scenarigo.NewType("posts")

	defaultUser = userType.Define("default", scenarigo.Attrs{
		"name": "Default User",
		"role": "viewer",
	})
	defaultBlog = blogType.Define("default", scenarigo.Attrs{
		"title":    "My Blog",
		"owner_id": scenarigo.Dep(defaultUser),
	})
	defaultPost = postType.Define("default", scenarigo.Attrs{
		"title":   "Draft",
		"blog_id": scenarigo.Dep(defaultBlog),
	})
)

func TestOverrideRole(t *testing.T) {
	reg := scenarigotest.NewMemoryRegistry(t,
		userType.WithMemory(), blogType.WithMemory(), postType.WithMemory(),
	)

	results := scenarigotest.Run(t, context.Background(), reg,
		defaultUser.With("role", "admin"),
	)
	scenarigotest.AssertAttr(t, results, defaultUser.Ref(), "role", "admin")
	scenarigotest.AssertAttr(t, results, defaultUser.Ref(), "name", "Default User")
}

func TestDepsWithOverrides(t *testing.T) {
	reg := scenarigotest.NewMemoryRegistry(t,
		userType.WithMemory(), blogType.WithMemory(), postType.WithMemory(),
	)

	results := scenarigotest.Run(t, context.Background(), reg,
		defaultUser.With("role", "admin"),
		defaultPost.With("title", "Published Post"),
	)

	scenarigotest.AssertAttr(t, results, defaultUser.Ref(), "role", "admin")
	scenarigotest.AssertAttr(t, results, defaultPost.Ref(), "title", "Published Post")
	scenarigotest.AssertAttr(t, results, defaultBlog.Ref(), "owner_id", results.MustAttr(defaultUser.Ref(), "id"))
}

func TestCustomCreateFunc(t *testing.T) {
	customUserType := scenarigo.NewType("custom_users")
	customUser := customUserType.Define("default", scenarigo.Attrs{"name": "Alice"})
	customUser.SetDynamics(map[string]scenarigo.DynamicValue{
		"source": func(vc scenarigo.ValueContext) any { return "api" },
	})

	reg := scenarigo.NewRegistry(
		customUserType.WithCreate(func(ctx context.Context, typeName string, attrs scenarigo.Attrs) (scenarigo.Record, error) {
			attrs["id"] = "api-generated-id"
			return attrs, nil
		}),
	)

	results, err := reg.Run(context.Background(), customUser)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	scenarigotest.AssertAttr(t, results, customUser.Ref(), "name", "Alice")
	scenarigotest.AssertAttr(t, results, customUser.Ref(), "id", "api-generated-id")
}

func TestDynamicEmail(t *testing.T) {
	dynUserType := scenarigo.NewType("dyn_users")
	dynUser := dynUserType.Define("default", scenarigo.Attrs{"name": "Alice"})
	dynUser.SetDynamics(map[string]scenarigo.DynamicValue{
		"email": func(vc scenarigo.ValueContext) any {
			return fmt.Sprintf("user-%d@test.com", vc.SeqIndex)
		},
	})

	reg := scenarigotest.NewMemoryRegistry(t, dynUserType.WithMemory())
	r1 := scenarigotest.Run(t, context.Background(), reg, dynUser)
	r2 := scenarigotest.Run(t, context.Background(), reg, dynUser)

	e1 := r1.MustAttr(dynUser.Ref(), "email").(string)
	e2 := r2.MustAttr(dynUser.Ref(), "email").(string)
	if e1 == e2 {
		t.Fatalf("expected different emails, both got %s", e1)
	}
}
