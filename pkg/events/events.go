package events

import (
	"context"
	"fmt"
	"reflect"
	"sync"
)

// Event is any domain event.
type Event interface {
	Name() string
}

// Listener handles an event.
type Listener func(ctx context.Context, event Event) error

// Dispatcher dispatches events to listeners.
type Dispatcher struct {
	mu        sync.RWMutex
	listeners map[string][]Listener
	async     bool
}

// New creates a Dispatcher.
func New() *Dispatcher {
	return &Dispatcher{listeners: map[string][]Listener{}}
}

// Listen registers a listener for an event name.
func (d *Dispatcher) Listen(eventName string, l Listener) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.listeners[eventName] = append(d.listeners[eventName], l)
}

// ListenEvent registers a listener using an event type's Name().
func (d *Dispatcher) ListenEvent(e Event, l Listener) {
	d.Listen(e.Name(), l)
}

// Dispatch dispatches an event synchronously.
func (d *Dispatcher) Dispatch(ctx context.Context, event Event) error {
	d.mu.RLock()
	list := append([]Listener{}, d.listeners[event.Name()]...)
	// also support listeners registered by concrete type name
	typeName := reflect.TypeOf(event).String()
	list = append(list, d.listeners[typeName]...)
	d.mu.RUnlock()

	for _, l := range list {
		if err := l(ctx, event); err != nil {
			return fmt.Errorf("events: %s: %w", event.Name(), err)
		}
	}
	return nil
}

// DispatchAsync dispatches to listeners in goroutines and returns first error via channel.
func (d *Dispatcher) DispatchAsync(ctx context.Context, event Event) <-chan error {
	ch := make(chan error, 1)
	go func() {
		ch <- d.Dispatch(ctx, event)
		close(ch)
	}()
	return ch
}
