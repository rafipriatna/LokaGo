package auth

import "testing"

func TestRBAC(t *testing.T) {
	r := NewRBAC()
	r.GrantPermission("admin", "*")
	r.GrantPermission("editor", "posts.write")
	r.AssignRole("u1", "admin")
	r.AssignRole("u2", "editor")

	if !r.Allows("u1", "anything", nil) {
		t.Fatal("admin should allow")
	}
	if !r.Allows("u2", "posts.write", nil) {
		t.Fatal("editor should allow")
	}
	if r.Allows("u2", "users.delete", nil) {
		t.Fatal("editor should not allow")
	}
	if r.Allows("u3", "posts.write", nil) {
		t.Fatal("unknown user should not allow")
	}
}
