package database

import "testing"

func TestSchemaRejectsUnsafeIdentifier(t *testing.T) {
	s := NewSchema(&DB{})
	if err := s.CreateTable(nil, "users;drop", []string{"id int"}); err == nil {
		t.Fatal("expected error")
	}
	if err := s.DropTable(nil, "users;drop"); err == nil {
		t.Fatal("expected error")
	}
}
