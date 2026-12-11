package container

import (
	"fmt"
	"reflect"
	"sync"
)

// lifetime controls how a binding is resolved.
type lifetime int

const (
	lifetimeTransient lifetime = iota
	lifetimeSingleton
)

// binding describes how to construct a service.
type binding struct {
	lifetime lifetime
	factory  any
	instance any
	built    bool
}

// Container is a small dependency injection container.
// It supports constructor injection via reflection and explicit bindings.
type Container struct {
	mu       sync.RWMutex
	bindings map[reflect.Type]*binding
	inflight map[reflect.Type]*call
}

type call struct {
	done chan struct{}
	val  any
	err  error
}

// New creates an empty container.
func New() *Container {
	return &Container{
		bindings: map[reflect.Type]*binding{},
		inflight: map[reflect.Type]*call{},
	}
}

// Bind registers a transient constructor for type T.
// The constructor may take dependencies as parameters; they will be resolved.
func Bind[T any](c *Container, factory any) error {
	return c.bind(reflect.TypeOf((*T)(nil)).Elem(), factory, lifetimeTransient)
}

// Singleton registers a singleton constructor for type T.
func Singleton[T any](c *Container, factory any) error {
	return c.bind(reflect.TypeOf((*T)(nil)).Elem(), factory, lifetimeSingleton)
}

// Instance registers an already-built singleton value for type T.
func Instance[T any](c *Container, value T) {
	c.mu.Lock()
	defer c.mu.Unlock()
	t := reflect.TypeOf((*T)(nil)).Elem()
	c.bindings[t] = &binding{lifetime: lifetimeSingleton, instance: value, built: true}
}

func (c *Container) bind(t reflect.Type, factory any, lt lifetime) error {
	if factory == nil {
		return fmt.Errorf("container: nil factory for %s", t)
	}
	fv := reflect.ValueOf(factory)
	if fv.Kind() != reflect.Func {
		return fmt.Errorf("container: factory for %s must be a function", t)
	}
	ft := fv.Type()
	if ft.NumOut() == 0 || ft.NumOut() > 2 {
		return fmt.Errorf("container: factory for %s must return (T) or (T, error)", t)
	}
	if !ft.Out(0).AssignableTo(t) && !(t.Kind() == reflect.Interface && ft.Out(0).Implements(t)) && ft.Out(0) != t {
		// allow assignable / implements
		if !isAssignable(ft.Out(0), t) {
			return fmt.Errorf("container: factory return %s is not assignable to %s", ft.Out(0), t)
		}
	}
	if ft.NumOut() == 2 && ft.Out(1) != reflect.TypeOf((*error)(nil)).Elem() {
		return fmt.Errorf("container: factory for %s second return must be error", t)
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	c.bindings[t] = &binding{lifetime: lt, factory: factory}
	return nil
}

func isAssignable(from, to reflect.Type) bool {
	if from == nil || to == nil {
		return false
	}
	if from.AssignableTo(to) {
		return true
	}
	if to.Kind() == reflect.Interface && from.Implements(to) {
		return true
	}
	return false
}

// Resolve resolves a value of type T.
func Resolve[T any](c *Container) (T, error) {
	var zero T
	v, err := c.resolve(reflect.TypeOf((*T)(nil)).Elem())
	if err != nil {
		return zero, err
	}
	typed, ok := v.(T)
	if !ok {
		// try convertible
		rv := reflect.ValueOf(v)
		rt := reflect.TypeOf((*T)(nil)).Elem()
		if rv.IsValid() && rv.Type().ConvertibleTo(rt) {
			return rv.Convert(rt).Interface().(T), nil
		}
		return zero, fmt.Errorf("container: resolved %T is not %s", v, rt)
	}
	return typed, nil
}

// MustResolve resolves T or panics.
func MustResolve[T any](c *Container) T {
	v, err := Resolve[T](c)
	if err != nil {
		panic(err)
	}
	return v
}

// Has reports whether a binding exists for T.
func Has[T any](c *Container) bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	_, ok := c.bindings[reflect.TypeOf((*T)(nil)).Elem()]
	return ok
}

func (c *Container) resolve(t reflect.Type) (any, error) {
	return c.resolveWith(t, map[reflect.Type]bool{})
}

func (c *Container) resolveWith(t reflect.Type, stack map[reflect.Type]bool) (any, error) {
	c.mu.Lock()
	b, ok := c.bindings[t]
	if !ok {
		c.mu.Unlock()
		return nil, fmt.Errorf("container: no binding for %s", t)
	}
	if b.lifetime == lifetimeSingleton && b.built {
		inst := b.instance
		c.mu.Unlock()
		return inst, nil
	}
	if stack[t] {
		c.mu.Unlock()
		return nil, fmt.Errorf("container: circular dependency detected while resolving %s", t)
	}
	// If another goroutine is building this singleton, wait for it.
	if b.lifetime == lifetimeSingleton {
		if inflight, exists := c.inflight[t]; exists {
			c.mu.Unlock()
			<-inflight.done
			if inflight.err != nil {
				return nil, inflight.err
			}
			return inflight.val, nil
		}
		// mark inflight
		inf := &call{done: make(chan struct{})}
		c.inflight[t] = inf
		factory := b.factory
		c.mu.Unlock()

		// Build outside lock with cycle stack.
		stack2 := cloneStack(stack)
		stack2[t] = true
		res, err := c.invoke(factory, stack2)

		c.mu.Lock()
		delete(c.inflight, t)
		if err != nil {
			inf.err = fmt.Errorf("container: resolve %s: %w", t, err)
			close(inf.done)
			c.mu.Unlock()
			return nil, inf.err
		}
		if !b.built {
			b.instance = res
			b.built = true
		}
		inf.val = b.instance
		close(inf.done)
		c.mu.Unlock()
		return b.instance, nil
	}

	// Transient: no shared inflight, but still detect cycles within this resolution chain.
	factory := b.factory
	c.mu.Unlock()

	stack2 := cloneStack(stack)
	stack2[t] = true
	res, err := c.invoke(factory, stack2)
	if err != nil {
		return nil, fmt.Errorf("container: resolve %s: %w", t, err)
	}
	return res, nil
}

func cloneStack(in map[reflect.Type]bool) map[reflect.Type]bool {
	out := make(map[reflect.Type]bool, len(in)+1)
	for k, v := range in {
		out[k] = v
	}
	return out
}

func (c *Container) invoke(factory any, stack map[reflect.Type]bool) (any, error) {
	fv := reflect.ValueOf(factory)
	ft := fv.Type()
	args := make([]reflect.Value, ft.NumIn())
	for i := 0; i < ft.NumIn(); i++ {
		paramType := ft.In(i)
		// If asking for the container itself.
		if paramType == reflect.TypeOf((*Container)(nil)) {
			args[i] = reflect.ValueOf(c)
			continue
		}
		dep, err := c.resolveWith(paramType, stack)
		if err != nil {
			return nil, err
		}
		args[i] = reflect.ValueOf(dep)
	}
	out := fv.Call(args)
	if len(out) == 2 && !out[1].IsNil() {
		return nil, out[1].Interface().(error)
	}
	return out[0].Interface(), nil
}
