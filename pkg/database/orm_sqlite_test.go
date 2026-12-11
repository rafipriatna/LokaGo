package database

import (
	"context"
	"database/sql"
	"testing"

	_ "modernc.org/sqlite"
)

type TestUser struct {
	ID    int64  `db:"id"`
	Name  string `db:"name"`
	Email string `db:"email"`
}

func (TestUser) TableName() string { return "users" }

func TestORMCreateAndFind(t *testing.T) {
	sqlDB, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer sqlDB.Close()
	_, err = sqlDB.Exec(`CREATE TABLE users (id INTEGER PRIMARY KEY AUTOINCREMENT, name TEXT, email TEXT, created_at DATETIME, updated_at DATETIME, deleted_at DATETIME)`)
	if err != nil {
		t.Fatal(err)
	}
	db := &DB{SQL: sqlDB, Driver: "sqlite"}
	ctx := context.Background()
	u := &TestUser{Name: "Alice", Email: "a@example.com"}
	if err := DBModel[TestUser](db).Create(ctx, u); err != nil {
		t.Fatal(err)
	}
	if u.ID == 0 {
		t.Fatal("expected id")
	}
	got, err := DBModel[TestUser](db).Find(ctx, u.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Name != "Alice" {
		t.Fatalf("name=%q", got.Name)
	}
	list, err := DBModel[TestUser](db).Where("email", "a@example.com").Get(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 1 {
		t.Fatalf("len=%d", len(list))
	}
}
