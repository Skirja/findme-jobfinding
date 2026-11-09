// Package password hashes passwords with bcrypt, cost factor 12 (FR-118,
// NFR-201).
package password

import "golang.org/x/crypto/bcrypt"

// Cost is the bcrypt cost factor (SRS FR-118).
const Cost = 12

// Bcrypt implements auth.Hasher.
type Bcrypt struct{}

// Hash returns the bcrypt hash of pw. The contract caps passwords at 72
// bytes, the bcrypt input limit.
func (Bcrypt) Hash(pw string) (string, error) {
	h, err := bcrypt.GenerateFromPassword([]byte(pw), Cost)
	return string(h), err
}

// Verify reports whether pw matches hash, in constant time.
func (Bcrypt) Verify(hash, pw string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(pw)) == nil
}
