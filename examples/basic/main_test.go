package basic_test

import (
	"context"
	"testing"

	"github.com/handgemacht-ai/scenarigo"
	"github.com/handgemacht-ai/scenarigo/scenarigotest"
)

var (
	blogType = scenarigo.NewType("blogs")
	postType = scenarigo.NewType("posts")
	userType = scenarigo.NewType("users")

	blog    = blogType.Define("default", scenarigo.Attrs{"name": "My Blog"})
	post    = postType.Define("default", scenarigo.Attrs{"title": "First Post", "blog_id": scenarigo.Dep(blog)})
	user    = userType.Define("default", scenarigo.Attrs{"name": "Alice"})
	ownerBlog = blogType.Define("owned", scenarigo.Attrs{"title": "My Blog", "owner_id": scenarigo.Dep(user)})
)

func TestBlogWithPost(t *testing.T) {
	reg := scenarigotest.NewMemoryRegistry(t,
		blogType.WithMemory(), postType.WithMemory(),
	)

	results := scenarigotest.Run(t, context.Background(), reg, post)

	scenarigotest.AssertCreated(t, results, blog.Ref())
	scenarigotest.AssertCreated(t, results, post.Ref())
	scenarigotest.AssertAttr(t, results, post.Ref(), "blog_id", results.MustAttr(blog.Ref(), "id"))
}

func TestThreeLevelDeps(t *testing.T) {
	commentType := scenarigo.NewType("comments")
	comment := commentType.Define("default", scenarigo.Attrs{
		"body":    "Nice!",
		"post_id": scenarigo.Dep(post),
	})

	reg := scenarigotest.NewMemoryRegistry(t,
		blogType.WithMemory(), postType.WithMemory(), commentType.WithMemory(),
	)

	results := scenarigotest.Run(t, context.Background(), reg, comment)

	scenarigotest.AssertCreated(t, results, blog.Ref())
	scenarigotest.AssertCreated(t, results, post.Ref())
	scenarigotest.AssertCreated(t, results, comment.Ref())
}

func TestDynamicAttrs(t *testing.T) {
	dynUserType := scenarigo.NewType("dyn_users")
	dynUser := dynUserType.Define("default", scenarigo.Attrs{})
	dynUser.SetDynamics(map[string]scenarigo.DynamicValue{
		"name": func(vc scenarigo.ValueContext) any {
			names := []string{"Alice", "Bob", "Carol"}
			return names[vc.SeqIndex%int64(len(names))]
		},
	})

	reg := scenarigotest.NewMemoryRegistry(t, dynUserType.WithMemory())

	r1 := scenarigotest.Run(t, context.Background(), reg, dynUser)
	r2 := scenarigotest.Run(t, context.Background(), reg, dynUser)

	scenarigotest.AssertAttr(t, r1, dynUser.Ref(), "name", "Alice")
	scenarigotest.AssertAttr(t, r2, dynUser.Ref(), "name", "Bob")
}
