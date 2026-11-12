package recommend

import (
	"cmp"
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"log/slog"
	"maps"
	"math"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"

	"github.com/Skirja/findme-jobfinding/services/ai/internal/domain"
)

// Defaults of the regeneration (ADR-0025 §1, §3): at most 2000 active
// jobs are scored, and the semantic assist gets 10 seconds.
const (
	defaultMaxJobs         = 2000
	defaultSemanticTimeout = 10 * time.Second
	backgroundTimeout      = time.Minute
	// purgeBatch is how many old dismissed rows one purge step checks.
	purgeBatch = 500
)

// Service serves job recommendations.
type Service struct {
	d Deps
	// inflight holds the seekers whose list is being regenerated in the
	// background.
	inflight sync.Map
}

// New builds a Service.
func New(d Deps) *Service {
	if d.Clock == nil {
		d.Clock = time.Now
	}
	if d.Logger == nil {
		d.Logger = slog.Default()
	}
	if d.MaxJobs <= 0 {
		d.MaxJobs = defaultMaxJobs
	}
	if d.SemanticTimeout <= 0 {
		d.SemanticTimeout = defaultSemanticTimeout
	}
	if d.Async == nil {
		d.Async = func(f func(context.Context)) { go f(context.Background()) }
	}
	return &Service{d: d}
}

// Query selects a page of recommendations.
type Query struct {
	Limit    int
	MinScore float64
	Cursor   string
	Lang     domain.Language
}

// View is one recommendation as served: the reasons rendered in the
// request language and the organization logo presigned.
type View struct {
	domain.Recommendation
	ReasonTexts []string
	LogoURL     string
}

// Page is one page of recommendations.
type Page struct {
	Items      []View
	NextCursor string
	HasMore    bool
	Limit      int
}

func seekerOnly(a domain.Actor) error {
	if a.Role != domain.RoleSeeker {
		return domain.ErrRoleNotAllowed
	}
	return nil
}

// cents is a score in hundredths, the stored precision.
func cents(score float64) int64 { return int64(math.Round(score * 100)) }

func round2(f float64) float64 { return float64(cents(f)) / 100 }

type cursor struct {
	score int64
	id    uuid.UUID
}

var errBadCursor = &domain.FieldError{Field: "cursor", Code: domain.CodeInvalid}

func encodeCursor(r domain.Recommendation) string {
	return base64.RawURLEncoding.EncodeToString(fmt.Appendf(nil, "%d|%s", cents(r.Score), r.ID))
}

func decodeCursor(s string) (cursor, error) {
	raw, err := base64.RawURLEncoding.DecodeString(s)
	if err != nil {
		return cursor{}, errBadCursor
	}
	score, id, ok := strings.Cut(string(raw), "|")
	if !ok {
		return cursor{}, errBadCursor
	}
	n, err := strconv.ParseInt(score, 10, 64)
	if err != nil {
		return cursor{}, errBadCursor
	}
	u, err := uuid.Parse(id)
	if err != nil {
		return cursor{}, errBadCursor
	}
	return cursor{score: n, id: u}, nil
}

// after reports whether r comes after c in the list order (score
// descending, then id ascending).
func (c cursor) after(r domain.Recommendation) bool {
	s := cents(r.Score)
	return s < c.score || (s == c.score && strings.Compare(r.ID.String(), c.id.String()) > 0)
}

// List returns a page of the caller's recommendations (FR-601–FR-607). The
// cached list is regenerated first when it is stale (ADR-0025 §5);
// otherwise the cached jobs are checked against Job so closed and applied
// jobs are left out (§6).
func (s *Service) List(ctx context.Context, a domain.Actor, q Query) (Page, error) {
	if err := seekerOnly(a); err != nil {
		return Page{}, err
	}
	var after *cursor
	if q.Cursor != "" {
		c, err := decodeCursor(q.Cursor)
		if err != nil {
			return Page{}, err
		}
		after = &c
	}
	q.Limit = min(max(q.Limit, 1), domain.RecommendationMaxLimit)

	// The stored run and the profile are independent reads: fetch the
	// profile (a gRPC call) while the run is read.
	type profileResult struct {
		p   Profile
		err error
	}
	pc := make(chan profileResult, 1)
	go func() {
		p, err := s.d.Profiles.Profile(ctx, a.UserID)
		pc <- profileResult{p, err}
	}()
	run, found, err := s.d.Store.Run(ctx, a.UserID)
	pr := <-pc
	if err != nil {
		return Page{}, err
	}
	profile, perr := pr.p, pr.err
	switch {
	case perr != nil && !found:
		return Page{}, perr
	case perr != nil:
		s.d.Logger.WarnContext(ctx, "recommendations: profile unavailable, serving the stored list", "error", perr.Error())
	case !profile.Exists:
		return Page{Items: []View{}, Limit: q.Limit}, nil
	}

	// A continuation page (cursor) never regenerates: new rows would get new
	// ids and scores and the cursor would skip or repeat jobs. It is served
	// from the stored list, checked for liveness.
	//
	// A new or changed profile regenerates before answering. A list that is
	// only old or invalidated by a new job is served as stored (checked for
	// liveness) and regenerated in the background, so the read stays fast
	// (stale-while-revalidate, ADR-0025 §5).
	fresh, background := false, false
	var hash string
	if perr == nil && after == nil {
		hash = ProfileHash(profile)
		now := s.d.Clock()
		stale := run.Invalidated || now.Sub(run.GeneratedAt) >= domain.RecommendationMaxAge
		switch {
		case found && run.ProfileHash == hash && stale:
			background = true
		case !found || run.ProfileHash != hash:
			err := s.regenerate(ctx, a.UserID, profile, hash)
			switch {
			case err == nil:
				fresh = true
			case errors.Is(err, domain.ErrUnavailable) && found:
				s.d.Logger.WarnContext(ctx, "recommendations: regeneration failed, serving the stored list", "error", err.Error())
			default:
				return Page{}, err
			}
		}
	}

	recs, err := s.d.Store.List(ctx, a.UserID)
	if err != nil {
		return Page{}, err
	}
	if !fresh {
		if recs, err = s.live(ctx, a.UserID, recs); err != nil {
			return Page{}, err
		}
	}
	out := s.page(ctx, recs, q, after)
	if background {
		s.refresh(ctx, a.UserID, profile, hash)
	}
	return out, nil
}

// refresh regenerates a seeker's list in the background, at most once at a
// time per seeker. The work outlives the request: it runs on the service's
// lifecycle context (Deps.Async) with its own deadline.
func (s *Service) refresh(ctx context.Context, user uuid.UUID, p Profile, hash string) {
	if _, busy := s.inflight.LoadOrStore(user, struct{}{}); busy {
		return
	}
	s.d.Async(func(base context.Context) {
		defer s.inflight.Delete(user)
		// A panic here is outside any request's recover middleware: log it
		// instead of crashing the service.
		defer func() {
			if r := recover(); r != nil {
				s.d.Logger.ErrorContext(ctx, "recommendations: background regeneration panicked", "panic", fmt.Sprint(r))
			}
		}()
		rctx, cancel := context.WithTimeout(base, backgroundTimeout)
		defer cancel()
		if err := s.regenerate(rctx, user, p, hash); err != nil {
			s.d.Logger.WarnContext(rctx, "recommendations: background regeneration failed", "error", err.Error())
		}
	})
}

// live drops the cached jobs that are no longer active or were applied to
// since the generation, deletes them from the cache and refreshes the
// title and slug.
func (s *Service) live(ctx context.Context, user uuid.UUID, recs []domain.Recommendation) ([]domain.Recommendation, error) {
	if len(recs) == 0 {
		return recs, nil
	}
	ids := make([]uuid.UUID, len(recs))
	for i, r := range recs {
		ids[i] = r.JobID
	}
	states, err := s.d.Jobs.LiveJobs(ctx, ids)
	if err != nil {
		return nil, err
	}
	applied, err := s.d.Jobs.AppliedJobIDs(ctx, user)
	if err != nil {
		return nil, err
	}
	out := recs[:0:0]
	var gone []uuid.UUID
	for _, r := range recs {
		st, ok := states[r.JobID]
		if !ok || st.Status != JobStatusActive || applied[r.JobID] {
			gone = append(gone, r.ID)
			continue
		}
		r.Job.Title, r.Job.Slug = st.Title, st.Slug
		out = append(out, r)
	}
	if err := s.d.Store.Delete(ctx, user, gone); err != nil {
		s.d.Logger.WarnContext(ctx, "recommendations: dropping stale rows failed", "error", err.Error())
	}
	return out, nil
}

// page filters by minimum score, applies the cursor and the limit, and
// renders the views.
func (s *Service) page(ctx context.Context, recs []domain.Recommendation, q Query, after *cursor) Page {
	minimum := cents(q.MinScore)
	var picked []domain.Recommendation
	more := false
	for _, r := range recs {
		if cents(r.Score) < minimum || (after != nil && !after.after(r)) {
			continue
		}
		if len(picked) == q.Limit {
			more = true
			break
		}
		picked = append(picked, r)
	}
	p := Page{Items: make([]View, len(picked)), HasMore: more, Limit: q.Limit}
	for i, r := range picked {
		v := View{Recommendation: r, ReasonTexts: make([]string, 0, len(r.Reasons))}
		for _, reason := range r.Reasons {
			if t := RenderReason(reason, q.Lang); t != "" {
				v.ReasonTexts = append(v.ReasonTexts, t)
			}
		}
		if key := r.Job.Organization.LogoKey; key != "" {
			url, err := s.d.Logos.URL(ctx, key)
			if err != nil {
				s.d.Logger.WarnContext(ctx, "recommendations: logo presign failed", "error", err.Error())
			}
			v.LogoURL = url
		}
		p.Items[i] = v
	}
	if more {
		p.NextCursor = encodeCursor(picked[len(picked)-1])
	}
	return p
}

type candidate struct {
	job   Job
	match Match
	score float64
}

// regenerate scores the active jobs and replaces the cached list
// (ADR-0025 §1–§5, §7).
func (s *Service) regenerate(ctx context.Context, user uuid.UUID, p Profile, hash string) error {
	now := s.d.Clock().UTC().Truncate(time.Microsecond)
	jobs, err := s.d.Jobs.ActiveJobs(ctx, s.d.MaxJobs, p.Campuses)
	if err != nil {
		return err
	}
	applied, err := s.d.Jobs.AppliedJobIDs(ctx, user)
	if err != nil {
		return err
	}
	dismissed, err := s.d.Store.DismissedJobIDs(ctx, user)
	if err != nil {
		return err
	}
	active := make(map[uuid.UUID]bool, len(jobs))
	for _, j := range jobs {
		active[j.ID] = true
	}
	hidden := make(map[uuid.UUID]bool, len(dismissed))
	var drop []uuid.UUID
	for _, id := range dismissed {
		hidden[id] = true
		// A capped scan does not prove a job is gone: an older active job
		// outside the window may come back into it, so its dismissal stays.
		if !active[id] && len(jobs) < s.d.MaxJobs {
			drop = append(drop, id)
		}
	}

	var cands []candidate
	for _, j := range jobs {
		// Job filters campus-only jobs by the campuses asked for; the check
		// here keeps a stray one from reaching a seeker of another campus.
		if applied[j.ID] || hidden[j.ID] ||
			(j.Visibility == domain.VisibilityCampusOnly && !slices.Contains(p.Campuses, j.AudienceOrgID)) {
			continue
		}
		m := Score(p, j, now)
		if m.Rule > 0 {
			cands = append(cands, candidate{job: j, match: m, score: m.Rule})
		}
	}
	byScore := func(a, b candidate) int {
		if c := cmp.Compare(b.score, a.score); c != 0 {
			return c
		}
		return strings.Compare(a.job.ID.String(), b.job.ID.String())
	}
	slices.SortFunc(cands, byScore)
	cands = cands[:min(len(cands), domain.RecommendationKeep+semanticCandidates)]

	names, err := s.skillNames(ctx, p, cands)
	if err != nil {
		return err
	}
	s.assist(ctx, p, cands, names)
	slices.SortFunc(cands, byScore)

	orgIDs := []uuid.UUID{}
	for _, c := range cands {
		if !slices.Contains(orgIDs, c.job.OrganizationID) {
			orgIDs = append(orgIDs, c.job.OrganizationID)
		}
	}
	orgs, err := s.d.Jobs.Organizations(ctx, orgIDs)
	if err != nil {
		return err
	}
	recs := make([]domain.Recommendation, 0, domain.RecommendationKeep)
	for _, c := range cands {
		org, ok := orgs[c.job.OrganizationID]
		if !ok || len(recs) == domain.RecommendationKeep {
			continue
		}
		id, err := uuid.NewV7()
		if err != nil {
			return err
		}
		gaps := make([]string, 0, len(c.match.GapSkillIDs))
		for _, g := range c.match.GapSkillIDs {
			if n, ok := names[g]; ok {
				gaps = append(gaps, n)
			}
		}
		recs = append(recs, domain.Recommendation{
			ID: id, UserID: user, JobID: c.job.ID, Score: round2(c.score), Reasons: c.match.Reasons,
			MatchedSkills: c.match.MatchedSkills, GapSkills: gaps, GeneratedAt: now,
			Job: domain.JobSnapshot{
				Slug: c.job.Slug, Title: c.job.Title, EmploymentType: c.job.EmploymentType, ExperienceLevel: c.job.ExperienceLevel,
				City: c.job.City, Province: c.job.Province, IsRemote: c.job.IsRemote, Visibility: visibilityOf(c.job),
				SalaryMin: c.job.SalaryMin, SalaryMax: c.job.SalaryMax, Organization: org,
			},
		})
	}
	run := domain.RecommendationRun{UserID: user, ProfileHash: hash, GeneratedAt: now, CampusIDs: p.Campuses}
	return s.d.Store.Replace(ctx, run, recs, drop)
}

func visibilityOf(j Job) string {
	if j.Visibility == "" {
		return domain.VisibilityPublic
	}
	return j.Visibility
}

// skillNames names every skill of the candidates: profile skills by their
// own name, the rest through User.
func (s *Service) skillNames(ctx context.Context, p Profile, cands []candidate) (map[uuid.UUID]string, error) {
	names := make(map[uuid.UUID]string, len(p.Skills))
	for _, sk := range p.Skills {
		names[sk.ID] = sk.Name
	}
	var missing []uuid.UUID
	for _, c := range cands {
		for _, id := range slices.Concat(c.job.RequiredSkills, c.job.NiceSkills) {
			if _, ok := names[id]; !ok && !slices.Contains(missing, id) {
				missing = append(missing, id)
			}
		}
	}
	if len(missing) == 0 {
		return names, nil
	}
	found, err := s.d.Skills.Names(ctx, missing)
	if err != nil {
		return nil, err
	}
	maps.Copy(names, found)
	return names, nil
}

// assist lets the LLM rate the best candidates and blends the relevance
// into their score (FR-607, ADR-0025 §3). Any LLM failure keeps the rule
// scores.
func (s *Service) assist(ctx context.Context, p Profile, cands []candidate, names map[uuid.UUID]string) {
	top := cands[:min(len(cands), semanticCandidates)]
	if len(top) == 0 {
		return
	}
	jobs := make([]Job, len(top))
	for i, c := range top {
		jobs[i] = c.job
	}
	prompt, err := JobMatchPrompt(p, jobs, names)
	if err != nil {
		s.d.Logger.WarnContext(ctx, "recommendations: semantic prompt failed", "error", err.Error())
		return
	}
	// The assist is optional: it gets its own short deadline so a slow
	// provider cannot hold the page.
	actx, cancel := context.WithTimeout(ctx, s.d.SemanticTimeout)
	defer cancel()
	raw, err := s.d.LLM.Generate(actx, prompt)
	if err != nil {
		s.d.Logger.WarnContext(ctx, "recommendations: semantic assist unavailable, using rule scores", "error", err.Error())
		return
	}
	rel, err := parseRelevance(raw, jobs)
	if err != nil {
		s.d.Logger.WarnContext(ctx, "recommendations: semantic answer unreadable, using rule scores", "error", err.Error())
		return
	}
	for i := range top {
		r, ok := rel[top[i].job.ID]
		if !ok {
			continue
		}
		top[i].score = min(100, semanticRuleShare*top[i].match.Rule+semanticLLMShare*float64(r))
		if r >= semanticReasonMin {
			top[i].match.Reasons = append(top[i].match.Reasons, domain.Reason{Kind: domain.ReasonSemantic})
		}
	}
}

// Dismiss hides one of the caller's recommendations (FR-605); its job is
// never recommended again. Dismissing twice is not an error.
func (s *Service) Dismiss(ctx context.Context, a domain.Actor, id uuid.UUID) error {
	if err := seekerOnly(a); err != nil {
		return err
	}
	return s.d.Store.Dismiss(ctx, a.UserID, id)
}

// PurgeDismissed deletes the dismissed rows older than before whose job is
// no longer active (ERD §15.3, ADR-0025 §10). A dismissal of a job that is
// still active is kept, so the job never comes back (FR-605). It returns
// how many rows were deleted.
func (s *Service) PurgeDismissed(ctx context.Context, before time.Time) (int, error) {
	deleted := 0
	after := uuid.Nil
	for {
		rows, err := s.d.Store.OldDismissed(ctx, before, after, purgeBatch)
		if err != nil || len(rows) == 0 {
			return deleted, err
		}
		after = rows[len(rows)-1].ID
		ids := make([]uuid.UUID, 0, len(rows))
		for _, r := range rows {
			if !slices.Contains(ids, r.JobID) {
				ids = append(ids, r.JobID)
			}
		}
		states, err := s.d.Jobs.LiveJobs(ctx, ids)
		if err != nil {
			return deleted, err
		}
		var gone []uuid.UUID
		for _, r := range rows {
			if st, ok := states[r.JobID]; !ok || st.Status != JobStatusActive {
				gone = append(gone, r.ID)
			}
		}
		if err := s.d.Store.DeleteDismissed(ctx, gone); err != nil {
			return deleted, err
		}
		deleted += len(gone)
		if len(rows) < purgeBatch {
			return deleted, nil
		}
	}
}
