package container

import (
	"fmt"
	"sync"
	"testing"
	"time"
)

type Greeter struct{ Prefix string }

func (g *Greeter) Greet(name string) string { return g.Prefix + name }

func TestSingletonAndResolve(t *testing.T) {
	c := New()
	if err := Singleton[*Greeter](c, func() *Greeter { return &Greeter{Prefix: "hi "} }); err != nil {
		t.Fatal(err)
	}
	a, err := Resolve[*Greeter](c)
	if err != nil {
		t.Fatal(err)
	}
	b, err := Resolve[*Greeter](c)
	if err != nil {
		t.Fatal(err)
	}
	if a != b {
		t.Fatalf("expected singleton")
	}
	if got := a.Greet("lokago"); got != "hi lokago" {
		t.Fatalf("got %q", got)
	}
}

func TestConstructorInjection(t *testing.T) {
	c := New()
	type Repo struct{}
	type Service struct{ R *Repo }
	if err := Singleton[*Repo](c, func() *Repo { return &Repo{} }); err != nil {
		t.Fatal(err)
	}
	if err := Bind[*Service](c, func(r *Repo) *Service { return &Service{R: r} }); err != nil {
		t.Fatal(err)
	}
	s, err := Resolve[*Service](c)
	if err != nil {
		t.Fatal(err)
	}
	if s.R == nil {
		t.Fatal("expected injected repo")
	}
}

func TestCircularDependency(t *testing.T) {
	c := New()
	type A struct{}
	type B struct{}
	if err := Singleton[*A](c, func(_ *B) *A { return &A{} }); err != nil {
		t.Fatal(err)
	}
	if err := Singleton[*B](c, func(_ *A) *B { return &B{} }); err != nil {
		t.Fatal(err)
	}
	_, err := Resolve[*A](c)
	if err == nil {
		t.Fatal("expected cycle error")
	}
}

func TestSingletonConcurrentBuildOnce(t *testing.T) {
	c := New()
	type Svc struct{ V int }
	var builds int
	var mu sync.Mutex
	if err := Singleton[*Svc](c, func() *Svc {
		mu.Lock()
		builds++
		mu.Unlock()
		time.Sleep(10 * time.Millisecond)
		return &Svc{V: 1}
	}); err != nil {
		t.Fatal(err)
	}

	var wg sync.WaitGroup
	errCh := make(chan error, 20)
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			got, err := Resolve[*Svc](c)
			if err != nil {
				errCh <- err
				return
			}
			if got == nil {
				errCh <- fmt.Errorf("nil")
			}
		}()
	}
	wg.Wait()
	close(errCh)
	for err := range errCh {
		t.Fatal(err)
	}
	mu.Lock()
	defer mu.Unlock()
	if builds != 1 {
		t.Fatalf("expected 1 build, got %d", builds)
	}
}
