package eventstransport

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/Skirja/findme-jobfinding/packages/go-kit/natsx"
	"github.com/Skirja/findme-jobfinding/services/job/internal/app/talent"
)

type recordTalent struct {
	got       []talent.Profile
	forgotten []uuid.UUID
}

func (r *recordTalent) ApplyProfileIn(_ context.Context, _ talent.Tx, _ uuid.UUID, p talent.Profile) (bool, error) {
	r.got = append(r.got, p)
	return true, nil
}

func (r *recordTalent) ForgetUserIn(_ context.Context, _ talent.Tx, id uuid.UUID) error {
	r.forgotten = append(r.forgotten, id)
	return nil
}

type nilTalentBinder struct{}

func (nilTalentBinder) Bind(pgx.Tx) talent.Tx { return nil }

// TC-JOB-361: the talent projection consumer reads
// findme.user.talent_profile_updated.v1 from User's stream and
// findme.user.deleted.v1 from Auth's; malformed data is permanent.
func TestTC_JOB_361_TalentProjectionHandlers(t *testing.T) {
	if TalentProfileConsumer.Stream != "FINDME_USER" || TalentUserDeletedConsumer.Stream != "FINDME_AUTH" ||
		TalentProfileConsumer.Durable == TalentUserDeletedConsumer.Durable {
		t.Fatalf("consumers = %+v %+v", TalentProfileConsumer, TalentUserDeletedConsumer)
	}
	rec := &recordTalent{}
	h := TalentProfileHandler(rec, nilTalentBinder{})
	user := uuid.Must(uuid.NewV7())
	ok := `{"user_id":"` + user.String() + `","profile_version":4,"discoverable":true,"full_name":"Budi","headline":null,` +
		`"location_city":"Jakarta","employment_types":["internship"],"experience_levels":[]}`
	if err := h(t.Context(), nil, natsx.Event{ID: uuid.Must(uuid.NewV7()), Type: SubjectTalentProfileUpdated, Data: []byte(ok)}); err != nil {
		t.Fatal(err)
	}
	if len(rec.got) != 1 {
		t.Fatalf("applied = %+v", rec.got)
	}
	p := rec.got[0]
	if p.UserID != user || p.Version != 4 || !p.Discoverable || p.FullName != "Budi" || p.Headline != nil || p.City == nil ||
		*p.City != "Jakarta" || len(p.EmploymentTypes) != 1 || len(p.ExperienceLevels) != 0 {
		t.Fatalf("profile = %+v", p)
	}
	for _, bad := range []string{
		`{`,
		`{"user_id":"` + user.String() + `","profile_version":0,"discoverable":true,"full_name":"","headline":null,"location_city":null,"employment_types":[],"experience_levels":[]}`,
		`{"user_id":"` + user.String() + `","profile_version":1,"full_name":"","headline":null,"location_city":null,"employment_types":[],"experience_levels":[]}`,
		`{"user_id":"` + user.String() + `","profile_version":1,"discoverable":false,"full_name":"","headline":null,"location_city":null,"experience_levels":[]}`,
	} {
		if err := h(t.Context(), nil, natsx.Event{ID: uuid.Must(uuid.NewV7()), Data: []byte(bad)}); !errors.Is(err, natsx.ErrPermanent) {
			t.Fatalf("malformed %q = %v", bad, err)
		}
	}

	del := TalentUserDeletedHandler(rec, nilTalentBinder{})
	body := `{"user_id":"` + user.String() + `","role":"seeker","deleted_by":"self","deleted_at":"2026-11-12T08:00:00Z"}`
	if err := del(t.Context(), nil, natsx.Event{ID: uuid.Must(uuid.NewV7()), Type: SubjectUserDeleted, Data: []byte(body)}); err != nil {
		t.Fatal(err)
	}
	if len(rec.forgotten) != 1 || rec.forgotten[0] != user {
		t.Fatalf("forgotten = %v", rec.forgotten)
	}
	employer := `{"user_id":"` + uuid.Must(uuid.NewV7()).String() + `","role":"employer","deleted_by":"admin","deleted_at":"2026-11-12T08:00:00Z"}`
	if err := del(t.Context(), nil, natsx.Event{ID: uuid.Must(uuid.NewV7()), Type: SubjectUserDeleted, Data: []byte(employer)}); err != nil || len(rec.forgotten) != 1 {
		t.Fatalf("employer deletion = %v, forgotten %v", err, rec.forgotten)
	}
	if err := del(t.Context(), nil, natsx.Event{ID: uuid.Must(uuid.NewV7()), Data: []byte(`{}`)}); !errors.Is(err, natsx.ErrPermanent) {
		t.Fatalf("malformed delete = %v", err)
	}
}
