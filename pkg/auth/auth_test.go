package auth

import (
	"testing"
	"time"
)

func TestPasswordHashAndCheck(t *testing.T) {
	hash, err := HashPassword("secret123")
	if err != nil {
		t.Fatal(err)
	}
	if err := CheckPassword("secret123", hash); err != nil {
		t.Fatal(err)
	}
	if err := CheckPassword("wrong", hash); err == nil {
		t.Fatal("expected error")
	}
}

func TestJWTSignAndParse(t *testing.T) {
	secret := []byte("top-secret")
	tok, err := SignJWT(NewClaims("user-1", time.Hour), secret)
	if err != nil {
		t.Fatal(err)
	}
	claims, err := ParseJWT(tok, secret)
	if err != nil {
		t.Fatal(err)
	}
	if claims.Subject != "user-1" {
		t.Fatalf("sub=%q", claims.Subject)
	}
}

func TestJWTExpired(t *testing.T) {
	secret := []byte("top-secret")
	tok, err := SignJWT(NewClaims("user-1", -time.Minute), secret)
	if err != nil {
		t.Fatal(err)
	}
	_, err = ParseJWT(tok, secret)
	if err != ErrExpiredToken {
		t.Fatalf("err=%v", err)
	}
}

func TestJWTRejectsWrongAlg(t *testing.T) {
	// Header says none, but signature is irrelevant; parser must reject alg mismatch.
	token := "eyJhbGciOiJub25lIiwidHlwIjoiSldUIn0.eyJzdWIiOiJ1MSIsImV4cCI6NDAwMDAwMDAwMH0.signature"
	_, err := ParseJWT(token, []byte("secret"))
	if err != ErrInvalidToken {
		t.Fatalf("expected ErrInvalidToken, got %v", err)
	}
}

func TestJWTIssuerAudienceOptions(t *testing.T) {
	secret := []byte("top-secret")
	claims := NewClaims("user-1", time.Hour)
	claims.Issuer = "lokago"
	claims.Extra = map[string]any{"aud": "api"}
	tok, err := SignJWT(claims, secret)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := ParseJWTWithOptions(tok, secret, ParseOptions{Issuer: "lokago", Audience: "api"}); err != nil {
		t.Fatal(err)
	}
	if _, err := ParseJWTWithOptions(tok, secret, ParseOptions{Issuer: "other"}); err != ErrInvalidToken {
		t.Fatalf("expected invalid token, got %v", err)
	}
	if _, err := ParseJWTWithOptions(tok, secret, ParseOptions{Audience: "other"}); err != ErrInvalidToken {
		t.Fatalf("expected invalid token, got %v", err)
	}
}

func TestJWTKeyIDRotation(t *testing.T) {
	secretOld := []byte("old-secret-123456")
	secretNew := []byte("new-secret-123456")
	claims := NewClaims("u1", time.Hour)
	tok, err := SignJWTWithKeyID(claims, secretOld, "k1")
	if err != nil {
		t.Fatal(err)
	}
	got, err := ParseJWTWithOptions(tok, nil, ParseOptions{Secrets: map[string][]byte{"k1": secretOld, "k2": secretNew}, DefaultKeyID: "k2"})
	if err != nil {
		t.Fatal(err)
	}
	if got.Subject != "u1" {
		t.Fatalf("sub=%q", got.Subject)
	}
}
