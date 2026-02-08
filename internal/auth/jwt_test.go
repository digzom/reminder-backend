package auth

import (
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func TestTokenManager(t *testing.T) {
	manager := NewTokenManager("secret")
	token, err := manager.SignUser("user-1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	userID, err := manager.Verify(token)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if userID != "user-1" {
		t.Fatalf("unexpected user id: %s", userID)
	}
	if _, err := manager.Verify("bad.token"); err == nil {
		t.Fatalf("expected error")
	}

	claims := jwt.RegisteredClaims{Subject: "user-1", ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour))}
	wrongMethod := jwt.NewWithClaims(jwt.SigningMethodHS384, claims)
	wrongToken, err := wrongMethod.SignedString([]byte("secret"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if _, err := manager.Verify(wrongToken); err == nil {
		t.Fatalf("expected error")
	}
}
