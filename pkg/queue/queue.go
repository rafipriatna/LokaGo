package queue

import (
	"context"
	"fmt"
	"sync"
	"time"
)

// Job is a background job.
type Job interface {
	Name() string
	Handle(ctx context.Context) error
}

// Queue dispatches jobs.
type Queue interface {
	Dispatch(ctx context.Context, job Job) error
}

// MemoryQueue is an in-memory queue with a worker loop.
type MemoryQueue struct {
	mu      sync.Mutex
	jobs    chan Job
	workers int
	wg      sync.WaitGroup
	cancel  context.CancelFunc
}

func NewMemory(workers int, size int) *MemoryQueue {
	if workers <= 0 {
		workers = 1
	}
	if size <= 0 {
		size = 100
	}
	return &MemoryQueue{jobs: make(chan Job, size), workers: workers}
}

func (q *MemoryQueue) Dispatch(_ context.Context, job Job) error {
	select {
	case q.jobs <- job:
		return nil
	default:
		return fmt.Errorf("queue: queue is full")
	}
}

func (q *MemoryQueue) Start(ctx context.Context) {
	ctx, cancel := context.WithCancel(ctx)
	q.mu.Lock()
	q.cancel = cancel
	q.mu.Unlock()
	for i := 0; i < q.workers; i++ {
		q.wg.Add(1)
		go func() {
			defer q.wg.Done()
			for {
				select {
				case <-ctx.Done():
					return
				case job, ok := <-q.jobs:
					if !ok {
						return
					}
					_ = job.Handle(ctx)
				}
			}
		}()
	}
}

func (q *MemoryQueue) Stop() {
	q.mu.Lock()
	if q.cancel != nil {
		q.cancel()
	}
	q.mu.Unlock()
	q.wg.Wait()
}

// DispatchLater dispatches after a delay (best-effort).
func (q *MemoryQueue) DispatchLater(ctx context.Context, job Job, delay time.Duration) {
	go func() {
		t := time.NewTimer(delay)
		defer t.Stop()
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			_ = q.Dispatch(ctx, job)
		}
	}()
}
