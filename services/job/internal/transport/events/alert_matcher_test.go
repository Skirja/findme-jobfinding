package eventstransport

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/Skirja/findme-jobfinding/packages/go-kit/natsx"
	"github.com/Skirja/findme-jobfinding/services/job/internal/app/saved"
)

type recordMatcher struct{ got []uuid.UUID }

func (r *recordMatcher) MatchPostedIn(_ context.Context, _ saved.Tx, jobID uuid.UUID) (int, error) {
	r.got = append(r.got, jobID)
	return 1, nil
}

type nilSavedBinder struct{}

func (nilSavedBinder) Bind(pgx.Tx) saved.Tx { return nil }

// TC-JOB-355: the alert matcher reads Job's own findme.job.posted.v1,
// matches public jobs only and sends malformed data to the DLQ.
func TestTC_JOB_355_AlertMatcherHandler(t *testing.T) {
	if AlertMatcherConsumer.Stream != "FINDME_JOB" || AlertMatcherConsumer.Subjects[0] != SubjectJobPosted {
		t.Fatalf("consumer = %+v", AlertMatcherConsumer)
	}
	rec := &recordMatcher{}
	h := AlertMatcherHandler(rec, nilSavedBinder{})
	job := uuid.Must(uuid.NewV7())
	ev := func(data string) natsx.Event {
		return natsx.Event{ID: uuid.Must(uuid.NewV7()), Type: SubjectJobPosted, Data: []byte(data)}
	}
	if err := h(t.Context(), nil, ev(`{"job_id":"`+job.String()+`","visibility":"public"}`)); err != nil {
		t.Fatal(err)
	}
	if err := h(t.Context(), nil, ev(`{"job_id":"`+uuid.NewString()+`","visibility":"campus_only"}`)); err != nil {
		t.Fatal(err)
	}
	if len(rec.got) != 1 || rec.got[0] != job {
		t.Fatalf("matched = %v", rec.got)
	}
	for _, bad := range []string{`{`, `{"visibility":"public"}`, `{"job_id":"` + job.String() + `"}`} {
		if err := h(t.Context(), nil, ev(bad)); !errors.Is(err, natsx.ErrPermanent) {
			t.Fatalf("malformed %q = %v", bad, err)
		}
	}
}
