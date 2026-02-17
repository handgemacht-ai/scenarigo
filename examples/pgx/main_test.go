//go:build integration

package pgx_test

import (
	"context"
	"os"
	"testing"

	"github.com/handgemacht-ai/scenarigo"
	"github.com/handgemacht-ai/scenarigo/scenarigotest"
	"github.com/handgemacht-ai/scenarigo/store/pgxstore"
)

func TestPgxStoreIntegration(t *testing.T) {
	dsn := os.Getenv("PGXSTORE_TEST_DSN")
	if dsn == "" {
		t.Skip("PGXSTORE_TEST_DSN not set")
	}

	ctx := context.Background()
	s, err := pgxstore.NewFromConnString(ctx, dsn)
	if err != nil {
		t.Fatalf("connecting: %v", err)
	}

	reg := scenarigotest.NewMemoryRegistry(t, scenarigo.WithDefaultStore(s))

	userRef := scenarigo.Ref("users", "default")
	scenarigotest.MustRegister(t, reg,
		scenarigo.NewPrototype(userRef, scenarigo.WithAttr("name", "Alice")),
	)

	results := scenarigotest.Run(t, ctx, reg, []scenarigo.PrototypeRef{userRef})
	scenarigotest.AssertCreated(t, results, userRef)
	scenarigotest.AssertAttrNotEmpty(t, results, userRef, "id")
}
