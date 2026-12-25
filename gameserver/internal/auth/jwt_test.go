package auth

import (
	"testing"
	"time"
)

func TestIssueAndParseToken(t *testing.T) {
	secret := "dev-change-me-game-jwt-secret-min-32-chars"
	tok, err := IssueToken(secret, "user-1", time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	uid, err := ParseToken(secret, tok)
	if err != nil {
		t.Fatal(err)
	}
	if uid != "user-1" {
		t.Fatalf("uid=%s", uid)
	}
	if _, err := ParseToken("other-secret-other-secret-other-secret!!", tok); err == nil {
		t.Fatal("expected reject for wrong secret")
	}
}
