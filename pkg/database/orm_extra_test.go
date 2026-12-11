package database

import (
	"context"
	"database/sql"
	"testing"
	"time"

	_ "modernc.org/sqlite"
)

type SDUser struct {
	ID        int64      `db:"id"`
	Name      string     `db:"name"`
	DeletedAt *time.Time `db:"deleted_at"`
	CreatedAt time.Time  `db:"created_at"`
	UpdatedAt time.Time  `db:"updated_at"`
}

func (SDUser) TableName() string { return "users" }

func setupTestDB(t *testing.T) *DB {
	t.Helper()
	sqlDB, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = sqlDB.Close() })
	_, err = sqlDB.Exec(`CREATE TABLE users (id INTEGER PRIMARY KEY AUTOINCREMENT, name TEXT, email TEXT, password TEXT, created_at DATETIME, updated_at DATETIME, deleted_at DATETIME)`)
	if err != nil {
		t.Fatal(err)
	}
	return &DB{SQL: sqlDB, Driver: "sqlite"}
}

func TestSoftDeleteAndRestore(t *testing.T) {
	db := setupTestDB(t)
	ctx := context.Background()
	_, err := db.Exec(ctx, `INSERT INTO users (name, email, password, created_at, updated_at) VALUES ('A','a@x.com','p',?,?)`, time.Now(), time.Now())
	if err != nil {
		t.Fatal(err)
	}
	_, err = DBModel[SDUser](db).Where("id", 1).Delete(ctx)
	if err != nil {
		t.Fatal(err)
	}
	users, err := DBModel[SDUser](db).Get(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(users) != 0 {
		t.Fatalf("expected soft-deleted hidden, got %d", len(users))
	}
	users, err = DBModel[SDUser](db).OnlyTrashed().Get(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(users) != 1 {
		t.Fatalf("expected 1 trashed, got %d", len(users))
	}
	_, err = DBModel[SDUser](db).Restore(ctx)
	if err != nil {
		t.Fatal(err)
	}
	users, err = DBModel[SDUser](db).Get(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(users) != 1 {
		t.Fatalf("expected restored, got %d", len(users))
	}
}

type RelUser struct {
	ID    int64     `db:"id"`
	Name  string    `db:"name"`
	Posts []RelPost `db:"-"`
}

func (RelUser) TableName() string { return "users" }

type RelPost struct {
	ID     int64  `db:"id"`
	UserID int64  `db:"user_id"`
	Title  string `db:"title"`
}

func (RelPost) TableName() string { return "posts" }

func TestHasManyRelation(t *testing.T) {
	sqlDB, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer sqlDB.Close()
	_, _ = sqlDB.Exec(`CREATE TABLE users (id INTEGER PRIMARY KEY, name TEXT)`)
	_, _ = sqlDB.Exec(`CREATE TABLE posts (id INTEGER PRIMARY KEY, user_id INTEGER, title TEXT)`)
	_, _ = sqlDB.Exec(`INSERT INTO users (id,name) VALUES (1,'A'),(2,'B')`)
	_, _ = sqlDB.Exec(`INSERT INTO posts (id,user_id,title) VALUES (1,1,'p1'),(2,1,'p2'),(3,2,'p3')`)
	db := &DB{SQL: sqlDB, Driver: "sqlite"}
	ctx := context.Background()
	users, err := DBModel[RelUser](db).OrderBy("id", "asc").Get(ctx)
	if err != nil {
		t.Fatal(err)
	}
	err = LoadHasMany(ctx, db, users, "ID", "user_id", func(u *RelUser, posts []RelPost) { u.Posts = posts })
	if err != nil {
		t.Fatal(err)
	}
	if len(users[0].Posts) != 2 || len(users[1].Posts) != 1 {
		t.Fatalf("posts=%v %v", users[0].Posts, users[1].Posts)
	}
}
