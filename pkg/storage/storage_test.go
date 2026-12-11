package storage

import (
	"bytes"
	"context"
	"testing"
)

func TestLocalDisk(t *testing.T) {
	d := NewLocal(t.TempDir())
	ctx := context.Background()
	if err := d.Put(ctx, "a/b.txt", bytes.NewBufferString("hello")); err != nil {
		t.Fatal(err)
	}
	b, err := d.Get(ctx, "a/b.txt")
	if err != nil {
		t.Fatal(err)
	}
	if string(b) != "hello" {
		t.Fatalf("got %q", string(b))
	}
	ok, err := d.Exists(ctx, "a/b.txt")
	if err != nil || !ok {
		t.Fatalf("ok=%v err=%v", ok, err)
	}
	if err := d.Delete(ctx, "a/b.txt"); err != nil {
		t.Fatal(err)
	}
	ok, err = d.Exists(ctx, "a/b.txt")
	if err != nil || ok {
		t.Fatalf("ok=%v err=%v", ok, err)
	}
}
