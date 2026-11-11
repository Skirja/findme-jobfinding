package saved

import (
	"context"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/Skirja/findme-jobfinding/services/job/internal/domain"
)

// SaveJob bookmarks a job whose public page exists (FR-351). It is
// idempotent: a job already saved keeps its first save time and created is
// false.
func (s *Service) SaveJob(ctx context.Context, a Actor, jobID uuid.UUID) (savedAt time.Time, created bool, err error) {
	if err := seeker(a); err != nil {
		return time.Time{}, false, err
	}
	var audience *uuid.UUID
	err = s.d.Store.InTx(ctx, func(ctx context.Context, tx Tx) error {
		var err error
		audience, err = tx.SavableJob(ctx, jobID)
		return err
	})
	if err != nil {
		return time.Time{}, false, err
	}
	// A campus_only job is saved only by a verified student of its campus
	// (FR-802); everyone else is told it does not exist.
	if audience != nil {
		if err := s.checkCampus(ctx, a.UserID, *audience); err != nil {
			return time.Time{}, false, err
		}
	}
	err = s.d.Store.InTx(ctx, func(ctx context.Context, tx Tx) error {
		if _, err := tx.SavableJob(ctx, jobID); err != nil {
			return err
		}
		now := s.now()
		ok, err := tx.InsertSavedJob(ctx, a.UserID, jobID, now)
		if err != nil {
			return err
		}
		if ok {
			savedAt, created = now, true
			return nil
		}
		savedAt, err = tx.SavedJobAt(ctx, a.UserID, jobID)
		return err
	})
	return savedAt, created, err
}

// UnsaveJob removes a bookmark (FR-352); removing one that does not exist
// is not an error.
func (s *Service) UnsaveJob(ctx context.Context, a Actor, jobID uuid.UUID) error {
	if err := seeker(a); err != nil {
		return err
	}
	return s.d.Store.InTx(ctx, func(ctx context.Context, tx Tx) error {
		return tx.DeleteSavedJob(ctx, a.UserID, jobID)
	})
}

// SavedJobs is a page of the caller's saved jobs, newest first (FR-353).
func (s *Service) SavedJobs(ctx context.Context, a Actor, page, perPage int) ([]Job, int64, error) {
	if err := seeker(a); err != nil {
		return nil, 0, err
	}
	var (
		items []Job
		total int64
	)
	err := s.d.Store.InTx(ctx, func(ctx context.Context, tx Tx) error {
		var err error
		items, total, err = tx.SavedJobs(ctx, a.UserID, perPage, (page-1)*perPage)
		return err
	})
	if err != nil {
		return nil, 0, err
	}
	for i := range items {
		items[i].LogoURL = s.signedLogo(ctx, items[i].Org.LogoKey)
	}
	return items, total, nil
}

// signedLogo presigns a logo; a failure shows no logo instead of failing
// the read.
func (s *Service) signedLogo(ctx context.Context, key *string) *string {
	if key == nil || s.d.Logos == nil {
		return nil
	}
	u, err := s.d.Logos.LogoURL(ctx, *key)
	if err != nil {
		s.d.Logger.WarnContext(ctx, "logo presign failed", "error", err.Error())
		return nil
	}
	return &u
}

// SavedAmong reports which of the jobs the user saved; it is the is_saved
// of the search results and the job detail. A user who is not a seeker
// has no saved jobs.
func (s *Service) SavedAmong(ctx context.Context, a Actor, jobIDs []uuid.UUID) (map[uuid.UUID]bool, error) {
	if a.Role != domain.RoleSeeker || len(jobIDs) == 0 {
		return map[uuid.UUID]bool{}, nil
	}
	var out map[uuid.UUID]bool
	err := s.d.Store.InTx(ctx, func(ctx context.Context, tx Tx) error {
		var err error
		out, err = tx.SavedAmong(ctx, a.UserID, jobIDs)
		return err
	})
	return out, err
}

// SearchInput is a new saved search.
type SearchInput struct {
	Name      string
	Filter    domain.SearchFilter
	Frequency domain.AlertFrequency
}

// SearchPatch changes a saved search; nil fields are kept.
type SearchPatch struct {
	Name      *string
	Filter    *domain.SearchFilter
	Frequency *domain.AlertFrequency
}

// Searches lists the caller's saved searches, newest first.
func (s *Service) Searches(ctx context.Context, a Actor) ([]domain.SavedSearch, error) {
	if err := seeker(a); err != nil {
		return nil, err
	}
	var out []domain.SavedSearch
	err := s.d.Store.InTx(ctx, func(ctx context.Context, tx Tx) error {
		var err error
		out, err = tx.Searches(ctx, a.UserID)
		return err
	})
	return out, err
}

// CreateSearch saves a search (FR-354). A seeker keeps at most
// MaxSearches; one more is domain.ErrLimitReached.
func (s *Service) CreateSearch(ctx context.Context, a Actor, in SearchInput) (domain.SavedSearch, error) {
	if err := seeker(a); err != nil {
		return domain.SavedSearch{}, err
	}
	if in.Frequency == "" {
		in.Frequency = domain.AlertOff
	}
	now := s.now()
	ss := domain.SavedSearch{
		ID: newID(), UserID: a.UserID, Name: strings.TrimSpace(in.Name), Filter: in.Filter.Normalize(),
		Frequency: in.Frequency, CreatedAt: now, UpdatedAt: now,
	}
	if err := ss.Validate(); err != nil {
		return domain.SavedSearch{}, err
	}
	err := s.d.Store.InTx(ctx, func(ctx context.Context, tx Tx) error {
		if err := tx.LockUserSearches(ctx, a.UserID); err != nil {
			return err
		}
		n, err := tx.CountSearches(ctx, a.UserID)
		if err != nil {
			return err
		}
		if n >= s.cfg.MaxSearches {
			return domain.ErrLimitReached
		}
		return tx.InsertSearch(ctx, ss)
	})
	if err != nil {
		return domain.SavedSearch{}, err
	}
	return ss, nil
}

// UpdateSearch changes the caller's saved search (FR-356). Another
// seeker's search is domain.ErrNotFound. Jobs already alerted to it stay
// alerted.
func (s *Service) UpdateSearch(ctx context.Context, a Actor, id uuid.UUID, p SearchPatch) (domain.SavedSearch, error) {
	if err := seeker(a); err != nil {
		return domain.SavedSearch{}, err
	}
	var out domain.SavedSearch
	err := s.d.Store.InTx(ctx, func(ctx context.Context, tx Tx) error {
		ss, err := tx.SearchOf(ctx, a.UserID, id)
		if err != nil {
			return err
		}
		if p.Name != nil {
			ss.Name = strings.TrimSpace(*p.Name)
		}
		if p.Filter != nil {
			ss.Filter = p.Filter.Normalize()
		}
		if p.Frequency != nil {
			ss.Frequency = *p.Frequency
		}
		if err := ss.Validate(); err != nil {
			return err
		}
		ss.UpdatedAt = s.now()
		if err := tx.UpdateSearch(ctx, ss); err != nil {
			return err
		}
		out = ss
		return nil
	})
	return out, err
}

// DeleteSearch deletes the caller's saved search and its alert history
// (FR-356).
func (s *Service) DeleteSearch(ctx context.Context, a Actor, id uuid.UUID) error {
	if err := seeker(a); err != nil {
		return err
	}
	return s.d.Store.InTx(ctx, func(ctx context.Context, tx Tx) error {
		return tx.DeleteSearch(ctx, a.UserID, id)
	})
}
