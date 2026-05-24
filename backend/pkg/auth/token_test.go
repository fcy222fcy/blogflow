package auth

import (
	"testing"
	"time"
)

func TestTokenManagerGeneratesAndParsesUserClaims(t *testing.T) {
	manager := NewTokenManager("test-secret", time.Hour)

	token, err := manager.Generate(7, "alice")
	if err != nil {
		t.Fatalf("generate token: %v", err)
	}

	claims, err := manager.Parse(token)
	if err != nil {
		t.Fatalf("parse token: %v", err)
	}
	if claims.UserID != 7 || claims.Username != "alice" {
		t.Fatalf("unexpected claims: %#v", claims)
	}
}

func TestTokenManagerRejectsExpiredToken(t *testing.T) {
	manager := NewTokenManager("test-secret", -time.Hour)

	token, err := manager.Generate(7, "alice")
	if err != nil {
		t.Fatalf("generate token: %v", err)
	}

	if _, err := manager.Parse(token); err == nil {
		t.Fatal("expected expired token to be rejected")
	}
}
