// Package assessmenttest holds in-memory fakes of the assessment ports
// (User profiles, skill names, the verifier and the store) for unit and
// transport tests.
package assessmenttest

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"slices"
	"sync"
	"time"

	"github.com/google/uuid"

	"github.com/Skirja/findme-jobfinding/packages/go-kit/outbox"
	"github.com/Skirja/findme-jobfinding/services/ai/internal/app/assessment"
	"github.com/Skirja/findme-jobfinding/services/ai/internal/domain"
)

// Users serves profile skills, skill names and verifications like User: a
// verification marks the profile skill verified, and removing a skill
// drops its verification with it.
type Users struct {
	mu     sync.Mutex
	skills map[uuid.UUID][]domain.SkillInfo
	master map[uuid.UUID]domain.SkillInfo
	err    error
	verErr error
	// Calls are the verification requests received, in order.
	Calls []assessment.Verification
	// FailVerifyOnCancel makes a verification with a cancelled context fail
	// like the gRPC adapter does.
	FailVerifyOnCancel bool
}

var (
	_ assessment.Profiles = (*Users)(nil)
	_ assessment.Skills   = (*Users)(nil)
	_ assessment.Verifier = (*Users)(nil)
)

// NewUsers builds an empty Users.
func NewUsers() *Users {
	return &Users{skills: map[uuid.UUID][]domain.SkillInfo{}, master: map[uuid.UUID]domain.SkillInfo{}}
}

// masterOf is a skill as the master list names it (never verified).
func masterOf(s domain.SkillInfo) domain.SkillInfo {
	s.Verified = false
	return s
}

// SetSkills puts the skills on a user's profile (with their Verified flag)
// and in the master list.
func (f *Users) SetSkills(u uuid.UUID, skills ...domain.SkillInfo) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.skills[u] = slices.Clone(skills)
	for _, s := range skills {
		f.master[s.ID] = masterOf(s)
	}
}

// AddSkill adds an unverified skill to the profile of u, as a seeker who
// adds a skill again after removing it.
func (f *Users) AddSkill(u uuid.UUID, skill domain.SkillInfo) {
	f.mu.Lock()
	defer f.mu.Unlock()
	skill.Verified = false
	f.skills[u] = append(f.skills[u], skill)
	f.master[skill.ID] = skill
}

// SkillVerified reports whether the skill on the profile of u is verified.
func (f *Users) SkillVerified(u, skill uuid.UUID) bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, s := range f.skills[u] {
		if s.ID == skill {
			return s.Verified
		}
	}
	return false
}

// Fail makes every profile and skill read return err (nil restores).
func (f *Users) Fail(err error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.err = err
}

// FailVerify makes every verification return err (nil restores).
func (f *Users) FailVerify(err error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.verErr = err
}

// RemoveSkill takes a skill off the profile of u with its verification: a
// verification of it is domain.ErrNotFound until it is added again.
func (f *Users) RemoveSkill(u, skill uuid.UUID) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.skills[u] = slices.DeleteFunc(f.skills[u], func(s domain.SkillInfo) bool { return s.ID == skill })
}

// VerifyCalls returns a copy of the verification requests.
func (f *Users) VerifyCalls() []assessment.Verification {
	f.mu.Lock()
	defer f.mu.Unlock()
	return slices.Clone(f.Calls)
}

// ProfileSkills implements assessment.Profiles.
func (f *Users) ProfileSkills(_ context.Context, u uuid.UUID) ([]domain.SkillInfo, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.err != nil {
		return nil, f.err
	}
	return slices.Clone(f.skills[u]), nil
}

// Lookup implements assessment.Skills.
func (f *Users) Lookup(_ context.Context, ids []uuid.UUID) (map[uuid.UUID]domain.SkillInfo, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.err != nil {
		return nil, f.err
	}
	out := map[uuid.UUID]domain.SkillInfo{}
	for _, id := range ids {
		if s, ok := f.master[id]; ok {
			out[id] = s
		}
	}
	return out, nil
}

// MarkSkillVerified implements assessment.Verifier: a skill that is not on
// the profile is domain.ErrNotFound, otherwise it becomes verified.
func (f *Users) MarkSkillVerified(ctx context.Context, v assessment.Verification) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.Calls = append(f.Calls, v)
	if f.verErr != nil {
		return f.verErr
	}
	if f.FailVerifyOnCancel && ctx.Err() != nil {
		return fmt.Errorf("%w: %w", domain.ErrUnavailable, ctx.Err())
	}
	i := slices.IndexFunc(f.skills[v.UserID], func(s domain.SkillInfo) bool { return s.ID == v.SkillID })
	if i < 0 {
		return domain.ErrNotFound
	}
	f.skills[v.UserID][i].Verified = true
	return nil
}

// errDuplicateBadge mirrors the UNIQUE (assessment_id) constraint.
var errDuplicateBadge = errors.New("assessmenttest: second badge for one assessment")

// Store is an in-memory assessment.Store with the conditional updates of
// the Postgres store.
type Store struct {
	mu          sync.Mutex
	assessments map[uuid.UUID]domain.Assessment
	badges      map[uuid.UUID]domain.Badge
	// Events are the outbox events stored with the badges.
	Events []outbox.Event
	// FailVerificationWrite makes SetBadgeVerification fail.
	FailVerificationWrite error
	// FailBadgeRead makes AssessmentBadge fail.
	FailBadgeRead error
}

var _ assessment.Store = (*Store)(nil)

// NewStore builds an empty Store.
func NewStore() *Store {
	return &Store{assessments: map[uuid.UUID]domain.Assessment{}, badges: map[uuid.UUID]domain.Badge{}}
}

// Assessment returns a stored assessment.
func (s *Store) Assessment(id uuid.UUID) domain.Assessment {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.assessments[id]
}

// Update changes a stored assessment in place.
func (s *Store) Update(id uuid.UUID, f func(*domain.Assessment)) {
	s.mu.Lock()
	defer s.mu.Unlock()
	a := s.assessments[id]
	f(&a)
	s.assessments[id] = a
}

// Badges returns every stored badge.
func (s *Store) Badges() []domain.Badge {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]domain.Badge, 0, len(s.badges))
	for _, b := range s.badges {
		out = append(out, b)
	}
	return out
}

// UpsertAssessments implements assessment.Store.
func (s *Store) UpsertAssessments(_ context.Context, u uuid.UUID, skills []domain.SkillInfo) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, sk := range skills {
		found := false
		for id, a := range s.assessments {
			if a.UserID == u && a.SkillID == sk.ID {
				a.Title = sk.Name
				s.assessments[id] = a
				found = true
			}
		}
		if !found {
			id := uuid.Must(uuid.NewV7())
			s.assessments[id] = domain.Assessment{
				ID: id, UserID: u, SkillID: sk.ID, Title: sk.Name, Questions: []domain.Question{}, MaxAttempts: 3,
			}
		}
	}
	return nil
}

// ListAssessments implements assessment.Store.
func (s *Store) ListAssessments(_ context.Context, u uuid.UUID, skillIDs []uuid.UUID) ([]domain.Assessment, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var out []domain.Assessment
	for _, a := range s.assessments {
		if a.UserID == u && slices.Contains(skillIDs, a.SkillID) {
			out = append(out, a)
		}
	}
	return out, nil
}

// GetAssessment implements assessment.Store.
func (s *Store) GetAssessment(_ context.Context, u, id uuid.UUID) (domain.Assessment, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	a, ok := s.assessments[id]
	if !ok || a.UserID != u {
		return domain.Assessment{}, domain.ErrNotFound
	}
	return a, nil
}

// OpenSession implements assessment.Store.
func (s *Store) OpenSession(_ context.Context, sess assessment.Session) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	a, ok := s.assessments[sess.AssessmentID]
	if !ok || a.UserID != sess.UserID || a.Passed || a.AttemptsUsed != sess.AttemptsBefore || a.AttemptsUsed >= a.MaxAttempts ||
		(a.SessionID != nil && a.ExpiresAt.After(sess.Now)) {
		return false, nil
	}
	sid, started, expires := sess.SessionID, sess.StartedAt, sess.ExpiresAt
	a.SessionID, a.Questions, a.StartedAt, a.ExpiresAt, a.CompletedAt = &sid, sess.Questions, &started, &expires, nil
	a.AttemptsUsed++
	s.assessments[a.ID] = a
	return true, nil
}

// ExpireSession implements assessment.Store.
func (s *Store) ExpireSession(_ context.Context, u, id, session uuid.UUID, at time.Time) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	a, ok := s.assessments[id]
	if !ok || a.UserID != u || a.SessionID == nil || *a.SessionID != session {
		return false, nil
	}
	a.SessionID, a.ExpiresAt, a.CompletedAt = nil, nil, &at
	s.assessments[id] = a
	return true, nil
}

// SaveGrade implements assessment.Store.
func (s *Store) SaveGrade(_ context.Context, g assessment.Grade, badge *domain.Badge, ev *outbox.Event) (assessment.Attempts, bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	a, ok := s.assessments[g.AssessmentID]
	if !ok || a.UserID != g.UserID || a.SessionID == nil || *a.SessionID != g.SessionID {
		return assessment.Attempts{}, false, nil
	}
	if badge != nil {
		for _, b := range s.badges {
			if b.AssessmentID == badge.AssessmentID {
				return assessment.Attempts{}, false, errDuplicateBadge
			}
		}
	}
	at, score := g.CompletedAt, g.Score
	best := score
	if a.BestScore != nil {
		best = max(best, *a.BestScore)
	}
	a.SessionID, a.ExpiresAt, a.CompletedAt, a.Score, a.BestScore, a.Passed = nil, nil, &at, &score, &best, g.Passed
	s.assessments[a.ID] = a
	if badge != nil {
		s.badges[badge.ID] = *badge
		if ev != nil {
			s.Events = append(s.Events, *ev)
		}
	}
	return assessment.Attempts{Used: a.AttemptsUsed, Max: a.MaxAttempts}, true, nil
}

// SetBadgeVerification implements assessment.Store.
func (s *Store) SetBadgeVerification(_ context.Context, id uuid.UUID, st domain.VerificationStatus) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.FailVerificationWrite != nil {
		return s.FailVerificationWrite
	}
	b, ok := s.badges[id]
	if !ok {
		return domain.ErrNotFound
	}
	b.Verification = st
	s.badges[id] = b
	return nil
}

// AssessmentBadge implements assessment.Store.
func (s *Store) AssessmentBadge(_ context.Context, u, assessmentID uuid.UUID) (domain.Badge, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.FailBadgeRead != nil {
		return domain.Badge{}, s.FailBadgeRead
	}
	for _, b := range s.badges {
		if b.AssessmentID == assessmentID && b.UserID == u {
			return b, nil
		}
	}
	return domain.Badge{}, domain.ErrNotFound
}

// SetVerification changes the verification status of a stored badge.
func (s *Store) SetVerification(id uuid.UUID, st domain.VerificationStatus) {
	s.mu.Lock()
	defer s.mu.Unlock()
	b := s.badges[id]
	b.Verification = st
	s.badges[id] = b
}

// PendingBadges implements assessment.Store.
func (s *Store) PendingBadges(_ context.Context, limit int) ([]domain.Badge, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var out []domain.Badge
	for _, b := range s.badges {
		if b.Verification == domain.VerificationPending {
			out = append(out, b)
		}
	}
	slices.SortFunc(out, func(x, y domain.Badge) int { return x.IssuedAt.Compare(y.IssuedAt) })
	return out[:min(len(out), limit)], nil
}

// ListBadges implements assessment.Store.
func (s *Store) ListBadges(_ context.Context, u uuid.UUID) ([]domain.Badge, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var out []domain.Badge
	for _, b := range s.badges {
		if b.UserID == u {
			b.Title = s.assessments[b.AssessmentID].Title
			out = append(out, b)
		}
	}
	slices.SortFunc(out, func(x, y domain.Badge) int {
		if c := y.IssuedAt.Compare(x.IssuedAt); c != 0 {
			return c
		}
		return cmp.Compare(y.ID.String(), x.ID.String())
	})
	return out, nil
}
