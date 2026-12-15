package utils

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
)

// NewToken membuat token acak 256-bit untuk cookie sesi.
// Yang disimpan di database hanya hash-nya (kolom sessions.token_hash).
func NewToken() (raw, hash string, err error) {
	raw, err = randomString()
	if err != nil {
		return "", "", err
	}
	return raw, HashToken(raw), nil
}

// NewCSRFToken membuat token CSRF acak 256-bit (disimpan di sessions.csrf_token).
func NewCSRFToken() (string, error) { return randomString() }

// HashToken menghasilkan SHA-256 heksadesimal. Token acak 256-bit tidak butuh hash lambat.
func HashToken(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}

// EqualConstTime membandingkan dua string tanpa membocorkan posisi perbedaan lewat waktu.
func EqualConstTime(a, b string) bool {
	return subtle.ConstantTimeCompare([]byte(a), []byte(b)) == 1
}

func randomString() (string, error) {
	var b [32]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b[:]), nil
}
