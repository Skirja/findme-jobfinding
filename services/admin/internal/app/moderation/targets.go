package moderation

import (
	"context"
	"sync"

	"github.com/google/uuid"

	"github.com/Skirja/findme-jobfinding/services/admin/internal/domain"
)

// maxSummaryIDs is the batch limit of the summary RPCs (API.md §13.2).
const maxSummaryIDs = 100

// targetLookup is the answer of one target type's lookups: label and link
// by id, or the error that made them unavailable.
type targetLookup struct {
	found map[uuid.UUID]domain.ReportTarget
	err   error
}

// withTargets labels the targets of reports (U6, H-11). Each target type
// is read from its owning service in batches of distinct ids, the three
// types concurrently: Job for jobs and organizations, User for users. The
// label always comes from the owning service, never from the reporter. A
// failed lookup is logged and its rows are unavailable; it never fails the
// caller, so a decision already taken is still answered. Message and
// company review targets are not looked up (generic).
func (s *Service) withTargets(ctx context.Context, reports []domain.Report) []domain.ReportView {
	type key struct {
		typ string
		id  uuid.UUID
	}
	ids := map[string][]uuid.UUID{}
	seen := map[key]bool{}
	for _, r := range reports {
		switch r.TargetType {
		case domain.TargetJob, domain.TargetOrganization, domain.TargetUser:
			if k := (key{r.TargetType, r.TargetID}); !seen[k] {
				seen[k] = true
				ids[r.TargetType] = append(ids[r.TargetType], r.TargetID)
			}
		}
	}
	var (
		wg      sync.WaitGroup
		lookups = map[string]*targetLookup{}
	)
	for typ, list := range ids {
		l := &targetLookup{}
		lookups[typ] = l
		wg.Go(func() { l.found, l.err = s.lookupTargets(ctx, typ, list) })
	}
	wg.Wait()
	for typ, l := range lookups {
		if l.err != nil {
			s.d.Logger.WarnContext(ctx, "report target lookup failed", "target_type", typ, "count", len(ids[typ]), "error", l.err.Error())
		}
	}
	out := make([]domain.ReportView, len(reports))
	for i, r := range reports {
		out[i] = domain.ReportView{Report: r, Target: target(r, lookups[r.TargetType])}
	}
	return out
}

// target is the label and link of one report's target.
func target(r domain.Report, l *targetLookup) domain.ReportTarget {
	var t domain.ReportTarget
	if r.TargetType == domain.TargetUser {
		// The admin account view is served by Auth, so it exists whatever
		// User answers.
		ref := "/admin/users/" + r.TargetID.String()
		t.Ref = &ref
	}
	switch {
	case l == nil:
		t.Resolution = domain.TargetGeneric
	case l.err != nil:
		t.Resolution = domain.TargetUnavailable
	default:
		found, ok := l.found[r.TargetID]
		if !ok {
			t.Resolution = domain.TargetMissing
			break
		}
		t.Resolution, t.Label = domain.TargetResolved, found.Label
		if found.Ref != nil {
			t.Ref = found.Ref
		}
	}
	return t
}

// lookupTargets reads the targets of one type in batches of at most 100.
func (s *Service) lookupTargets(ctx context.Context, typ string, ids []uuid.UUID) (map[uuid.UUID]domain.ReportTarget, error) {
	found := make(map[uuid.UUID]domain.ReportTarget, len(ids))
	for start := 0; start < len(ids); start += maxSummaryIDs {
		batch := ids[start:min(start+maxSummaryIDs, len(ids))]
		switch typ {
		case domain.TargetJob:
			jobs, err := s.d.JobTargets.JobSummaries(ctx, batch)
			if err != nil {
				return nil, err
			}
			for _, j := range jobs {
				t := domain.ReportTarget{Label: optional(j.Title)}
				// Only a listed public job has a page to open: Job answers
				// 404 for a campus_only job to anyone but its campus's
				// verified students, the admin included.
				if j.Listed && j.Visibility == domain.JobVisibilityPublic && j.Slug != "" {
					t.Ref = optional("/jobs/" + j.Slug)
				}
				found[j.ID] = t
			}
		case domain.TargetOrganization:
			orgs, err := s.d.JobTargets.OrganizationSummaries(ctx, batch)
			if err != nil {
				return nil, err
			}
			for _, o := range orgs {
				t := domain.ReportTarget{Label: optional(o.Name)}
				if o.Slug != "" {
					t.Ref = optional("/organizations/" + o.Slug)
				}
				found[o.ID] = t
			}
		case domain.TargetUser:
			users, err := s.d.UserTargets.UserSummaries(ctx, batch)
			if err != nil {
				return nil, err
			}
			for _, u := range users {
				found[u.ID] = domain.ReportTarget{Label: optional(u.FullName)}
			}
		}
	}
	return found, nil
}
