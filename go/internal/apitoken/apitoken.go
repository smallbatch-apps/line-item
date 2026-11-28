// Package apitoken issues CLI tokens. Only a token's SHA-256 is stored.
package apitoken

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
)

func New() string {
	b := make([]byte, 32)
	rand.Read(b)
	return "li_" + base64.RawURLEncoding.EncodeToString(b)
}

func Hash(token string) []byte {
	h := sha256.Sum256([]byte(token))
	return h[:]
}
