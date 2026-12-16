package platform

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"log"
)

// NewSessionToken returns a fresh, URL-safe 256-bit session token.
func NewSessionToken() string {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		log.Fatal("secure random source unavailable: ", err)
	}
	return base64.RawURLEncoding.EncodeToString(b)
}

// ValidToken reports whether t looks like a session token produced by
// NewSessionToken.
func ValidToken(t string) bool {
	if len(t) != 43 {
		return false
	}
	for _, r := range t {
		if !(r >= 'A' && r <= 'Z' || r >= 'a' && r <= 'z' || r >= '0' && r <= '9' || r == '-' || r == '_') {
			return false
		}
	}
	return true
}

// HashToken derives the opaque identifier stored on participants from a
// session token.
func HashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return base64.RawURLEncoding.EncodeToString(sum[:])
}
