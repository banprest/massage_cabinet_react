package auth

import "testing"

func TestPassword(t *testing.T) {
	password := "test-password-for-argon2"
	hash, err := HashPassword(password)
	if err != nil {
		t.Fatal(err)
	}

	match, err := VerifyPassword(password, hash)
	if err != nil || !match {
		t.Fatalf("correct password: match=%t, err=%v", match, err)
	}

	match, err = VerifyPassword("wrong-password", hash)
	if err != nil || match {
		t.Fatalf("wrong password: match=%t, err=%v", match, err)
	}
}
