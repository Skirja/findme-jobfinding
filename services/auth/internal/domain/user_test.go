package domain_test

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/Skirja/findme-jobfinding/services/auth/internal/domain"
)

// TC-AUTH-102: password policy is at least 8 characters with one uppercase
// letter, one digit and one symbol.
func TestTC_AUTH_102_PasswordPolicy(t *testing.T) {
	tests := []struct {
		pw string
		ok bool
	}{
		{"SecurePass123!", true},
		{"Abcdef1!", true},        // exactly 8
		{"Abcde1!", false},        // 7 characters
		{"securepass123!", false}, // no uppercase
		{"SecurePass!!!", false},  // no digit
		{"SecurePass123", false},  // no symbol
		{"        ", false},       // spaces only
		{"Ünïcødé1 ", true},       // a space counts as a symbol, non-ASCII uppercase counts
		{strings.Repeat("A", 70) + "1!", true},
	}
	for _, tt := range tests {
		err := domain.ValidatePassword(tt.pw)
		if tt.ok && err != nil {
			t.Errorf("%q rejected: %v", tt.pw, err)
		}
		if !tt.ok && !errors.Is(err, domain.ErrPasswordTooWeak) {
			t.Errorf("%q accepted or wrong error: %v", tt.pw, err)
		}
	}
}

// TC-AUTH-118: bcrypt reads 72 bytes, so a password under 72 characters but
// over 72 bytes is rejected instead of being truncated or failing later.
func TestTC_AUTH_118_PasswordByteLimit(t *testing.T) {
	ok := strings.Repeat("A", 70) + "1!" // 72 bytes
	if err := domain.ValidatePassword(ok); err != nil {
		t.Fatalf("72 bytes: %v", err)
	}
	long := "Aa1!" + strings.Repeat("é", 35) // 39 characters, 74 bytes
	if err := domain.ValidatePassword(long); !errors.Is(err, domain.ErrPasswordTooLong) {
		t.Fatalf("74 bytes: %v", err)
	}
}

func TestNormalizeEmail(t *testing.T) {
	if got := domain.NormalizeEmail("  Budi.Santoso@Example.COM "); got != "budi.santoso@example.com" {
		t.Fatalf("got %q", got)
	}
}

// TC-AUTH-101: only seeker, employer and campus are self-service roles.
func TestTC_AUTH_101_SelfServiceRoles(t *testing.T) {
	for _, r := range []domain.Role{domain.RoleSeeker, domain.RoleEmployer, domain.RoleCampus} {
		if !r.SelfService() {
			t.Errorf("%s must be self-service", r)
		}
	}
	if domain.RoleAdmin.SelfService() || domain.Role("root").SelfService() {
		t.Fatal("admin and unknown roles are never self-service")
	}
}

func TestUserAvailable(t *testing.T) {
	now := time.Now()
	if !(domain.User{Status: domain.StatusActive}).Available() {
		t.Fatal("active user must be available")
	}
	for _, u := range []domain.User{
		{Status: domain.StatusSuspended},
		{Status: domain.StatusBanned},
		{Status: domain.StatusActive, DeletedAt: &now},
	} {
		if u.Available() {
			t.Fatalf("%+v must be unavailable", u)
		}
	}
}
