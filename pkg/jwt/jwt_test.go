package jwt

import (
	"testing"
	"time"
)

func TestIssueAndVerify(t *testing.T) {
	iss, err := New("a-secret-of-at-least-16-bytes!!", "another-secret-of-at-least-16!!", time.Minute, time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	pair, err := iss.IssuePair("user-1", "u@astanait.edu.kz", "student")
	if err != nil {
		t.Fatal(err)
	}
	if pair.AccessToken == "" || pair.RefreshToken == "" {
		t.Fatal("expected non-empty tokens")
	}
	claims, err := iss.VerifyAccess(pair.AccessToken)
	if err != nil {
		t.Fatal(err)
	}
	if claims.UserID != "user-1" || claims.Role != "student" {
		t.Fatalf("unexpected claims: %+v", claims)
	}
	if _, err := iss.VerifyRefresh(pair.AccessToken); err == nil {
		t.Fatal("expected wrong-kind error")
	}
	if _, err := iss.VerifyRefresh(pair.RefreshToken); err != nil {
		t.Fatal(err)
	}
}

func TestWeakSecret(t *testing.T) {
	if _, err := New("short", "short", time.Minute, time.Hour); err == nil {
		t.Fatal("expected error for short secret")
	}
}
