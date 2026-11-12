package profile

import (
	"context"
	"errors"
	"log/slog"
	"maps"
	"slices"
	"sync"
	"time"

	"github.com/google/uuid"

	"github.com/Skirja/findme-jobfinding/packages/go-kit/outbox"
	"github.com/Skirja/findme-jobfinding/services/user/internal/domain"
)

// SubjectSkillProfileUpdated is published whenever the skills of a profile
// or their verification change (API.md §14).
const SubjectSkillProfileUpdated = "findme.user.skill_profile_updated.v1"

// SubjectTalentProfileUpdated is published by every profile update of a
// seeker who is or was in the talent pool (API.md §14, ADR-0028).
const SubjectTalentProfileUpdated = "findme.user.talent_profile_updated.v1"

// Config holds the limits of the use cases.
type Config struct {
	// MaxItems caps each list on a profile (educations, experiences,
	// skills, resumes, portfolios).
	MaxItems int
	// MaxVideoCvs caps the video CVs of a profile.
	MaxVideoCvs int
	// UploadTTL is how long a presigned upload and its ticket live.
	UploadTTL time.Duration
	// ParseLease is how long a claimed resume parse is owned by a worker
	// before another worker may retry it.
	ParseLease time.Duration
	// ParseTimeout bounds one parse; a slower file fails with TIMEOUT so a
	// pathological document cannot stall the worker.
	ParseTimeout time.Duration
	// CampusNameTTL is how long a campus name read from Job is reused for
	// the badges and request lists (S10).
	CampusNameTTL time.Duration
}

// DefaultConfig returns the limits recorded in API.md §5.
func DefaultConfig() Config {
	return Config{
		MaxItems: 50, MaxVideoCvs: 5, UploadTTL: 10 * time.Minute, ParseLease: 2 * time.Minute, ParseTimeout: 30 * time.Second,
		CampusNameTTL: 10 * time.Minute,
	}
}

// Deps are the ports of the service.
type Deps struct {
	Store   Store
	Objects ObjectStore
	Tickets TicketStore
	Parser  ResumeParser
	// Campuses reads campus organizations and memberships from Job (S10).
	Campuses CampusDirectory
	Clock    func() time.Time
	Logger   *slog.Logger
	// Kick wakes the resume parse worker after a resume is queued.
	Kick func()
}

// Service implements the profile use cases.
type Service struct {
	cfg Config
	d   Deps

	mu        sync.Mutex
	nameCache map[uuid.UUID]cachedName
}

type cachedName struct {
	info CampusInfo
	exp  time.Time
}

// New builds the service.
func New(cfg Config, d Deps) *Service {
	if d.Clock == nil {
		d.Clock = time.Now
	}
	if d.Logger == nil {
		d.Logger = slog.New(slog.DiscardHandler)
	}
	if d.Kick == nil {
		d.Kick = func() {}
	}
	return &Service{cfg: cfg, d: d, nameCache: map[uuid.UUID]cachedName{}}
}

// Actor is the caller, from the verified access token.
type Actor struct {
	UserID uuid.UUID
	Role   domain.Role
}

func (s *Service) now() time.Time { return s.d.Clock().UTC() }

func newID() uuid.UUID { return uuid.Must(uuid.NewV7()) }

// Role sets of the endpoints (API.md §5, TDD §5.2).
var (
	profileOwners  = []domain.Role{domain.RoleSeeker, domain.RoleEmployer, domain.RoleCampus}
	seekerOnly     = []domain.Role{domain.RoleSeeker}
	profileReaders = []domain.Role{domain.RoleEmployer, domain.RoleCampus, domain.RoleAdmin}
)

func allow(a Actor, roles []domain.Role) error {
	if !slices.Contains(roles, a.Role) {
		return domain.ErrRoleNotAllowed
	}
	return nil
}

// profileErr turns a missing own profile into ErrProfileNotFound.
func profileErr(err error) error {
	if errors.Is(err, domain.ErrNotFound) {
		return domain.ErrProfileNotFound
	}
	return err
}

// counter loads the list sizes of a profile at most once per transaction.
// A use case that changes a list it has counted records the change with
// add, so the completeness refresh needs no second query.
type counter struct {
	tx        Tx
	profileID uuid.UUID
	c         domain.Counts
	loaded    bool
}

func (k *counter) get(ctx context.Context) (domain.Counts, error) {
	if !k.loaded {
		c, err := k.tx.Counts(ctx, k.profileID)
		if err != nil {
			return domain.Counts{}, err
		}
		k.c, k.loaded = c, true
	}
	return k.c, nil
}

// add applies a change to the loaded counts; without a load it does
// nothing, and the refresh queries the counts.
func (k *counter) add(f func(*domain.Counts)) {
	if k.loaded {
		f(&k.c)
	}
}

// mutate runs fn in a transaction on the caller's locked profile, then
// recomputes the completeness. Roles limit who may call it.
func (s *Service) mutate(ctx context.Context, a Actor, roles []domain.Role, fn func(ctx context.Context, tx Tx, p *domain.Profile, k *counter) error) error {
	if err := allow(a, roles); err != nil {
		return err
	}
	return s.d.Store.InTx(ctx, func(ctx context.Context, tx Tx) error {
		p, err := tx.LockProfile(ctx, a.UserID)
		if err != nil {
			return profileErr(err)
		}
		k := &counter{tx: tx, profileID: p.ID}
		if err := fn(ctx, tx, &p, k); err != nil {
			return err
		}
		if !k.loaded {
			// The use case did not count: a change it made (a delete, an
			// edit) may still move the score, so count now.
			if _, err := k.get(ctx); err != nil {
				return err
			}
		}
		return s.setCompleteness(ctx, tx, &p, k.c)
	})
}

// read runs fn in a transaction on the caller's profile.
func (s *Service) read(ctx context.Context, a Actor, roles []domain.Role, fn func(ctx context.Context, tx Tx, p domain.Profile) error) error {
	if err := allow(a, roles); err != nil {
		return err
	}
	return s.d.Store.InTx(ctx, func(ctx context.Context, tx Tx) error {
		p, err := tx.ProfileByUserID(ctx, a.UserID)
		if err != nil {
			return profileErr(err)
		}
		return fn(ctx, tx, p)
	})
}

func (s *Service) refreshCompleteness(ctx context.Context, tx Tx, p *domain.Profile) error {
	c, err := tx.Counts(ctx, p.ID)
	if err != nil {
		return err
	}
	return s.setCompleteness(ctx, tx, p, c)
}

// setCompleteness stores the score of p with the list sizes c.
func (s *Service) setCompleteness(ctx context.Context, tx Tx, p *domain.Profile, c domain.Counts) error {
	score := domain.Completeness(*p, c)
	if score == p.Completeness {
		return nil
	}
	p.Completeness = score
	return tx.SetCompleteness(ctx, p.ID, score)
}

// checkCap fails with ErrLimitReached when a list is full.
func checkCap(n, limit int) error {
	if n >= limit {
		return domain.ErrLimitReached
	}
	return nil
}

// skillProfileUpdated bumps the profile version and publishes the full
// skill set (findme.user.skill_profile_updated.v1).
func (s *Service) skillProfileUpdated(ctx context.Context, tx Tx, p *domain.Profile) error {
	version, err := tx.BumpProfileVersion(ctx, p.ID, s.now())
	if err != nil {
		return err
	}
	p.ProfileVersion = version
	all, verified, err := tx.SkillSet(ctx, p.ID)
	if err != nil {
		return err
	}
	return tx.AddEvent(ctx, outbox.Event{
		Subject:       SubjectSkillProfileUpdated,
		AggregateType: "user",
		AggregateID:   p.UserID,
		Data: map[string]any{
			"user_id":            p.UserID,
			"profile_version":    version,
			"skill_ids":          nonNil(all),
			"verified_skill_ids": nonNil(verified),
		},
	})
}

// talentFields is what findme.user.talent_profile_updated.v1 publishes of
// a profile (ADR-0028): nil for other roles, the opt-in alone with empty
// display fields for a seeker outside the pool.
func talentFields(p domain.Profile) map[string]any {
	if p.Role != domain.RoleSeeker {
		return nil
	}
	data := map[string]any{
		"discoverable":      p.Preferences.TalentPool,
		"full_name":         "",
		"headline":          (*string)(nil),
		"location_city":     (*string)(nil),
		"employment_types":  []string{},
		"experience_levels": []string{},
	}
	if p.Preferences.TalentPool {
		data["full_name"] = p.FullName
		data["headline"] = p.Headline
		data["location_city"] = p.LocationCity
		data["employment_types"] = nonNil(slices.Clone(p.Preferences.EmploymentType))
		data["experience_levels"] = nonNil(slices.Clone(p.Preferences.ExperienceLevel))
	}
	return data
}

// talentProfileUpdated bumps the profile version and publishes the
// seeker's talent pool data (findme.user.talent_profile_updated.v1). A
// seeker who left the pool is published with discoverable false and empty
// display fields, so Job forgets them.
func (s *Service) talentProfileUpdated(ctx context.Context, tx Tx, p *domain.Profile, fields map[string]any) error {
	version, err := tx.BumpProfileVersion(ctx, p.ID, p.UpdatedAt)
	if err != nil {
		return err
	}
	p.ProfileVersion = version
	data := maps.Clone(fields)
	data["user_id"] = p.UserID
	data["profile_version"] = version
	return tx.AddEvent(ctx, outbox.Event{
		Subject: SubjectTalentProfileUpdated, AggregateType: "user", AggregateID: p.UserID, Data: data,
	})
}

func nonNil[T any](s []T) []T {
	if s == nil {
		return []T{}
	}
	return s
}
