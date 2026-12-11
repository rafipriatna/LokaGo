package validation

import "testing"

func TestValidateMap(t *testing.T) {
	err := Validate(map[string]any{"name": "Jo", "email": "bad"}, Map{
		"name":  {Required(), String(), Min(3)},
		"email": {Required(), Email()},
	})
	if err == nil {
		t.Fatal("expected error")
	}
	errs := err.(Errors)
	if len(errs) != 2 {
		t.Fatalf("errs=%v", errs)
	}
}

func TestValidatePass(t *testing.T) {
	err := Validate(map[string]any{"name": "John", "email": "john@example.com"}, Map{
		"name":  {Required(), String(), Min(3)},
		"email": {Required(), Email()},
	})
	if err != nil {
		t.Fatalf("unexpected: %v", err)
	}
}
