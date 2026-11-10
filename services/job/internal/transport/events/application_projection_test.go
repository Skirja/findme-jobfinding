package eventstransport

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/Skirja/findme-jobfinding/packages/go-kit/natsx"
	"github.com/Skirja/findme-jobfinding/services/job/internal/app/applications"
)

type recordProfiles struct{ got []applications.SkillProfile }

func (r *recordProfiles) ApplySkillProfileIn(_ context.Context, _ applications.Tx, _ uuid.UUID, p applications.SkillProfile) (bool, error) {
	r.got = append(r.got, p)
	return true, nil
}

type nilBinder struct{}

func (nilBinder) Bind(pgx.Tx) applications.Tx { return nil }

// TC-JOB-336: the applicant projection consumer reads the full skill set
// of findme.user.skill_profile_updated.v1; malformed data is permanent.
func TestTC_JOB_336_ApplicantProjectionHandler(t *testing.T) {
	if ApplicantProjectionConsumer.Stream != "FINDME_USER" {
		t.Fatalf("stream = %s", ApplicantProjectionConsumer.Stream)
	}
	rec := &recordProfiles{}
	h := ApplicantProjectionHandler(rec, nilBinder{})
	user, skill := uuid.Must(uuid.NewV7()), uuid.Must(uuid.NewV7())
	ok := `{"user_id":"` + user.String() + `","profile_version":3,"skill_ids":["` + skill.String() + `"],"verified_skill_ids":[]}`
	if err := h(t.Context(), nil, natsx.Event{ID: uuid.Must(uuid.NewV7()), Type: SubjectSkillProfileUpdated, Data: []byte(ok)}); err != nil {
		t.Fatal(err)
	}
	if len(rec.got) != 1 || rec.got[0].UserID != user || rec.got[0].Version != 3 || len(rec.got[0].SkillIDs) != 1 || rec.got[0].SkillIDs[0] != skill {
		t.Fatalf("applied = %+v", rec.got)
	}
	for _, bad := range []string{`{`, `{"user_id":"` + user.String() + `","profile_version":0,"skill_ids":[],"verified_skill_ids":[]}`,
		`{"user_id":"` + user.String() + `","profile_version":1,"verified_skill_ids":[]}`} {
		if err := h(t.Context(), nil, natsx.Event{ID: uuid.Must(uuid.NewV7()), Data: []byte(bad)}); !errors.Is(err, natsx.ErrPermanent) {
			t.Fatalf("malformed %q = %v", bad, err)
		}
	}
}
