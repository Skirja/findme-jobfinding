package profile

// Student affiliations (SRS FR-801, FR-803, FR-804, API.md §5.11,
// ADR-0022): a seeker asks a campus organization to recognise them as a
// student; any member of that campus verifies or rejects the request once.
// A verified affiliation opens the campus's campus_only jobs (Job asks
// through CheckCampusAudienceAccess) and shows the "Verified Student" badge.

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/Skirja/findme-jobfinding/services/user/internal/domain"
)

// AffiliationView is an affiliation as its student sees it.
type AffiliationView struct {
	domain.Affiliation
	// CampusName is nil when the campus is gone or Job is unreachable.
	CampusName *string
}

// VerifiedCampus is one "Verified Student" badge (FR-804). CampusVerified
// tells a campus an admin verified from a self-declared one.
type VerifiedCampus struct {
	CampusID       uuid.UUID
	Name           *string
	CampusVerified bool
	VerifiedAt     time.Time
}

// CampusStudentView is an affiliation as campus staff see it.
type CampusStudentView struct {
	CampusStudent
	AvatarURL *string
}

// CampusDashboard is the campus's own organization and its affiliation
// counts (FR-801).
type CampusDashboard struct {
	Campus Campus
	Counts map[domain.AffiliationStatus]int64
}

// CampusStudentPage is a page of campus affiliations.
type CampusStudentPage struct {
	Items []CampusStudentView
	Total int64
}

// Campus list limits (API.md §1.6).
const (
	DefaultCampusPerPage = 20
	MaxCampusPerPage     = 100
	maxCampusQuery       = 100
)

// ListAffiliations lists the caller's affiliation requests (FR-803).
func (s *Service) ListAffiliations(ctx context.Context, a Actor) ([]AffiliationView, error) {
	var list []domain.Affiliation
	err := s.read(ctx, a, seekerOnly, func(ctx context.Context, tx Tx, p domain.Profile) error {
		var err error
		list, err = tx.ListAffiliations(ctx, p.ID)
		return err
	})
	if err != nil {
		return nil, err
	}
	ids := make([]uuid.UUID, len(list))
	for i, af := range list {
		ids[i] = af.CampusOrgID
	}
	names := s.campusNames(ctx, ids)
	out := make([]AffiliationView, len(list))
	for i, af := range list {
		out[i] = AffiliationView{Affiliation: af}
		if c, ok := names[af.CampusOrgID]; ok {
			out[i].CampusName = &c.Name
		}
	}
	return out, nil
}

// campusNames resolves campus names for display, reusing names read in the
// last CampusNameTTL so profile reads rarely wait on Job; a failure leaves
// the missing names out instead of failing the read.
func (s *Service) campusNames(ctx context.Context, ids []uuid.UUID) map[uuid.UUID]CampusInfo {
	if len(ids) == 0 {
		return nil
	}
	now := s.now()
	out := make(map[uuid.UUID]CampusInfo, len(ids))
	var missing []uuid.UUID
	s.mu.Lock()
	for _, id := range uniqueIDs(ids) {
		if c, ok := s.nameCache[id]; ok && now.Before(c.exp) {
			out[id] = c.info
		} else {
			missing = append(missing, id)
		}
	}
	s.mu.Unlock()
	if len(missing) == 0 {
		return out
	}
	names, err := s.d.Campuses.Campuses(ctx, missing)
	if err != nil {
		s.d.Logger.WarnContext(ctx, "resolve campus names failed", "error", err)
		return out
	}
	s.mu.Lock()
	for id, c := range names {
		out[id] = c
		s.nameCache[id] = cachedName{info: c, exp: now.Add(s.cfg.CampusNameTTL)}
	}
	s.mu.Unlock()
	return out
}

func uniqueIDs(ids []uuid.UUID) []uuid.UUID {
	seen := make(map[uuid.UUID]bool, len(ids))
	out := make([]uuid.UUID, 0, len(ids))
	for _, id := range ids {
		if !seen[id] {
			seen[id] = true
			out = append(out, id)
		}
	}
	return out
}

// CreateAffiliation submits an affiliation for verification (FR-803). The
// campus must be a live campus organization; the evidence upload is
// confirmed here. A pending or verified affiliation with the same campus is
// ErrDuplicate; a rejected one with the same student number is reopened.
func (s *Service) CreateAffiliation(ctx context.Context, a Actor, in domain.AffiliationInput, evidenceKey string) (AffiliationView, error) {
	if err := allow(a, seekerOnly); err != nil {
		return AffiliationView{}, err
	}
	if err := in.Normalize(); err != nil {
		return AffiliationView{}, err
	}
	campuses, err := s.d.Campuses.Campuses(ctx, []uuid.UUID{in.CampusOrgID})
	if err != nil {
		return AffiliationView{}, err
	}
	campus, ok := campuses[in.CampusOrgID]
	name := campus.Name
	if !ok {
		return AffiliationView{}, domain.Invalid("campus_organization_id", "not_found")
	}
	// Fail fast before the upload is consumed; the transaction checks again.
	err = s.read(ctx, a, seekerOnly, func(ctx context.Context, tx Tx, p domain.Profile) error {
		_, err := s.affiliationSlot(ctx, tx, p.ID, in)
		return err
	})
	if err != nil {
		return AffiliationView{}, err
	}
	up, err := s.takeUpload(ctx, a, UploadEvidence, evidenceKey)
	if err != nil {
		return AffiliationView{}, err
	}
	var (
		out    domain.Affiliation
		oldKey *string
	)
	err = s.d.Store.InTx(ctx, func(ctx context.Context, tx Tx) error {
		p, err := tx.LockProfile(ctx, a.UserID)
		if err != nil {
			return profileErr(err)
		}
		prev, err := s.affiliationSlot(ctx, tx, p.ID, in)
		if err != nil {
			return err
		}
		now := s.now()
		key := up.Key
		if prev != nil {
			oldKey = prev.EvidenceKey
			out = *prev
			out.Status, out.AcademicEmail, out.EvidenceKey = domain.AffiliationPending, in.AcademicEmail, &key
			out.VerifiedBy, out.VerifiedAt, out.RejectionReason, out.UpdatedAt = nil, nil, nil, now
			out.CreatedAt = now
			return tx.ReopenAffiliation(ctx, out)
		}
		out = domain.Affiliation{
			ID: newID(), ProfileID: p.ID, CampusOrgID: in.CampusOrgID, StudentNumber: in.StudentNumber,
			AcademicEmail: in.AcademicEmail, EvidenceKey: &key, Status: domain.AffiliationPending,
			CreatedAt: now, UpdatedAt: now,
		}
		return tx.InsertAffiliation(ctx, out)
	})
	if err != nil {
		s.deleteObject(ctx, UploadEvidence, up.Key)
		return AffiliationView{}, err
	}
	if oldKey != nil {
		s.deleteObject(ctx, UploadEvidence, *oldKey)
	}
	return AffiliationView{Affiliation: out, CampusName: &name}, nil
}

// affiliationSlot checks that the profile may submit in: it returns the
// rejected affiliation to reopen, or nil for a new one.
func (s *Service) affiliationSlot(ctx context.Context, tx Tx, profileID uuid.UUID, in domain.AffiliationInput) (*domain.Affiliation, error) {
	prev, err := tx.AffiliationByNumber(ctx, profileID, in.CampusOrgID, in.StudentNumber)
	found := err == nil
	switch {
	case found && prev.Status != domain.AffiliationRejected:
		return nil, domain.ErrDuplicate
	case !found && !isNotFound(err):
		return nil, err
	}
	open, err := tx.OpenAffiliationExists(ctx, profileID, in.CampusOrgID)
	if err != nil {
		return nil, err
	}
	if open {
		return nil, domain.ErrDuplicate
	}
	if found {
		return &prev, nil
	}
	n, err := tx.CountAffiliations(ctx, profileID)
	if err != nil {
		return nil, err
	}
	if err := checkCap(n, domain.MaxAffiliations); err != nil {
		return nil, err
	}
	return nil, nil
}

// campusOf is the campus organization of a campus-role caller (FR-801):
// any member (owner, campus_admin, staff) acts for it.
func (s *Service) campusOf(ctx context.Context, a Actor) (Campus, error) {
	if err := allow(a, []domain.Role{domain.RoleCampus}); err != nil {
		return Campus{}, err
	}
	return s.d.Campuses.MemberCampus(ctx, a.UserID)
}

// CampusDashboard returns the caller's campus and its affiliation counts
// (FR-801).
func (s *Service) CampusDashboard(ctx context.Context, a Actor) (CampusDashboard, error) {
	c, err := s.campusOf(ctx, a)
	if err != nil {
		return CampusDashboard{}, err
	}
	var counts map[domain.AffiliationStatus]int64
	err = s.d.Store.InTx(ctx, func(ctx context.Context, tx Tx) error {
		var err error
		counts, err = tx.CampusAffiliationCounts(ctx, c.ID)
		return err
	})
	return CampusDashboard{Campus: c, Counts: counts}, err
}

// ListCampusStudents lists the affiliations of the caller's campus (FR-801,
// FR-803).
func (s *Service) ListCampusStudents(ctx context.Context, a Actor, status *domain.AffiliationStatus, q string, page, perPage int) (CampusStudentPage, error) {
	q = strings.TrimSpace(q)
	if len([]rune(q)) > maxCampusQuery {
		return CampusStudentPage{}, domain.Invalid("q", domain.CodeOutOfRange)
	}
	if status != nil && !status.Valid() {
		return CampusStudentPage{}, domain.Invalid("status", domain.CodeInvalidValue)
	}
	page = max(page, 1)
	if perPage < 1 {
		perPage = DefaultCampusPerPage
	}
	perPage = min(perPage, MaxCampusPerPage)
	c, err := s.campusOf(ctx, a)
	if err != nil {
		return CampusStudentPage{}, err
	}
	var (
		rows  []CampusStudent
		total int64
	)
	err = s.d.Store.InTx(ctx, func(ctx context.Context, tx Tx) error {
		var err error
		rows, total, err = tx.ListCampusStudents(ctx, CampusStudentQuery{
			CampusID: c.ID, Status: status, Q: q, Limit: perPage, Offset: (page - 1) * perPage,
		})
		return err
	})
	if err != nil {
		return CampusStudentPage{}, err
	}
	out := CampusStudentPage{Total: total, Items: make([]CampusStudentView, len(rows))}
	for i, r := range rows {
		out.Items[i] = s.campusStudentView(ctx, r)
	}
	return out, nil
}

// campusStudentView signs the avatar; a failure leaves it out.
func (s *Service) campusStudentView(ctx context.Context, r CampusStudent) CampusStudentView {
	v := CampusStudentView{CampusStudent: r}
	if r.AvatarKey != nil {
		u, err := s.d.Objects.PresignGet(ctx, UploadAvatar, *r.AvatarKey)
		if err != nil {
			s.d.Logger.WarnContext(ctx, "sign avatar failed", "error", err)
		} else {
			v.AvatarURL = &u.URL
		}
	}
	return v
}

// AffiliationEvidence signs a download of an affiliation's evidence for
// the staff of its campus (FR-803).
func (s *Service) AffiliationEvidence(ctx context.Context, a Actor, id uuid.UUID) (Presigned, error) {
	c, err := s.campusOf(ctx, a)
	if err != nil {
		return Presigned{}, err
	}
	var row CampusStudent
	err = s.d.Store.InTx(ctx, func(ctx context.Context, tx Tx) error {
		var err error
		row, err = tx.CampusStudent(ctx, c.ID, id)
		return err
	})
	if err != nil {
		return Presigned{}, err
	}
	if row.EvidenceKey == nil {
		return Presigned{}, domain.ErrNotFound
	}
	return s.d.Objects.PresignGet(ctx, UploadEvidence, *row.EvidenceKey)
}

// VerifyAffiliation verifies a pending affiliation of the caller's campus
// (FR-803, FR-804).
func (s *Service) VerifyAffiliation(ctx context.Context, a Actor, id uuid.UUID) (CampusStudentView, error) {
	return s.decide(ctx, a, id, domain.AffiliationVerified, nil)
}

// RejectAffiliation rejects a pending affiliation with a reason (FR-803).
func (s *Service) RejectAffiliation(ctx context.Context, a Actor, id uuid.UUID, reason string) (CampusStudentView, error) {
	r, err := domain.NormalizeRejectReason(reason)
	if err != nil {
		return CampusStudentView{}, err
	}
	return s.decide(ctx, a, id, domain.AffiliationRejected, &r)
}

func (s *Service) decide(ctx context.Context, a Actor, id uuid.UUID, status domain.AffiliationStatus, reason *string) (CampusStudentView, error) {
	c, err := s.campusOf(ctx, a)
	if err != nil {
		return CampusStudentView{}, err
	}
	var row CampusStudent
	err = s.d.Store.InTx(ctx, func(ctx context.Context, tx Tx) error {
		af, err := tx.CampusAffiliation(ctx, c.ID, id)
		if err != nil {
			return err
		}
		if err := af.Decide(status, a.UserID, reason, s.now()); err != nil {
			return err
		}
		if err := tx.DecideAffiliation(ctx, af); err != nil {
			return err
		}
		row, err = tx.CampusStudent(ctx, c.ID, id)
		return err
	})
	if err != nil {
		return CampusStudentView{}, err
	}
	return s.campusStudentView(ctx, row), nil
}

// nameCampuses resolves the names of the "Verified Student" badges
// (FR-804); names that cannot be resolved stay nil.
func (s *Service) nameCampuses(ctx context.Context, refs []VerifiedCampusRef) []VerifiedCampus {
	out := make([]VerifiedCampus, len(refs))
	ids := make([]uuid.UUID, len(refs))
	for i, r := range refs {
		ids[i] = r.CampusID
	}
	names := s.campusNames(ctx, ids)
	for i, r := range refs {
		out[i] = VerifiedCampus{CampusID: r.CampusID, VerifiedAt: r.VerifiedAt}
		if c, ok := names[r.CampusID]; ok {
			out[i].Name, out[i].CampusVerified = &c.Name, c.Verified
		}
	}
	return out
}

// CampusAudience answers Job's CheckCampusAudienceAccess (FR-802): whether
// audience verified userID (uuid.Nil asks nothing) and every campus that
// did.
func (s *Service) CampusAudience(ctx context.Context, userID, audience uuid.UUID) (bool, []uuid.UUID, error) {
	var refs []VerifiedCampusRef
	err := s.d.Store.InTx(ctx, func(ctx context.Context, tx Tx) error {
		var err error
		refs, err = tx.VerifiedCampuses(ctx, userID)
		return err
	})
	if err != nil {
		return false, nil, err
	}
	allowed := false
	ids := make([]uuid.UUID, 0, len(refs))
	for _, r := range refs {
		ids = append(ids, r.CampusID)
		if audience != uuid.Nil && r.CampusID == audience {
			allowed = true
		}
	}
	return allowed, uniqueIDs(ids), nil
}

// Campus student id paging (ListCampusStudentIDs).
const (
	DefaultStudentIDPage = 500
	MaxStudentIDPage     = 1000
)

// CampusStudentIDs answers Job's ListCampusStudentIDs (FR-801, FR-805): a
// page of verified students after the given user id, and whether more may
// follow.
func (s *Service) CampusStudentIDs(ctx context.Context, campusID, after uuid.UUID, size int) ([]uuid.UUID, bool, error) {
	if size < 1 {
		size = DefaultStudentIDPage
	}
	size = min(size, MaxStudentIDPage)
	var ids []uuid.UUID
	err := s.d.Store.InTx(ctx, func(ctx context.Context, tx Tx) error {
		var err error
		ids, err = tx.CampusStudentIDs(ctx, campusID, after, size+1)
		return err
	})
	if err != nil {
		return nil, false, err
	}
	more := len(ids) > size
	if more {
		ids = ids[:size]
	}
	return ids, more, nil
}

// evidenceBatch is how many evidence objects one sweep pass removes.
const evidenceBatch = 100

// SweepEvidence removes the evidence of affiliations decided more than 30
// days ago (ERD §15.3) and reports how many were removed. The objects are
// deleted outside any transaction; each row is cleared in its own short
// one. An object that cannot be deleted keeps its row for the next sweep.
func (s *Service) SweepEvidence(ctx context.Context) (int, error) {
	cutoff := s.now().Add(-domain.EvidenceRetention)
	var refs []EvidenceRef
	err := s.d.Store.InTx(ctx, func(ctx context.Context, tx Tx) error {
		var err error
		refs, err = tx.DueEvidence(ctx, cutoff, evidenceBatch)
		return err
	})
	if err != nil {
		return 0, err
	}
	removed := 0
	for _, r := range refs {
		if err := s.d.Objects.Delete(ctx, UploadEvidence, r.Key); err != nil && !errors.Is(err, domain.ErrNotFound) {
			s.d.Logger.WarnContext(ctx, "delete evidence failed", "affiliation_id", r.ID, "error", err)
			continue
		}
		if err := s.d.Store.InTx(ctx, func(ctx context.Context, tx Tx) error {
			return tx.ClearEvidence(ctx, r.ID, r.Key)
		}); err != nil {
			return removed, err
		}
		removed++
	}
	return removed, nil
}

// RunEvidenceSweep runs SweepEvidence every interval until ctx ends.
func RunEvidenceSweep(ctx context.Context, s *Service, interval time.Duration) error {
	t := time.NewTicker(interval)
	defer t.Stop()
	for {
		for {
			n, err := s.SweepEvidence(ctx)
			if err != nil {
				s.d.Logger.WarnContext(ctx, "evidence sweep failed", "error", err)
			}
			if err != nil || n < evidenceBatch {
				break
			}
		}
		select {
		case <-ctx.Done():
			return nil
		case <-t.C:
		}
	}
}
