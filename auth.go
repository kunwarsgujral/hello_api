package main

import (
	"crypto/sha256"
	"crypto/subtle"
	"net/http"
)

// requireAPIKey lets a request through only if its X-API-Key header matches one
// of the keys. With no keys configured, it rejects everything.
func requireAPIKey(keys []string, next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Hashing gives equal lengths, and the constant-time comparison does not
		// reveal how much of a guess was right.
		sent := sha256.Sum256([]byte(r.Header.Get("X-API-Key")))
		valid := false
		for _, key := range keys {
			want := sha256.Sum256([]byte(key))
			if subtle.ConstantTimeCompare(sent[:], want[:]) == 1 {
				valid = true
			}
		}
		if !valid {
			http.Error(w, "missing or wrong API key", http.StatusUnauthorized)
			return
		}
		next(w, r)
	}
}
