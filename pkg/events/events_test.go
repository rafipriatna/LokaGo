package events

import (
	"context"
	"testing"
)

type testEvent struct{ id string }

func (e testEvent) Name() string { return "test.event" }

func TestDispatch(t *testing.T) {
	d := New()
	got := ""
	d.Listen("test.event", func(_ context.Context, e Event) error {
		got = e.(testEvent).id
		return nil
	})
	if err := d.Dispatch(context.Background(), testEvent{id: "1"}); err != nil {
		t.Fatal(err)
	}
	if got != "1" {
		t.Fatalf("got=%q", got)
	}
}
