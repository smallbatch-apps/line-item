package secretbox

import (
	"bytes"
	"crypto/rand"
	"encoding/base64"
	"testing"
)

func TestRoundTrip(t *testing.T) {
	key := make([]byte, 32)
	rand.Read(key)
	b, err := New(base64.StdEncoding.EncodeToString(key))
	if err != nil {
		t.Fatal(err)
	}
	sealed := b.Seal("refresh-token")
	if bytes.Contains(sealed, []byte("refresh-token")) {
		t.Fatal("plaintext visible in sealed value")
	}
	if got, err := b.Open(sealed); err != nil || got != "refresh-token" {
		t.Fatalf("open = %q, %v", got, err)
	}
	sealed[len(sealed)-1] ^= 1
	if _, err := b.Open(sealed); err == nil {
		t.Error("tampered value should not decrypt")
	}
	if _, err := New("short"); err == nil {
		t.Error("bad key accepted")
	}
}
