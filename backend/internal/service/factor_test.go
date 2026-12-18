package service

import (
	"bytes"
	"testing"
	"time"
)

// RFC 6238, Appendix B, SHA-1, truncated to the six digits supported by the UI.
func TestAuthenticatorCompatibility(t *testing.T) {
	for _, tc := range []struct {
		unix int64
		want string
	}{
		{59, "287082"}, {1111111109, "081804"}, {1111111111, "050471"},
		{1234567890, "005924"}, {2000000000, "279037"}, {20000000000, "353130"},
	} {
		if code := totp([]byte("12345678901234567890"), tc.unix/30); code != tc.want {
			t.Fatalf("at %d: got %q want %q", tc.unix, code, tc.want)
		}
	}
}

func TestFactorBindingSurvivesJWTKeyRotation(t *testing.T) {
	old := NewAuthService(nil, nil, "old", "factor", time.Minute, time.Hour)
	rotated := NewAuthService(nil, nil, "new", "factor", time.Minute, time.Hour)
	a, err := old.factorCipher()
	if err != nil {
		t.Fatal(err)
	}
	b, err := rotated.factorCipher()
	if err != nil {
		t.Fatal(err)
	}
	secret := []byte("synthetic setup")
	sealed := a.Seal(nil, nil, secret, []byte("user-a"))
	if _, err := b.Open(nil, nil, sealed, []byte("user-b")); err == nil {
		t.Fatal("factor accepted for another account")
	}
	if plain, err := b.Open(nil, nil, sealed, []byte("user-a")); err != nil || !bytes.Equal(plain, secret) {
		t.Fatal("factor unusable after JWT rotation")
	}
	sealed[len(sealed)-1] ^= 1
	if _, err := b.Open(nil, nil, sealed, []byte("user-a")); err == nil {
		t.Fatal("modified factor accepted")
	}
}

func TestFactorNeedsPersistentKey(t *testing.T) {
	s := NewAuthService(nil, nil, "temporary", "", time.Minute, time.Hour)
	if _, err := s.factorCipher(); err == nil {
		t.Fatal("temporary key accepted for MFA")
	}
}
