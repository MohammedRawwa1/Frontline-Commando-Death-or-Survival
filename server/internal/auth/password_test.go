package auth

import "testing"

func TestHashAndVerifyPassword(t *testing.T) {
	hash, err := HashPassword("a-very-strong-passphrase")
	if err != nil {
		t.Fatal(err)
	}
	if !VerifyPassword("a-very-strong-passphrase", hash) {
		t.Fatal("expected verification to succeed")
	}
	if VerifyPassword("wrong-password-here", hash) {
		t.Fatal("expected verification to fail")
	}
}

func TestHashesAreSalted(t *testing.T) {
	h1, _ := HashPassword("a-very-strong-passphrase")
	h2, _ := HashPassword("a-very-strong-passphrase")
	if h1 == h2 {
		t.Fatal("identical hashes indicate missing per-password salt")
	}
}
