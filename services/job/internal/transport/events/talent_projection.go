package eventstransport

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/Skirja/findme-jobfinding/packages/go-kit/natsx"
	"github.com/Skirja/findme-jobfinding/services/job/internal/app/talent"
)

// Events of the talent pool (API.md §14, ADR-0028).
const (
	SubjectTalentProfileUpdated = "findme.user.talent_profile_updated.v1"
	SubjectUserDeleted          = "findme.user.deleted.v1"
)

// TalentProfileConsumer reads seekers' talent pool data from User's
// stream into the applicant search projection (FR-361, ADR-0028).
var TalentProfileConsumer = natsx.ConsumerConfig{
	Stream:   "FINDME_USER",
	Durable:  "job-talent-profile",
	Subjects: []string{SubjectTalentProfileUpdated},
}

// TalentUserDeletedConsumer reads account deletions from Auth's stream:
// a deleted user leaves the projection and their invitations are erased
// (ERD §12.3, ADR-0028).
var TalentUserDeletedConsumer = natsx.ConsumerConfig{
	Stream:   "FINDME_AUTH",
	Durable:  "job-user-deleted",
	Subjects: []string{SubjectUserDeleted},
}

// TalentProjection applies the talent events.
type TalentProjection interface {
	ApplyProfileIn(ctx context.Context, tx talent.Tx, eventID uuid.UUID, p talent.Profile) (bool, error)
	ForgetUserIn(ctx context.Context, tx talent.Tx, userID uuid.UUID) error
}

// TalentBinder binds the talent store to the consumer's transaction.
type TalentBinder interface {
	Bind(tx pgx.Tx) talent.Tx
}

type talentProfileData struct {
	UserID           uuid.UUID `json:"user_id"`
	ProfileVersion   int64     `json:"profile_version"`
	Discoverable     *bool     `json:"discoverable"`
	FullName         string    `json:"full_name"`
	Headline         *string   `json:"headline"`
	LocationCity     *string   `json:"location_city"`
	EmploymentTypes  []string  `json:"employment_types"`
	ExperienceLevels []string  `json:"experience_levels"`
}

// TalentProfileHandler stores the newest talent data of a seeker in the
// consumer's transaction, together with the processed_events mark (TDD
// §4.3); an older version changes nothing. Malformed data is permanent
// (DLQ).
func TalentProfileHandler(svc TalentProjection, store TalentBinder) natsx.Handler {
	return func(ctx context.Context, tx pgx.Tx, ev natsx.Event) error {
		var d talentProfileData
		if err := json.Unmarshal(ev.Data, &d); err != nil || d.UserID == uuid.Nil || d.ProfileVersion < 1 ||
			d.Discoverable == nil || d.EmploymentTypes == nil || d.ExperienceLevels == nil {
			return fmt.Errorf("%w: malformed %s", natsx.ErrPermanent, SubjectTalentProfileUpdated)
		}
		_, err := svc.ApplyProfileIn(ctx, store.Bind(tx), ev.ID, talent.Profile{
			UserID: d.UserID, Version: d.ProfileVersion, Discoverable: *d.Discoverable, FullName: d.FullName,
			Headline: d.Headline, City: d.LocationCity, EmploymentTypes: d.EmploymentTypes, ExperienceLevels: d.ExperienceLevels,
		})
		return err
	}
}

type userDeletedData struct {
	UserID uuid.UUID `json:"user_id"`
	Role   string    `json:"role"`
}

// TalentUserDeletedHandler erases a deleted seeker's talent data in the
// consumer's transaction; other roles are ignored. Malformed data is
// permanent (DLQ).
func TalentUserDeletedHandler(svc TalentProjection, store TalentBinder) natsx.Handler {
	return func(ctx context.Context, tx pgx.Tx, ev natsx.Event) error {
		var d userDeletedData
		if err := json.Unmarshal(ev.Data, &d); err != nil || d.UserID == uuid.Nil || d.Role == "" {
			return fmt.Errorf("%w: malformed %s", natsx.ErrPermanent, SubjectUserDeleted)
		}
		if d.Role != "seeker" {
			// Only seekers are candidates; other accounts have no row.
			return nil
		}
		return svc.ForgetUserIn(ctx, store.Bind(tx), d.UserID)
	}
}
