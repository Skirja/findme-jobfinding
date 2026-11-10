package eventstransport

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/Skirja/findme-jobfinding/packages/go-kit/natsx"
	"github.com/Skirja/findme-jobfinding/services/job/internal/app/applications"
)

// SubjectSkillProfileUpdated carries a seeker's full skill set (API.md §14).
const SubjectSkillProfileUpdated = "findme.user.skill_profile_updated.v1"

// ApplicantProjectionConsumer reads skill profiles from User's stream into
// the applicant search projection (ERD §6.6, §12.3).
var ApplicantProjectionConsumer = natsx.ConsumerConfig{
	Stream:   "FINDME_USER",
	Durable:  "job-applicant-projection",
	Subjects: []string{SubjectSkillProfileUpdated},
}

// SkillProfiles applies a skill profile to the projection.
type SkillProfiles interface {
	ApplySkillProfileIn(ctx context.Context, tx applications.Tx, eventID uuid.UUID, p applications.SkillProfile) (bool, error)
}

// Binder binds the application store to the consumer's transaction.
type Binder interface {
	Bind(tx pgx.Tx) applications.Tx
}

type skillProfileData struct {
	UserID           uuid.UUID   `json:"user_id"`
	ProfileVersion   int64       `json:"profile_version"`
	SkillIDs         []uuid.UUID `json:"skill_ids"`
	VerifiedSkillIDs []uuid.UUID `json:"verified_skill_ids"`
}

// ApplicantProjectionHandler stores the newest skill profile of a seeker in
// the consumer's transaction, together with the processed_events mark (TDD
// §4.3); an older version changes nothing. Malformed data is permanent
// (DLQ).
func ApplicantProjectionHandler(svc SkillProfiles, store Binder) natsx.Handler {
	return func(ctx context.Context, tx pgx.Tx, ev natsx.Event) error {
		var d skillProfileData
		if err := json.Unmarshal(ev.Data, &d); err != nil || d.UserID == uuid.Nil || d.ProfileVersion < 1 ||
			d.SkillIDs == nil || d.VerifiedSkillIDs == nil {
			return fmt.Errorf("%w: malformed %s", natsx.ErrPermanent, SubjectSkillProfileUpdated)
		}
		_, err := svc.ApplySkillProfileIn(ctx, store.Bind(tx), ev.ID, applications.SkillProfile{
			UserID: d.UserID, Version: d.ProfileVersion, SkillIDs: d.SkillIDs, VerifiedSkills: d.VerifiedSkillIDs,
		})
		return err
	}
}
