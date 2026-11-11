package postgres

// Student affiliation queries (ERD §5.10, S10).

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/Skirja/findme-jobfinding/services/user/internal/adapter/postgres/sqlc"
	"github.com/Skirja/findme-jobfinding/services/user/internal/app/profile"
	"github.com/Skirja/findme-jobfinding/services/user/internal/domain"
)

func toAffiliation(r sqlc.StudentAffiliation) domain.Affiliation {
	return domain.Affiliation{
		ID: r.ID, ProfileID: r.ProfileID, CampusOrgID: r.CampusOrganizationID, StudentNumber: r.StudentNumber,
		AcademicEmail: r.AcademicEmail, EvidenceKey: r.EvidenceUrl, Status: domain.AffiliationStatus(r.Status),
		VerifiedBy: r.VerifiedBy, VerifiedAt: r.VerifiedAt, RejectionReason: r.RejectionReason,
		CreatedAt: r.CreatedAt, UpdatedAt: r.UpdatedAt,
	}
}

func (r *txRepo) ListAffiliations(ctx context.Context, profileID uuid.UUID) ([]domain.Affiliation, error) {
	rows, err := r.q.ListProfileAffiliations(ctx, profileID)
	if err != nil {
		return nil, err
	}
	out := make([]domain.Affiliation, len(rows))
	for i, row := range rows {
		out[i] = toAffiliation(row)
	}
	return out, nil
}

func (r *txRepo) CountAffiliations(ctx context.Context, profileID uuid.UUID) (int, error) {
	n, err := r.q.CountProfileAffiliations(ctx, profileID)
	return int(n), err
}

func (r *txRepo) AffiliationByNumber(ctx context.Context, profileID, campusID uuid.UUID, number string) (domain.Affiliation, error) {
	row, err := r.q.ProfileAffiliationByNumber(ctx, sqlc.ProfileAffiliationByNumberParams{
		ProfileID: profileID, CampusOrganizationID: campusID, StudentNumber: number,
	})
	if err != nil {
		return domain.Affiliation{}, notFound(err)
	}
	return toAffiliation(row), nil
}

func (r *txRepo) OpenAffiliationExists(ctx context.Context, profileID, campusID uuid.UUID) (bool, error) {
	return r.q.OpenAffiliationExists(ctx, sqlc.OpenAffiliationExistsParams{ProfileID: profileID, CampusOrganizationID: campusID})
}

func (r *txRepo) InsertAffiliation(ctx context.Context, a domain.Affiliation) error {
	err := r.q.InsertAffiliation(ctx, sqlc.InsertAffiliationParams{
		ID: a.ID, ProfileID: a.ProfileID, CampusOrganizationID: a.CampusOrgID, StudentNumber: a.StudentNumber,
		AcademicEmail: a.AcademicEmail, EvidenceUrl: a.EvidenceKey, CreatedAt: a.CreatedAt,
	})
	if isUnique(err) {
		return domain.ErrDuplicate
	}
	return err
}

func (r *txRepo) ReopenAffiliation(ctx context.Context, a domain.Affiliation) error {
	err := r.q.ReopenAffiliation(ctx, sqlc.ReopenAffiliationParams{
		ID: a.ID, AcademicEmail: a.AcademicEmail, EvidenceUrl: a.EvidenceKey, UpdatedAt: a.UpdatedAt,
	})
	if isUnique(err) {
		return domain.ErrDuplicate
	}
	return err
}

func (r *txRepo) CampusAffiliation(ctx context.Context, campusID, id uuid.UUID) (domain.Affiliation, error) {
	row, err := r.q.CampusAffiliation(ctx, sqlc.CampusAffiliationParams{ID: id, CampusOrganizationID: campusID})
	if err != nil {
		return domain.Affiliation{}, notFound(err)
	}
	return toAffiliation(row), nil
}

func (r *txRepo) DecideAffiliation(ctx context.Context, a domain.Affiliation) error {
	return r.q.DecideAffiliation(ctx, sqlc.DecideAffiliationParams{
		ID: a.ID, Status: string(a.Status), VerifiedBy: a.VerifiedBy, VerifiedAt: a.VerifiedAt, RejectionReason: a.RejectionReason,
	})
}

func (r *txRepo) CampusAffiliationCounts(ctx context.Context, campusID uuid.UUID) (map[domain.AffiliationStatus]int64, error) {
	rows, err := r.q.CountCampusAffiliations(ctx, campusID)
	if err != nil {
		return nil, err
	}
	out := map[domain.AffiliationStatus]int64{}
	for _, row := range rows {
		out[domain.AffiliationStatus(row.Status)] = row.N
	}
	return out, nil
}

func campusStudent(id, campus uuid.UUID, number string, email, evidence *string, status string, verifiedAt *time.Time,
	reason *string, created time.Time, userID uuid.UUID, name string, avatar *string) profile.CampusStudent {
	return profile.CampusStudent{
		Affiliation: domain.Affiliation{
			ID: id, CampusOrgID: campus, StudentNumber: number, AcademicEmail: email, EvidenceKey: evidence,
			Status: domain.AffiliationStatus(status), VerifiedAt: verifiedAt, RejectionReason: reason, CreatedAt: created,
		},
		UserID: userID, FullName: name, AvatarKey: avatar,
	}
}

func (r *txRepo) ListCampusStudents(ctx context.Context, q profile.CampusStudentQuery) ([]profile.CampusStudent, int64, error) {
	var status *string
	if q.Status != nil {
		s := string(*q.Status)
		status = &s
	}
	term := likeEscaper.Replace(q.Q)
	rows, err := r.q.ListCampusAffiliations(ctx, sqlc.ListCampusAffiliationsParams{
		CampusOrganizationID: q.CampusID, Status: status, Q: term, PageLimit: domain.Int32(q.Limit), PageOffset: domain.Int32(q.Offset),
	})
	if err != nil {
		return nil, 0, err
	}
	out := make([]profile.CampusStudent, len(rows))
	var total int64
	for i, x := range rows {
		out[i] = campusStudent(x.ID, x.CampusOrganizationID, x.StudentNumber, x.AcademicEmail, x.EvidenceUrl, x.Status,
			x.VerifiedAt, x.RejectionReason, x.CreatedAt, x.UserID, x.FullName, x.AvatarUrl)
		total = x.Total
	}
	if len(rows) == 0 && q.Offset > 0 {
		// A page past the end still reports how many matches there are.
		total, err = r.q.CountCampusAffiliationsFiltered(ctx, sqlc.CountCampusAffiliationsFilteredParams{
			CampusOrganizationID: q.CampusID, Status: status, Q: term,
		})
		if err != nil {
			return nil, 0, err
		}
	}
	return out, total, nil
}

func (r *txRepo) CampusStudent(ctx context.Context, campusID, id uuid.UUID) (profile.CampusStudent, error) {
	x, err := r.q.CampusStudentRow(ctx, sqlc.CampusStudentRowParams{ID: id, CampusOrganizationID: campusID})
	if err != nil {
		return profile.CampusStudent{}, notFound(err)
	}
	return campusStudent(x.ID, x.CampusOrganizationID, x.StudentNumber, x.AcademicEmail, x.EvidenceUrl, x.Status,
		x.VerifiedAt, x.RejectionReason, x.CreatedAt, x.UserID, x.FullName, x.AvatarUrl), nil
}

func (r *txRepo) VerifiedCampuses(ctx context.Context, userID uuid.UUID) ([]profile.VerifiedCampusRef, error) {
	rows, err := r.q.VerifiedCampusesOfUser(ctx, userID)
	if err != nil {
		return nil, err
	}
	out := make([]profile.VerifiedCampusRef, 0, len(rows))
	for _, x := range rows {
		if x.VerifiedAt == nil {
			continue
		}
		out = append(out, profile.VerifiedCampusRef{CampusID: x.CampusOrganizationID, VerifiedAt: *x.VerifiedAt})
	}
	return out, nil
}

func (r *txRepo) CampusStudentIDs(ctx context.Context, campusID, after uuid.UUID, limit int) ([]uuid.UUID, error) {
	return r.q.CampusStudentIDs(ctx, sqlc.CampusStudentIDsParams{CampusOrganizationID: campusID, After: after, PageLimit: domain.Int32(limit)})
}

func (r *txRepo) DueEvidence(ctx context.Context, cutoff time.Time, limit int) ([]profile.EvidenceRef, error) {
	rows, err := r.q.AffiliationsWithDueEvidence(ctx, sqlc.AffiliationsWithDueEvidenceParams{Cutoff: &cutoff, PageLimit: domain.Int32(limit)})
	if err != nil {
		return nil, err
	}
	out := make([]profile.EvidenceRef, 0, len(rows))
	for _, x := range rows {
		if x.EvidenceUrl != nil {
			out = append(out, profile.EvidenceRef{ID: x.ID, Key: *x.EvidenceUrl})
		}
	}
	return out, nil
}

func (r *txRepo) ClearEvidence(ctx context.Context, id uuid.UUID, key string) error {
	return r.q.ClearAffiliationEvidence(ctx, sqlc.ClearAffiliationEvidenceParams{ID: id, EvidenceUrl: &key})
}
