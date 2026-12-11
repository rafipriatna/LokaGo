package queue

import (
	"context"
	"sync/atomic"
	"testing"
	"time"
)

type testJob struct {
	name string
	n    *atomic.Int32
}

func (j testJob) Name() string                   { return j.name }
func (j testJob) Handle(_ context.Context) error { j.n.Add(1); return nil }

func TestMemoryQueue(t *testing.T) {
	q := NewMemory(2, 10)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	q.Start(ctx)
	var n atomic.Int32
	for i := 0; i < 5; i++ {
		if err := q.Dispatch(ctx, testJob{name: "t", n: &n}); err != nil {
			t.Fatal(err)
		}
	}
	time.Sleep(100 * time.Millisecond)
	q.Stop()
	if got := n.Load(); got != 5 {
		t.Fatalf("got=%d", got)
	}
}
