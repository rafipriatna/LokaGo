package scheduler

import (
	"context"
	"log"
	"sync"
	"time"
)

// Task is a scheduled task.
type Task interface {
	Name() string
	Run(ctx context.Context) error
}

// FuncTask wraps a function as a Task.
type FuncTask struct {
	name string
	fn   func(context.Context) error
}

func NewFuncTask(name string, fn func(context.Context) error) FuncTask {
	return FuncTask{name: name, fn: fn}
}
func (t FuncTask) Name() string                  { return t.name }
func (t FuncTask) Run(ctx context.Context) error { return t.fn(ctx) }

type entry struct {
	name     string
	interval time.Duration
	task     Task
	last     time.Time
}

// Scheduler runs tasks on intervals.
type Scheduler struct {
	mu      sync.Mutex
	entries []entry
	cancel  context.CancelFunc
	wg      sync.WaitGroup
}

func New() *Scheduler { return &Scheduler{} }

func (s *Scheduler) Every(interval time.Duration, task Task) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.entries = append(s.entries, entry{name: task.Name(), interval: interval, task: task})
}

func (s *Scheduler) EveryMinute(task Task) { s.Every(time.Minute, task) }
func (s *Scheduler) Daily(task Task)       { s.Every(24*time.Hour, task) }

func (s *Scheduler) Start(ctx context.Context) {
	ctx, cancel := context.WithCancel(ctx)
	s.mu.Lock()
	s.cancel = cancel
	s.mu.Unlock()
	s.wg.Add(1)
	go func() {
		defer s.wg.Done()
		ticker := time.NewTicker(1 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case now := <-ticker.C:
				s.tick(ctx, now)
			}
		}
	}()
}

func (s *Scheduler) tick(ctx context.Context, now time.Time) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i := range s.entries {
		e := &s.entries[i]
		if e.last.IsZero() || now.Sub(e.last) >= e.interval {
			e.last = now
			task := e.task
			go func() {
				if err := task.Run(ctx); err != nil {
					log.Printf("scheduler: task %s: %v", task.Name(), err)
				}
			}()
		}
	}
}

func (s *Scheduler) Stop() {
	s.mu.Lock()
	if s.cancel != nil {
		s.cancel()
	}
	s.mu.Unlock()
	s.wg.Wait()
}
