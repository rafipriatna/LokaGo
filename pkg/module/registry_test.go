package module

import (
	"context"
	"testing"
)

type modA struct{}

func (modA) Name() string { return "a" }

type modB struct{}

func (modB) Name() string        { return "b" }
func (modB) DependsOn() []string { return []string{"a"} }

type modC struct{}

func (modC) Name() string        { return "c" }
func (modC) DependsOn() []string { return []string{"b"} }

func TestTopologicalOrder(t *testing.T) {
	r := NewRegistry()
	if err := r.Register(modC{}, modA{}, modB{}); err != nil {
		t.Fatal(err)
	}
	order, err := r.TopologicalOrder()
	if err != nil {
		t.Fatal(err)
	}
	got := []string{order[0].Name(), order[1].Name(), order[2].Name()}
	if got[0] != "a" || got[1] != "b" || got[2] != "c" {
		t.Fatalf("order=%v", got)
	}
}

func TestCycleDetection(t *testing.T) {
	type x struct{}
	type y struct{}
	// need named types implementing Module
	r := NewRegistry()
	if err := r.Register(cycleX{}, cycleY{}); err != nil {
		t.Fatal(err)
	}
	_, err := r.TopologicalOrder()
	if err == nil {
		t.Fatal("expected cycle")
	}
}

type cycleX struct{}

func (cycleX) Name() string        { return "x" }
func (cycleX) DependsOn() []string { return []string{"y"} }

type cycleY struct{}

func (cycleY) Name() string        { return "y" }
func (cycleY) DependsOn() []string { return []string{"x"} }

type bootMod struct{ seq *[]string }

func (m bootMod) Name() string                   { return "boot" }
func (m bootMod) Register(App) error             { *m.seq = append(*m.seq, "register"); return nil }
func (m bootMod) Boot(App) error                 { *m.seq = append(*m.seq, "boot"); return nil }
func (m bootMod) Shutdown(context.Context) error { *m.seq = append(*m.seq, "shutdown"); return nil }

func TestBootLifecycle(t *testing.T) {
	r := NewRegistry()
	seq := []string{}
	if err := r.Register(bootMod{seq: &seq}); err != nil {
		t.Fatal(err)
	}
	if err := r.Boot(nil); err != nil {
		t.Fatal(err)
	}
	if err := r.Shutdown(context.Background()); err != nil {
		t.Fatal(err)
	}
	want := []string{"register", "boot", "shutdown"}
	for i := range want {
		if seq[i] != want[i] {
			t.Fatalf("seq=%v", seq)
		}
	}
}

type phaseMod struct{ seq *[]string }

func (m phaseMod) Name() string                   { return "phase" }
func (m phaseMod) Register(App) error             { *m.seq = append(*m.seq, "register"); return nil }
func (m phaseMod) Boot(App) error                 { *m.seq = append(*m.seq, "boot"); return nil }
func (m phaseMod) Routes(App) error               { *m.seq = append(*m.seq, "routes"); return nil }
func (m phaseMod) Shutdown(context.Context) error { *m.seq = append(*m.seq, "shutdown"); return nil }

func TestRegistryAllPhases(t *testing.T) {
	r := NewRegistry()
	seq := []string{}
	if err := r.Register(phaseMod{seq: &seq}); err != nil {
		t.Fatal(err)
	}
	if err := r.RegisterAll(nil); err != nil {
		t.Fatal(err)
	}
	if err := r.BootAll(nil); err != nil {
		t.Fatal(err)
	}
	if err := r.MountRoutes(nil); err != nil {
		t.Fatal(err)
	}
	want := []string{"register", "boot", "routes"}
	if len(seq) != len(want) {
		t.Fatalf("seq=%v", seq)
	}
	for i := range want {
		if seq[i] != want[i] {
			t.Fatalf("seq=%v", seq)
		}
	}
}
