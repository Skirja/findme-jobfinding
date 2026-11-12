//go:build integration

package postgres_test

import (
	"encoding/json"
	"testing"

	"github.com/google/uuid"

	"github.com/Skirja/findme-jobfinding/packages/go-kit/eventschema"
	"github.com/Skirja/findme-jobfinding/services/user/internal/domain"
)

type talentEvent struct {
	UserID           uuid.UUID `json:"user_id"`
	ProfileVersion   int64     `json:"profile_version"`
	Discoverable     bool      `json:"discoverable"`
	FullName         string    `json:"full_name"`
	Headline         *string   `json:"headline"`
	LocationCity     *string   `json:"location_city"`
	EmploymentTypes  []string  `json:"employment_types"`
	ExperienceLevels []string  `json:"experience_levels"`
}

// talentEvents returns the user's findme.user.talent_profile_updated.v1
// payloads, checked against the event contract.
func (e *env) talentEvents(t *testing.T, userID uuid.UUID) []talentEvent {
	t.Helper()
	rows, err := e.pool.Query(t.Context(), `
		SELECT payload FROM user_profile.outbox_events
		WHERE subject = 'findme.user.talent_profile_updated.v1' AND aggregate_id = $1 ORDER BY created_at, id`, userID)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var out []talentEvent
	for rows.Next() {
		var payload []byte
		if err := rows.Scan(&payload); err != nil {
			t.Fatal(err)
		}
		eventschema.RequireValidEvent(t, payload)
		var ev struct {
			Data talentEvent `json:"data"`
		}
		if err := json.Unmarshal(payload, &ev); err != nil {
			t.Fatal(err)
		}
		out = append(out, ev.Data)
	}
	return out
}

// TC-JOB-361: a seeker opts in to the talent pool through the profile
// preferences (ADR-0028); every change of what the pool shows, and the update
// that leaves it, publishes findme.user.talent_profile_updated.v1 with a
// growing profile_version. A seeker who never opted in, and other roles,
// publish nothing.
func TestTC_JOB_361_TalentProfileEvents(t *testing.T) {
	e := newEnv(t)
	ctx := t.Context()
	seeker := e.register(t, domain.RoleSeeker, "Budi Santoso")

	// Not in the pool: an edit publishes nothing.
	if _, err := e.svc.UpdateMine(ctx, seeker, func(f *domain.ProfileFields) { f.Headline = ptr("Mahasiswa") }); err != nil {
		t.Fatal(err)
	}
	if evs := e.talentEvents(t, seeker.UserID); len(evs) != 0 {
		t.Fatalf("events before opt-in = %+v", evs)
	}

	// Opting in publishes the searchable data.
	v, err := e.svc.UpdateMine(ctx, seeker, func(f *domain.ProfileFields) {
		f.LocationCity = ptr("Jakarta")
		f.Preferences = domain.Preferences{EmploymentType: []string{"internship"}, ExperienceLevel: []string{"entry_level"}, TalentPool: true}
	})
	if err != nil {
		t.Fatal(err)
	}
	if !v.Preferences.TalentPool {
		t.Fatalf("preferences = %+v", v.Preferences)
	}
	evs := e.talentEvents(t, seeker.UserID)
	if len(evs) != 1 {
		t.Fatalf("events = %+v", evs)
	}
	first := evs[0]
	if !first.Discoverable || first.FullName != "Budi Santoso" || first.Headline == nil || *first.Headline != "Mahasiswa" ||
		first.LocationCity == nil || *first.LocationCity != "Jakarta" || len(first.EmploymentTypes) != 1 || first.EmploymentTypes[0] != "internship" ||
		len(first.ExperienceLevels) != 1 || first.ExperienceLevels[0] != "entry_level" || first.ProfileVersion < 1 {
		t.Fatalf("opt-in event = %+v", first)
	}

	// An edit in the pool publishes a newer version.
	if _, err := e.svc.UpdateMine(ctx, seeker, func(f *domain.ProfileFields) { f.LocationCity = ptr("Bandung") }); err != nil {
		t.Fatal(err)
	}
	evs = e.talentEvents(t, seeker.UserID)
	if len(evs) != 2 || evs[1].ProfileVersion <= first.ProfileVersion || *evs[1].LocationCity != "Bandung" {
		t.Fatalf("edit events = %+v", evs)
	}

	// An edit of a field the pool does not show publishes nothing.
	if _, err := e.svc.UpdateMine(ctx, seeker, func(f *domain.ProfileFields) { f.Bio = ptr("Suka data") }); err != nil {
		t.Fatal(err)
	}
	if n := len(e.talentEvents(t, seeker.UserID)); n != 2 {
		t.Fatalf("events after a bio edit = %d", n)
	}

	// Leaving the pool publishes discoverable false without display data.
	if _, err := e.svc.UpdateMine(ctx, seeker, func(f *domain.ProfileFields) { f.Preferences.TalentPool = false }); err != nil {
		t.Fatal(err)
	}
	evs = e.talentEvents(t, seeker.UserID)
	last := evs[len(evs)-1]
	if len(evs) != 3 || last.Discoverable || last.FullName != "" || last.Headline != nil || last.LocationCity != nil ||
		len(last.EmploymentTypes) != 0 || last.ProfileVersion <= evs[1].ProfileVersion {
		t.Fatalf("opt-out event = %+v", last)
	}
	// Out of the pool again: nothing more.
	if _, err := e.svc.UpdateMine(ctx, seeker, func(f *domain.ProfileFields) { f.Bio = ptr("Halo") }); err != nil {
		t.Fatal(err)
	}
	if n := len(e.talentEvents(t, seeker.UserID)); n != 3 {
		t.Fatalf("events after opt-out = %d", n)
	}

	// Other roles never publish, even when the flag is sent.
	employer := e.register(t, domain.RoleEmployer, "Demo Employer")
	if _, err := e.svc.UpdateMine(ctx, employer, func(f *domain.ProfileFields) { f.Preferences.TalentPool = true }); err != nil {
		t.Fatal(err)
	}
	if evs := e.talentEvents(t, employer.UserID); len(evs) != 0 {
		t.Fatalf("employer events = %+v", evs)
	}
}
