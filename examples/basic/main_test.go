package basic_test

import (
	"context"
	"testing"

	"github.com/handgemacht-ai/scenarigo"
	"github.com/handgemacht-ai/scenarigo/fixturegen"
	"github.com/handgemacht-ai/scenarigo/scenarigotest"
)

func TestBlogWithPost(t *testing.T) {
	reg := scenarigotest.NewMemoryRegistry(t)

	fix := fixturegen.Load(t, reg, `{
		"prototypes": {
			"blogs:default": { "attrs": {"name": "My Blog"} },
			"posts:default": { "attrs": {"title": "First Post"}, "dep_refs": {"blog_id": "$ref:blogs:default"} }
		}
	}`)

	blogRef := fix.Ref("blogs:default")
	postRef := fix.Ref("posts:default")

	results := scenarigotest.RunRefs(t, context.Background(), reg, postRef)

	// Blog was auto-created as a dependency
	scenarigotest.AssertCreated(t, results, blogRef)
	scenarigotest.AssertCreated(t, results, postRef)

	// post.blog_id == blog.id
	scenarigotest.AssertAttr(t, results, postRef, "blog_id", results[blogRef]["id"])
}

func TestThreeLevelDeps(t *testing.T) {
	reg := scenarigotest.NewMemoryRegistry(t)

	fix := fixturegen.Load(t, reg, `{
		"prototypes": {
			"users:default":    { "attrs": {"name": "Alice"} },
			"blogs:default":    { "attrs": {"title": "My Blog"}, "dep_refs": {"owner_id": "$ref:users:default"} },
			"posts:default":    { "attrs": {"title": "First Post"}, "dep_refs": {"blog_id": "$ref:blogs:default"} },
			"comments:default": { "attrs": {"body": "Nice!"}, "dep_refs": {"post_id": "$ref:posts:default"} }
		}
	}`)

	results := scenarigotest.RunRefs(t, context.Background(), reg, fix.Ref("comments:default"))

	scenarigotest.AssertCreated(t, results, fix.Ref("users:default"))
	scenarigotest.AssertCreated(t, results, fix.Ref("blogs:default"))
	scenarigotest.AssertCreated(t, results, fix.Ref("posts:default"))
	scenarigotest.AssertCreated(t, results, fix.Ref("comments:default"))
}

func TestDynamicAttrs(t *testing.T) {
	reg := scenarigotest.NewMemoryRegistry(t)

	fix := fixturegen.Load(t, reg, `{
		"prototypes": {
			"users:default": { "attrs": {"name": "$dynamic"} }
		}
	}`)

	ref := fix.Ref("users:default")
	fix.AddDynamic(ref, "name", func(vc scenarigo.ValueContext) any {
		names := []string{"Alice", "Bob", "Carol"}
		return names[vc.SeqIndex%int64(len(names))]
	})
	fix.Build(t)

	r1 := scenarigotest.RunRefs(t, context.Background(), reg, ref)
	r2 := scenarigotest.RunRefs(t, context.Background(), reg, ref)

	scenarigotest.AssertAttr(t, r1, ref, "name", "Alice")
	scenarigotest.AssertAttr(t, r2, ref, "name", "Bob")
}
