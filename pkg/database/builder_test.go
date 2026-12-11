package database

import "testing"

func TestBuilderToSQL(t *testing.T) {
	db := &DB{}
	b := db.Table("users").Select("id", "name").Where("status", "active").WhereOp("age", ">=", 18).OrderBy("created_at", "DESC").Limit(10)
	q, args, err := b.toSQL()
	if err != nil {
		t.Fatal(err)
	}
	want := "SELECT id, name FROM users WHERE status = ? AND age >= ? ORDER BY created_at DESC LIMIT 10"
	if q != want {
		t.Fatalf("q=%q", q)
	}
	if len(args) != 2 || args[0] != "active" || args[1] != 18 {
		t.Fatalf("args=%v", args)
	}
}

func TestBuilderRejectsUnsafeIdentifier(t *testing.T) {
	db := &DB{}
	b := db.Table("users;drop table users").Select("*")
	_, _, err := b.toSQL()
	if err == nil {
		t.Fatal("expected error")
	}
}
