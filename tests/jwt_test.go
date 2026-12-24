package tests

import (
	"testing"

	"blog-rest-api/pkg/auth"
)

func TestJWTValidation(t *testing.T) {
	manager := auth.NewJWTManager("test-key", 1)
	token, err := manager.GenerateToken(42, "user@example.org")
	if err != nil {
		t.Fatal(err)
	}
	if id, err := manager.ValidateToken(token); err != nil || id != 42 {
		t.Fatalf("got user id %d, error %v", id, err)
	}
	if _, err := auth.NewJWTManager("other-key", 1).ValidateToken(token); err == nil {
		t.Fatal("accepted a token from a different key")
	}
	expired, err := auth.NewJWTManager("test-key", -1).GenerateToken(42, "user@example.org")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := manager.ValidateToken(expired); err == nil {
		t.Fatal("accepted an expired token")
	}
}
