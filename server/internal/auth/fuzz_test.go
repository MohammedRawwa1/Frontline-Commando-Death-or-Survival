package auth

import "testing"

// FuzzVerifyPassword hammers both the password path and the encoded-hash
// parser with arbitrary input. Invariants: never panic, never verify a
// wrong password (chaotic-input resilience).
func FuzzVerifyPassword(f *testing.F) {
	hash, err := HashPassword("a-very-strong-passphrase")
	if err != nil {
		f.Fatal(err)
	}
	f.Add("a-very-strong-passphrase")
	f.Add("wrong-password")
	f.Add("$argon2id$v=19$m=1,t=1,p=1$AAAA$BBBB")
	f.Add("$argon2id$broken")

	f.Fuzz(func(t *testing.T, candidate string) {
		if VerifyPassword(candidate, hash) && candidate != "a-very-strong-passphrase" {
			t.Fatalf("collision: %q verified against unrelated hash", candidate)
		}
		// The parser must survive arbitrary malformed encoded hashes.
		_ = VerifyPassword("probe-password", candidate)
	})
}
