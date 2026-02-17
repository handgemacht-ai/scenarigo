package scenarios_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/handgemacht-ai/scenarigo"
	"github.com/handgemacht-ai/scenarigo/fixturegen"
	"github.com/handgemacht-ai/scenarigo/scenarigotest"
)

func TestScenarioInheritance(t *testing.T) {
	reg := scenarigotest.NewMemoryRegistry(t)

	fix := fixturegen.Load(t, reg, `{
		"prototypes": {
			"users:default": { "attrs": {"name": "Default User", "role": "viewer"} }
		},
		"scenarios": {
			"base":  { "overrides": {"users:default": {"role": "editor"}} },
			"admin": { "extends": ["base"], "overrides": {"users:default": {"role": "admin", "name": "Admin User"}} }
		}
	}`)

	userRef := fix.Ref("users:default")
	results := scenarigotest.RunScenario(t, context.Background(), reg, fix.Scenario("admin"))

	// Child override wins
	scenarigotest.AssertAttr(t, results, userRef, "role", "admin")
	scenarigotest.AssertAttr(t, results, userRef, "name", "Admin User")
}

func TestMultiParentInheritance(t *testing.T) {
	reg := scenarigotest.NewMemoryRegistry(t)

	fix := fixturegen.Load(t, reg, `{
		"prototypes": {
			"users:default": { "attrs": {"name": "Default", "role": "viewer", "active": true} }
		},
		"scenarios": {
			"inactive":       { "overrides": {"users:default": {"active": false}} },
			"admin":          { "overrides": {"users:default": {"role": "admin"}} },
			"inactive_admin": { "extends": ["inactive", "admin"] }
		}
	}`)

	userRef := fix.Ref("users:default")
	results := scenarigotest.RunScenario(t, context.Background(), reg, fix.Scenario("inactive_admin"))

	// Inherits from both parents
	scenarigotest.AssertAttr(t, results, userRef, "active", false)
	scenarigotest.AssertAttr(t, results, userRef, "role", "admin")
	scenarigotest.AssertAttr(t, results, userRef, "name", "Default")
}

func TestScenarioWithDepsAndDynamics(t *testing.T) {
	reg := scenarigotest.NewMemoryRegistry(t)

	fix := fixturegen.Load(t, reg, `{
		"prototypes": {
			"users:default": { "attrs": {"name": "Alice", "role": "viewer", "email": "$dynamic"} },
			"blogs:default": { "attrs": {"title": "My Blog"}, "dep_refs": {"owner_id": "$ref:users:default"} },
			"posts:default": { "attrs": {"title": "Draft"}, "dep_refs": {"blog_id": "$ref:blogs:default"} }
		},
		"scenarios": {
			"published":  { "overrides": {"posts:default": {"title": "Published Post"}} },
			"admin_blog": {
				"extends": ["published"],
				"overrides": {"users:default": {"role": "admin"}}
			}
		}
	}`)

	fix.AddDynamic(fix.Ref("users:default"), "email", func(vc scenarigo.ValueContext) any {
		return fmt.Sprintf("user-%d@test.com", vc.SeqIndex)
	})
	fix.Build(t)

	results := scenarigotest.RunScenario(t, context.Background(), reg, fix.Scenario("admin_blog"))

	userRef := fix.Ref("users:default")
	blogRef := fix.Ref("blogs:default")
	postRef := fix.Ref("posts:default")

	scenarigotest.AssertAttr(t, results, userRef, "role", "admin")
	scenarigotest.AssertAttr(t, results, postRef, "title", "Published Post")
	scenarigotest.AssertAttr(t, results, blogRef, "owner_id", results[userRef]["id"])
}

func TestCustomCreateFunc(t *testing.T) {
	reg := scenarigo.NewRegistry() // no store needed

	fix := fixturegen.Load(t, reg, `{
		"prototypes": {
			"users:default": { "attrs": {"name": "Alice", "source": "$dynamic"} }
		}
	}`)

	ref := fix.Ref("users:default")
	fix.AddDynamic(ref, "source", func(vc scenarigo.ValueContext) any {
		return "api"
	})
	fix.AddCreateFunc(ref, func(ctx context.Context, typeName string, attrs map[string]any) (map[string]any, error) {
		attrs["id"] = "api-generated-id"
		return attrs, nil
	})
	fix.Build(t)

	results, err := reg.Run(context.Background(), []scenarigo.PrototypeRef{ref})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	scenarigotest.AssertAttr(t, results, ref, "name", "Alice")
	scenarigotest.AssertAttr(t, results, ref, "id", "api-generated-id")
}
