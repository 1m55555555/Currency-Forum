package utils

import "testing"

func TestHashPasswordAndCheckPassword(t *testing.T) {
	password := "super-secret"

	hash, err := HashPassword(password)
	if err != nil {
		t.Fatalf("HashPassword returned error: %v", err)
	}
	if hash == password {
		t.Fatalf("expected hashed password to differ from plain text")
	}
	if !CheckPassword(password, hash) {
		t.Fatalf("expected password to match hash")
	}
	if CheckPassword("wrong-password", hash) {
		t.Fatalf("expected wrong password to fail")
	}
}

func TestGenerateAndParseJWT(t *testing.T) {
	token, err := GenerateJWT("alice")
	if err != nil {
		t.Fatalf("GenerateJWT returned error: %v", err)
	}

	username, err := ParseJWT(token)
	if err != nil {
		t.Fatalf("ParseJWT returned error: %v", err)
	}
	if username != "alice" {
		t.Fatalf("expected username alice, got %s", username)
	}
}
