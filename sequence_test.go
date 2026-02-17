package scenarigo_test

import (
	"sync"
	"testing"

	"github.com/handgemacht-ai/scenarigo"
)

func TestSequenceIncrementing(t *testing.T) {
	s := scenarigo.NewSequences()
	ref := scenarigo.Ref("users", "default")

	for i := int64(0); i < 5; i++ {
		got := s.Next(ref, "email")
		if got != i {
			t.Fatalf("expected %d, got %d", i, got)
		}
	}
}

func TestSequencePerAttrIsolation(t *testing.T) {
	s := scenarigo.NewSequences()
	ref := scenarigo.Ref("users", "default")

	if s.Next(ref, "email") != 0 {
		t.Fatal("expected 0 for email")
	}
	if s.Next(ref, "name") != 0 {
		t.Fatal("expected 0 for name")
	}
	if s.Next(ref, "email") != 1 {
		t.Fatal("expected 1 for email second call")
	}
}

func TestSequenceReset(t *testing.T) {
	s := scenarigo.NewSequences()
	ref := scenarigo.Ref("users", "default")

	s.Next(ref, "email")
	s.Next(ref, "email")
	s.Reset()

	if got := s.Next(ref, "email"); got != 0 {
		t.Fatalf("expected 0 after reset, got %d", got)
	}
}

func TestSequenceConcurrentSafety(t *testing.T) {
	s := scenarigo.NewSequences()
	ref := scenarigo.Ref("users", "default")

	var wg sync.WaitGroup
	n := 100
	wg.Add(n)
	seen := make(map[int64]bool)
	var mu sync.Mutex

	for i := 0; i < n; i++ {
		go func() {
			defer wg.Done()
			val := s.Next(ref, "email")
			mu.Lock()
			seen[val] = true
			mu.Unlock()
		}()
	}
	wg.Wait()

	if len(seen) != n {
		t.Fatalf("expected %d unique values, got %d", n, len(seen))
	}
}
