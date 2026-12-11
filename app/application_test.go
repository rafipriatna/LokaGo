package app

import (
	"testing"

	"github.com/lokago/lokago/pkg/module"
)

type testMod struct{ booted bool }

func (m *testMod) Name() string            { return "test" }
func (m *testMod) Boot(_ module.App) error { m.booted = true; return nil }

func TestBootRegistersModule(t *testing.T) {
	a := New(WithConfig(t.TempDir()))
	m := &testMod{}
	if err := a.Register(m); err != nil {
		t.Fatal(err)
	}
	if err := a.Boot(); err != nil {
		t.Fatal(err)
	}
	if !m.booted {
		t.Fatal("module not booted")
	}
}
