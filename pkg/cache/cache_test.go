package cache

import (
	"context"
	"testing"
	"time"
)

func TestMemoryStore(t *testing.T) {
	s := NewMemory()
	ctx := context.Background()
	if err := s.Set(ctx, "k", "v", time.Minute); err != nil {
		t.Fatal(err)
	}
	v, ok, err := s.Get(ctx, "k")
	if err != nil || !ok || v.(string) != "v" {
		t.Fatalf("v=%v ok=%v err=%v", v, ok, err)
	}
}

func TestRemember(t *testing.T) {
	s := NewMemory()
	ctx := context.Background()
	calls := 0
	fn := func() (int, error) { calls++; return 42, nil }
	v1, err := Remember(ctx, s, "n", time.Minute, fn)
	if err != nil {
		t.Fatal(err)
	}
	v2, err := Remember(ctx, s, "n", time.Minute, fn)
	if err != nil {
		t.Fatal(err)
	}
	if v1 != 42 || v2 != 42 || calls != 1 {
		t.Fatalf("v1=%d v2=%d calls=%d", v1, v2, calls)
	}
}
