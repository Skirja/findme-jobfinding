package domain_test

import (
	"testing"

	"github.com/google/uuid"

	"github.com/Skirja/findme-jobfinding/services/user/internal/domain"
)

// TC-USER-635: the ledger hash is the SHA-256 of
// user_id|skill_id|assessment_id|score (ADR-0026 §7), so any field change
// is detected as a key reused with another payload; the score is 0-100.
func TestTC_USER_635_VerificationRequestHash(t *testing.T) {
	u := uuid.MustParse("01990000-0000-7000-8000-000000000001")
	s := uuid.MustParse("01990000-0000-7000-8000-000000001303")
	a := uuid.MustParse("01900000-0000-7000-8000-000000001401")
	h := domain.VerificationRequestHash(u, s, a, 85)
	// sha256("01990000-0000-7000-8000-000000000001|01990000-0000-7000-8000-000000001303|01900000-0000-7000-8000-000000001401|85")
	const want = "90be05d3fc6b6b1c77961d0716412a330fd0619dcd88bb7a8b4034fd9e99d65f"
	if h != want {
		t.Fatalf("hash = %s, want %s", h, want)
	}
	for name, other := range map[string]string{
		"user":       domain.VerificationRequestHash(uuid.Nil, s, a, 85),
		"skill":      domain.VerificationRequestHash(u, uuid.Nil, a, 85),
		"assessment": domain.VerificationRequestHash(u, s, uuid.Nil, 85),
		"score":      domain.VerificationRequestHash(u, s, a, 86),
	} {
		if other == h {
			t.Fatalf("%s change kept the hash", name)
		}
	}
	for score, ok := range map[int]bool{-1: false, 0: true, 70: true, 100: true, 101: false} {
		if domain.ValidVerificationScore(score) != ok {
			t.Fatalf("ValidVerificationScore(%d) != %v", score, ok)
		}
	}
}
