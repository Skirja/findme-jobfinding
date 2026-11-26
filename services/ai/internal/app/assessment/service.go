package assessment

import (
	"cmp"
	"context"
	"errors"
	"log/slog"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/Skirja/findme-jobfinding/packages/go-kit/outbox"
	"github.com/Skirja/findme-jobfinding/services/ai/internal/domain"
)

// pendingBatch caps the badges one verification retry handles.
const pendingBatch = 100

// startRetries bounds the re-reads when a concurrent request changed the
// assessment while its questions were generated.
const startRetries = 3

// Service runs the skill assessments.
type Service struct {
	cfg Config
	d   Deps
}

// New builds a Service.
func New(cfg Config, d Deps) *Service {
	if d.Clock == nil {
		d.Clock = time.Now
	}
	if d.Logger == nil {
		d.Logger = slog.Default()
	}
	return &Service{cfg: cfg, d: d}
}

// View is an assessment with its skill.
type View struct {
	domain.Assessment
	Skill domain.SkillInfo
	// ActiveExpiresAt is the end of the open session and ActiveRemaining
	// its seconds left at the server time of the response; both nil when no
	// session is open.
	ActiveExpiresAt *time.Time
	ActiveRemaining *int
	// DurationSeconds is the length of a session, QuestionCount its number
	// of questions and PassScore the lowest passing score, so the seeker
	// sees them before a start (U4).
	DurationSeconds int
	QuestionCount   int
	PassScore       int
}

// SessionView is an open session; the transport never returns the correct
// indexes of its questions.
type SessionView struct {
	AssessmentID     uuid.UUID
	SessionID        uuid.UUID
	Questions        []domain.Question
	TimeLimitMinutes int
	StartedAt        time.Time
	ExpiresAt        time.Time
	// RemainingSeconds is the time left until ExpiresAt at the server time
	// of the response, in whole seconds rounded up, never negative.
	RemainingSeconds int
	AttemptsUsed     int
	MaxAttempts      int
}

// BadgeView is a badge with its skill.
type BadgeView struct {
	domain.Badge
	Skill domain.SkillInfo
}

// Result is a graded submission (FR-633–FR-635).
type Result struct {
	AssessmentID  uuid.UUID
	Score         int
	Passed        bool
	PassScore     int
	CorrectCount  int
	QuestionCount int
	// BadgeIssued is true only on the submission that issued Badge.
	BadgeIssued   bool
	Badge         *BadgeView
	SkillVerified bool
	AttemptsUsed  int
	MaxAttempts   int
}

// badgeIssuedEvent is the data of findme.skill.badge_issued.v1.
type badgeIssuedEvent struct {
	UserID   uuid.UUID `json:"user_id"`
	SkillID  uuid.UUID `json:"skill_id"`
	BadgeID  uuid.UUID `json:"badge_id"`
	Score    int       `json:"score"`
	IssuedAt time.Time `json:"issued_at"`
}

func seekerOnly(a domain.Actor) error {
	if a.Role != domain.RoleSeeker {
		return domain.ErrRoleNotAllowed
	}
	return nil
}

func (s *Service) now() time.Time { return s.d.Clock().UTC().Truncate(time.Microsecond) }

// List returns one assessment per skill on the caller's profile, ordered by
// skill name, creating the missing ones (FR-631, ADR-0026 §1). skillID
// narrows the list to that skill. A passed assessment whose profile skill
// is not verified any more is verified again (FR-635).
func (s *Service) List(ctx context.Context, a domain.Actor, skillID *uuid.UUID) ([]View, error) {
	if err := seekerOnly(a); err != nil {
		return nil, err
	}
	skills, err := s.d.Profiles.ProfileSkills(ctx, a.UserID)
	if err != nil {
		return nil, err
	}
	byID := map[uuid.UUID]domain.SkillInfo{}
	var keep []domain.SkillInfo
	for _, sk := range skills {
		if _, dup := byID[sk.ID]; dup || (skillID != nil && sk.ID != *skillID) {
			continue
		}
		sk.Name = clip(sk.Name, maxTitleLen)
		byID[sk.ID] = sk
		keep = append(keep, sk)
	}
	if len(keep) == 0 {
		return []View{}, nil
	}
	if err := s.d.Store.UpsertAssessments(ctx, a.UserID, keep); err != nil {
		return nil, err
	}
	ids := make([]uuid.UUID, len(keep))
	for i, sk := range keep {
		ids[i] = sk.ID
	}
	rows, err := s.d.Store.ListAssessments(ctx, a.UserID, ids)
	if err != nil {
		return nil, err
	}
	now := s.now()
	out := make([]View, 0, len(rows))
	for _, r := range rows {
		if r.Passed && !byID[r.SkillID].Verified {
			s.reverify(ctx, r)
		}
		v := View{
			Assessment: r, Skill: byID[r.SkillID], DurationSeconds: s.cfg.TimeLimitMinutes * 60,
			QuestionCount: domain.AssessmentQuestionCount, PassScore: s.cfg.PassScore,
		}
		if r.OpenAt(now) {
			left := remainingSeconds(*r.ExpiresAt, now)
			v.ActiveExpiresAt, v.ActiveRemaining = r.ExpiresAt, &left
		}
		out = append(out, v)
	}
	slices.SortFunc(out, func(x, y View) int {
		if c := cmp.Compare(strings.ToLower(x.Skill.Name), strings.ToLower(y.Skill.Name)); c != 0 {
			return c
		}
		return cmp.Compare(x.ID.String(), y.ID.String())
	})
	return out, nil
}

// reverify hands a passed assessment back to the verification worker when
// the profile shows its skill unverified while its badge is verified or
// skill_missing: the seeker removed and re-added the skill, which cleared
// the verification and deleted its ledger row, so the idempotency key
// assessment:<id> is free again (ADR-0026 §6–§7). It only marks the badge
// pending, so the listing never waits for User; the 1-minute worker asks
// User again. A pending badge is already the worker's and a failed one is
// final. It outlives a cancelled request; failures only log.
func (s *Service) reverify(ctx context.Context, a domain.Assessment) {
	ctx = context.WithoutCancel(ctx)
	b, err := s.d.Store.AssessmentBadge(ctx, a.UserID, a.ID)
	if errors.Is(err, domain.ErrNotFound) {
		return
	}
	if err != nil {
		s.d.Logger.WarnContext(ctx, "badge of a passed assessment unavailable", "assessment_id", a.ID.String(), "error", err.Error())
		return
	}
	if b.Verification != domain.VerificationVerified && b.Verification != domain.VerificationSkillMissing {
		return
	}
	if err := s.d.Store.SetBadgeVerification(ctx, b.ID, domain.VerificationPending); err != nil {
		s.d.Logger.WarnContext(ctx, "badge not marked for re-verification", "badge_id", b.ID.String(), "error", err.Error())
	}
}

// remainingSeconds is the time left until expires at now in whole
// seconds, rounded up and never negative.
func remainingSeconds(expires, now time.Time) int {
	d := expires.Sub(now)
	if d <= 0 {
		return 0
	}
	return int((d + time.Second - 1) / time.Second)
}

func (s *Service) sessionView(a domain.Assessment, now time.Time) SessionView {
	return SessionView{
		AssessmentID: a.ID, SessionID: *a.SessionID, Questions: a.Questions, TimeLimitMinutes: s.cfg.TimeLimitMinutes,
		StartedAt: *a.StartedAt, ExpiresAt: *a.ExpiresAt, RemainingSeconds: remainingSeconds(*a.ExpiresAt, now),
		AttemptsUsed: a.AttemptsUsed, MaxAttempts: a.MaxAttempts,
	}
}

// startable returns the open session of a, or why no session can start.
func startable(a domain.Assessment, now time.Time) (open bool, err error) {
	switch {
	case a.Passed:
		return false, domain.ErrAssessmentPassed
	case a.OpenAt(now):
		return true, nil
	case a.AttemptsUsed >= a.MaxAttempts:
		return false, domain.ErrMaxAttempts
	}
	return false, nil
}

// Start opens a timed session of 10 generated questions (FR-632, FR-636,
// ADR-0026 §2–§3). An open session is returned again without using an
// attempt; an LLM failure uses none either.
func (s *Service) Start(ctx context.Context, a domain.Actor, id uuid.UUID, lang domain.Language) (SessionView, error) {
	if err := seekerOnly(a); err != nil {
		return SessionView{}, err
	}
	for range startRetries {
		as, err := s.d.Store.GetAssessment(ctx, a.UserID, id)
		if err != nil {
			return SessionView{}, err
		}
		now := s.now()
		open, err := startable(as, now)
		if err != nil {
			return SessionView{}, err
		}
		if open {
			return s.sessionView(as, now), nil
		}
		p, err := questionsPrompt(as.ID, as.Title, as.AttemptsUsed+1, lang)
		if err != nil {
			return SessionView{}, err
		}
		raw, err := s.d.LLM.Generate(ctx, p)
		if err != nil {
			return SessionView{}, err
		}
		questions, err := parseQuestions(raw)
		if err != nil {
			return SessionView{}, err
		}
		sid, err := uuid.NewV7()
		if err != nil {
			return SessionView{}, err
		}
		now = s.now()
		sess := Session{
			AssessmentID: as.ID, UserID: a.UserID, SessionID: sid, Questions: questions, StartedAt: now,
			ExpiresAt: now.Add(time.Duration(s.cfg.TimeLimitMinutes) * time.Minute), AttemptsBefore: as.AttemptsUsed, Now: now,
		}
		ok, err := s.d.Store.OpenSession(ctx, sess)
		if err != nil {
			return SessionView{}, err
		}
		if ok {
			as.SessionID, as.Questions, as.StartedAt, as.ExpiresAt = &sid, questions, &sess.StartedAt, &sess.ExpiresAt
			as.AttemptsUsed++
			return s.sessionView(as, s.now()), nil
		}
		// Another request opened a session or used an attempt meanwhile:
		// decide again from the stored state.
	}
	return SessionView{}, domain.ErrSessionNotActive
}

// grade validates the answers and counts the correct ones. An unknown
// question id or an option index out of range is a field error.
func grade(questions []domain.Question, answers map[string]int) (int, error) {
	byID := make(map[string]domain.Question, len(questions))
	for _, q := range questions {
		byID[q.ID] = q
	}
	keys := make([]string, 0, len(answers))
	for k := range answers {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	correct := 0
	for _, k := range keys {
		q, ok := byID[k]
		if !ok || answers[k] < 0 || answers[k] >= len(q.Options) {
			return 0, &domain.FieldError{Field: "answers." + k, Code: domain.CodeInvalid}
		}
		if answers[k] == q.Correct {
			correct++
		}
	}
	return correct, nil
}

// score is round(100 × correct / total), halves up.
func score(correct, total int) int {
	if total <= 0 {
		return 0
	}
	return (200*correct + total) / (2 * total)
}

// Submit grades the open session (FR-633–FR-636, ADR-0026 §3–§4, §6). A
// pass stores the badge and its event with the grade, then asks User to
// verify the profile skill.
func (s *Service) Submit(ctx context.Context, a domain.Actor, id, sessionID uuid.UUID, answers map[string]int) (Result, error) {
	if err := seekerOnly(a); err != nil {
		return Result{}, err
	}
	as, err := s.d.Store.GetAssessment(ctx, a.UserID, id)
	if err != nil {
		return Result{}, err
	}
	if as.SessionID == nil || *as.SessionID != sessionID || as.ExpiresAt == nil {
		return Result{}, domain.ErrSessionNotActive
	}
	now := s.now()
	if now.After(as.ExpiresAt.Add(domain.AssessmentGrace)) {
		ok, err := s.d.Store.ExpireSession(ctx, a.UserID, id, sessionID, now)
		if err != nil {
			return Result{}, err
		}
		if !ok {
			return Result{}, domain.ErrSessionNotActive
		}
		return Result{}, domain.ErrTimeExpired
	}
	correct, err := grade(as.Questions, answers)
	if err != nil {
		return Result{}, err
	}
	res := Result{
		AssessmentID: as.ID, CorrectCount: correct, QuestionCount: len(as.Questions),
		Score: score(correct, len(as.Questions)), PassScore: s.cfg.PassScore,
	}
	res.Passed = res.Score >= s.cfg.PassScore
	var (
		badge *domain.Badge
		ev    *outbox.Event
	)
	if res.Passed {
		bid, err := uuid.NewV7()
		if err != nil {
			return Result{}, err
		}
		badge = &domain.Badge{
			ID: bid, AssessmentID: as.ID, UserID: a.UserID, SkillID: as.SkillID, Score: res.Score,
			Verification: domain.VerificationPending, IssuedAt: now, Title: as.Title,
		}
		ev = &outbox.Event{
			Subject: SubjectBadgeIssued, AggregateType: "skill_badge", AggregateID: bid,
			Data: badgeIssuedEvent{UserID: a.UserID, SkillID: as.SkillID, BadgeID: bid, Score: res.Score, IssuedAt: now},
		}
	}
	att, ok, err := s.d.Store.SaveGrade(ctx, Grade{
		AssessmentID: as.ID, UserID: a.UserID, SessionID: sessionID, Score: res.Score, Passed: res.Passed, CompletedAt: now,
	}, badge, ev)
	if err != nil {
		return Result{}, err
	}
	if !ok {
		return Result{}, domain.ErrSessionNotActive
	}
	res.AttemptsUsed, res.MaxAttempts = att.Used, att.Max
	if badge == nil {
		return res, nil
	}
	// The verification outlives a cancelled request; the adapter bounds it.
	badge.Verification = s.verify(context.WithoutCancel(ctx), *badge)
	bv := &BadgeView{Badge: *badge, Skill: s.skillOf(ctx, *badge)}
	res.BadgeIssued, res.Badge, res.SkillVerified = true, bv, badge.Verification == domain.VerificationVerified
	return res, nil
}

// skillOf names the skill of one badge; without User it falls back to the
// assessment title.
func (s *Service) skillOf(ctx context.Context, b domain.Badge) domain.SkillInfo {
	names, err := s.d.Skills.Lookup(ctx, []uuid.UUID{b.SkillID})
	if err != nil {
		s.d.Logger.WarnContext(ctx, "skill name unavailable for badge", "error", err.Error())
	}
	if sk, ok := names[b.SkillID]; ok {
		return sk
	}
	return domain.SkillInfo{ID: b.SkillID, Name: b.Title}
}

// verify asks User to verify the badge's profile skill and stores the
// outcome: verified, skill_missing (NotFound, final), failed (a
// non-retryable refusal, final) or pending (retried by the worker).
func (s *Service) verify(ctx context.Context, b domain.Badge) domain.VerificationStatus {
	err := s.d.Verifier.MarkSkillVerified(ctx, Verification{
		UserID: b.UserID, SkillID: b.SkillID, AssessmentID: b.AssessmentID, Score: b.Score,
		IdempotencyKey: "assessment:" + b.AssessmentID.String(),
	})
	st := domain.VerificationVerified
	switch {
	case err == nil:
	case errors.Is(err, domain.ErrNotFound):
		st = domain.VerificationSkillMissing
	case errors.Is(err, domain.ErrVerificationRejected):
		st = domain.VerificationFailed
		s.d.Logger.ErrorContext(ctx, "skill verification rejected, not retried", "badge_id", b.ID.String(), "error", err.Error())
	default:
		s.d.Logger.WarnContext(ctx, "skill verification failed, will retry", "badge_id", b.ID.String(), "error", err.Error())
		// A settled badge verified again goes back to the retry worker.
		if b.Verification != domain.VerificationPending {
			if err := s.d.Store.SetBadgeVerification(ctx, b.ID, domain.VerificationPending); err != nil {
				s.d.Logger.WarnContext(ctx, "badge not marked pending", "badge_id", b.ID.String(), "error", err.Error())
			}
		}
		return domain.VerificationPending
	}
	if err := s.d.Store.SetBadgeVerification(ctx, b.ID, st); err != nil {
		s.d.Logger.WarnContext(ctx, "skill verification not stored, will retry", "badge_id", b.ID.String(), "error", err.Error())
		return domain.VerificationPending
	}
	return st
}

// RetryVerifications retries the pending badge verifications (ADR-0026 §6)
// and returns how many were settled.
func (s *Service) RetryVerifications(ctx context.Context) (int, error) {
	badges, err := s.d.Store.PendingBadges(ctx, pendingBatch)
	if err != nil {
		return 0, err
	}
	n := 0
	// Stop early when the service stops; the rest waits for the next run.
	for i := 0; i < len(badges) && ctx.Err() == nil; i++ {
		if s.verify(ctx, badges[i]) != domain.VerificationPending {
			n++
		}
	}
	return n, nil
}

// Badges lists the caller's badges, newest first (FR-637).
func (s *Service) Badges(ctx context.Context, a domain.Actor) ([]BadgeView, error) {
	if err := seekerOnly(a); err != nil {
		return nil, err
	}
	badges, err := s.d.Store.ListBadges(ctx, a.UserID)
	if err != nil {
		return nil, err
	}
	if len(badges) == 0 {
		return []BadgeView{}, nil
	}
	ids := make([]uuid.UUID, 0, len(badges))
	for _, b := range badges {
		if !slices.Contains(ids, b.SkillID) {
			ids = append(ids, b.SkillID)
		}
	}
	names, err := s.d.Skills.Lookup(ctx, ids)
	if err != nil {
		return nil, err
	}
	out := make([]BadgeView, len(badges))
	for i, b := range badges {
		sk, ok := names[b.SkillID]
		if !ok {
			sk = domain.SkillInfo{ID: b.SkillID, Name: b.Title}
		}
		out[i] = BadgeView{Badge: b, Skill: sk}
	}
	return out, nil
}
