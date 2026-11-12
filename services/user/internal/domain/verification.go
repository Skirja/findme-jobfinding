package domain

// Skill verification by a passed AI assessment (FR-635, ERD §5.6,
// ADR-0026 §7).

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"strconv"

	"github.com/google/uuid"
)

// ErrVerificationConflict means the idempotency key was used with another
// request, or the assessment was already recorded under another key.
var ErrVerificationConflict = errors.New("verification conflict")

// MaxIdempotencyKeyLen is the length of
// skill_verification_requests.idempotency_key.
const MaxIdempotencyKeyLen = 255

// ValidVerificationScore reports whether an assessment score is in range.
func ValidVerificationScore(score int) bool { return score >= 0 && score <= 100 }

// VerificationRequestHash is the SHA-256 of the canonical request
// user_id|skill_id|assessment_id|score, stored with the ledger row to detect
// a key reused with another payload.
func VerificationRequestHash(userID, skillID, assessmentID uuid.UUID, score int) string {
	sum := sha256.Sum256([]byte(userID.String() + "|" + skillID.String() + "|" + assessmentID.String() + "|" + strconv.Itoa(score)))
	return hex.EncodeToString(sum[:])
}
