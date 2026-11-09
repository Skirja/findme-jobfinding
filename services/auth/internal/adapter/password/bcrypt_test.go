package password_test

import (
	"strings"
	"testing"

	"golang.org/x/crypto/bcrypt"

	"github.com/Skirja/findme-jobfinding/services/auth/internal/adapter/password"
)

// TC-AUTH-118: passwords are hashed with bcrypt, cost factor 12.
func TestTC_AUTH_118_BcryptCost12(t *testing.T) {
	h := password.Bcrypt{}
	hash, err := h.Hash("SecurePass123!")
	if err != nil {
		t.Fatal(err)
	}
	if cost, err := bcrypt.Cost([]byte(hash)); err != nil || cost != 12 {
		t.Fatalf("cost = %d, %v", cost, err)
	}
	if strings.Contains(hash, "SecurePass123!") {
		t.Fatal("hash leaks the password")
	}
	if !h.Verify(hash, "SecurePass123!") || h.Verify(hash, "securepass123!") || h.Verify("not-a-hash", "x") {
		t.Fatal("verify is wrong")
	}
	again, _ := h.Hash("SecurePass123!")
	if again == hash {
		t.Fatal("hashes must be salted")
	}
}
