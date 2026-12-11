package database

import "testing"

func TestTableName(t *testing.T) {
	type User struct{}
	type BlogPost struct{}
	if got := tableName[User](); got != "users" {
		t.Fatalf("got=%q", got)
	}
	if got := tableName[BlogPost](); got != "blog_posts" {
		t.Fatalf("got=%q", got)
	}
}
