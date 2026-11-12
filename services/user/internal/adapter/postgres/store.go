package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Skirja/findme-jobfinding/packages/go-kit/outbox"
	"github.com/Skirja/findme-jobfinding/packages/go-kit/pgtx"
	"github.com/Skirja/findme-jobfinding/services/user/internal/adapter/postgres/sqlc"
	"github.com/Skirja/findme-jobfinding/services/user/internal/app/profile"
	"github.com/Skirja/findme-jobfinding/services/user/internal/domain"
)

// Store implements profile.Store over the user_profile schema; events go
// to the transactional outbox in the same transaction.
type Store struct {
	tx     pgtx.Runner
	outbox *outbox.Writer
}

// NewStore builds a Store over pool.
func NewStore(pool *pgxpool.Pool) *Store {
	return &Store{tx: pgtx.Pool{DB: pool}, outbox: outbox.NewWriter("user", NewEventStore(pool))}
}

// InTx implements profile.Store.
func (s *Store) InTx(ctx context.Context, fn func(ctx context.Context, tx profile.Tx) error) error {
	return s.tx.InTx(ctx, func(ctx context.Context, tx pgx.Tx) error {
		return fn(ctx, s.Bind(tx))
	})
}

// Bind wraps a transaction the caller already holds, for example the one a
// NATS consumer runs in with its processed_events mark.
func (s *Store) Bind(tx pgx.Tx) profile.Tx {
	return &txRepo{tx: tx, q: sqlc.New(tx), outbox: s.outbox}
}

type txRepo struct {
	tx     pgx.Tx
	q      *sqlc.Queries
	outbox *outbox.Writer
}

var _ profile.Tx = (*txRepo)(nil)

func notFound(err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.ErrNotFound
	}
	return err
}

// uniqueViolation is the Postgres SQLSTATE of a unique-index conflict.
const uniqueViolation = "23505"

func isUnique(err error) bool {
	var pe *pgconn.PgError
	return errors.As(err, &pe) && pe.Code == uniqueViolation
}

func toJSON(v any) ([]byte, error) { return json.Marshal(v) }

func fromJSON[T any](b []byte) (T, error) {
	var v T
	if len(b) == 0 {
		return v, nil
	}
	err := json.Unmarshal(b, &v)
	return v, err
}

// AddEvent implements profile.Tx.
func (r *txRepo) AddEvent(ctx context.Context, e outbox.Event) error {
	_, err := r.outbox.Add(ctx, r.tx, e)
	return err
}

func toProfile(p sqlc.Profile) (domain.Profile, error) {
	links, err := fromJSON[domain.SocialLinks](p.SocialLinks)
	if err != nil {
		return domain.Profile{}, err
	}
	prefs, err := fromJSON[domain.Preferences](p.Preferences)
	if err != nil {
		return domain.Profile{}, err
	}
	return domain.Profile{
		ID: p.ID, UserID: p.UserID, Role: domain.Role(p.Role), FullName: p.FullName, Phone: p.Phone, Bio: p.Bio,
		LocationCity: p.LocationCity, LocationProvince: p.LocationProvince, Headline: p.Headline, Language: p.Language,
		SocialLinks: links, Preferences: prefs, AvatarKey: p.AvatarUrl, Completeness: int(p.ProfileCompleteness),
		ProfileVersion: p.ProfileVersion, CreatedAt: p.CreatedAt, UpdatedAt: p.UpdatedAt,
	}, nil
}

func profileResult(p sqlc.Profile, err error) (domain.Profile, error) {
	if err != nil {
		return domain.Profile{}, notFound(err)
	}
	return toProfile(p)
}

func (r *txRepo) InsertProfile(ctx context.Context, p domain.Profile) (bool, error) {
	n, err := r.q.InsertProfile(ctx, sqlc.InsertProfileParams{
		ID: p.ID, UserID: p.UserID, Role: string(p.Role), FullName: p.FullName, CreatedAt: p.CreatedAt,
	})
	return n == 1, err
}

func (r *txRepo) ProfileByUserID(ctx context.Context, userID uuid.UUID) (domain.Profile, error) {
	return profileResult(r.q.ProfileByUserID(ctx, userID))
}

func (r *txRepo) LockProfile(ctx context.Context, userID uuid.UUID) (domain.Profile, error) {
	return profileResult(r.q.ProfileByUserIDForUpdate(ctx, userID))
}

func (r *txRepo) LockProfileByID(ctx context.Context, id uuid.UUID) (domain.Profile, error) {
	return profileResult(r.q.ProfileByIDForUpdate(ctx, id))
}

func (r *txRepo) UpdateProfileFields(ctx context.Context, p domain.Profile) error {
	links, err := toJSON(p.SocialLinks)
	if err != nil {
		return err
	}
	prefs, err := toJSON(p.Preferences)
	if err != nil {
		return err
	}
	return r.q.UpdateProfileFields(ctx, sqlc.UpdateProfileFieldsParams{
		ID: p.ID, FullName: p.FullName, Phone: p.Phone, Bio: p.Bio, LocationCity: p.LocationCity,
		LocationProvince: p.LocationProvince, Headline: p.Headline, Language: p.Language, SocialLinks: links,
		Preferences: prefs, UpdatedAt: p.UpdatedAt,
	})
}

func (r *txRepo) SetAvatar(ctx context.Context, profileID uuid.UUID, key *string, at time.Time) error {
	return r.q.SetProfileAvatar(ctx, sqlc.SetProfileAvatarParams{ID: profileID, AvatarUrl: key, UpdatedAt: at})
}

func (r *txRepo) SetCompleteness(ctx context.Context, profileID uuid.UUID, completeness int) error {
	return r.q.SetProfileCompleteness(ctx, sqlc.SetProfileCompletenessParams{ID: profileID, ProfileCompleteness: domain.Int32(completeness)})
}

func (r *txRepo) BumpProfileVersion(ctx context.Context, profileID uuid.UUID, at time.Time) (int64, error) {
	return r.q.BumpProfileVersion(ctx, sqlc.BumpProfileVersionParams{ID: profileID, UpdatedAt: at})
}

func (r *txRepo) TouchProfile(ctx context.Context, profileID uuid.UUID, at time.Time) error {
	return r.q.TouchProfile(ctx, sqlc.TouchProfileParams{ID: profileID, UpdatedAt: at})
}

func (r *txRepo) Counts(ctx context.Context, profileID uuid.UUID) (domain.Counts, error) {
	c, err := r.q.ProfileCounts(ctx, profileID)
	return domain.Counts{
		Educations: int(c.Educations), Experiences: int(c.Experiences), Skills: int(c.Skills),
		Resumes: int(c.Resumes), Portfolios: int(c.Portfolios), VideoCvs: int(c.VideoCvs),
	}, err
}

func toEducation(e sqlc.Education) domain.Education {
	return domain.Education{
		ID: e.ID, ProfileID: e.ProfileID, CreatedAt: e.CreatedAt, UpdatedAt: e.UpdatedAt,
		EducationFields: domain.EducationFields{
			Institution: e.Institution, Degree: e.Degree, FieldOfStudy: e.FieldOfStudy, GPA: e.Gpa,
			StartDate: e.StartDate, EndDate: e.EndDate, IsCurrent: e.IsCurrent, Description: e.Description,
		},
	}
}

func (r *txRepo) ListEducations(ctx context.Context, profileID uuid.UUID) ([]domain.Education, error) {
	rows, err := r.q.ListEducations(ctx, profileID)
	out := make([]domain.Education, len(rows))
	for i, e := range rows {
		out[i] = toEducation(e)
	}
	return out, err
}

func (r *txRepo) Education(ctx context.Context, profileID, id uuid.UUID) (domain.Education, error) {
	e, err := r.q.EducationByID(ctx, sqlc.EducationByIDParams{ID: id, ProfileID: profileID})
	return toEducation(e), notFound(err)
}

func (r *txRepo) InsertEducation(ctx context.Context, e domain.Education) error {
	return r.q.InsertEducation(ctx, sqlc.InsertEducationParams{
		ID: e.ID, ProfileID: e.ProfileID, Institution: e.Institution, Degree: e.Degree, FieldOfStudy: e.FieldOfStudy,
		Gpa: e.GPA, StartDate: e.StartDate, EndDate: e.EndDate, IsCurrent: e.IsCurrent, Description: e.Description,
		CreatedAt: e.CreatedAt,
	})
}

func (r *txRepo) UpdateEducation(ctx context.Context, e domain.Education) error {
	return r.q.UpdateEducation(ctx, sqlc.UpdateEducationParams{
		ID: e.ID, ProfileID: e.ProfileID, Institution: e.Institution, Degree: e.Degree, FieldOfStudy: e.FieldOfStudy,
		Gpa: e.GPA, StartDate: e.StartDate, EndDate: e.EndDate, IsCurrent: e.IsCurrent, Description: e.Description,
		UpdatedAt: e.UpdatedAt,
	})
}

func (r *txRepo) DeleteEducation(ctx context.Context, profileID, id uuid.UUID) (bool, error) {
	n, err := r.q.DeleteEducation(ctx, sqlc.DeleteEducationParams{ID: id, ProfileID: profileID})
	return n == 1, err
}

func (r *txRepo) EducationExists(ctx context.Context, profileID uuid.UUID, institution string, start time.Time) (bool, error) {
	return r.q.EducationExists(ctx, sqlc.EducationExistsParams{ProfileID: profileID, Institution: institution, StartDate: start})
}

func toExperience(e sqlc.Experience) (domain.Experience, error) {
	ach, err := fromJSON[[]string](e.Achievements)
	if ach == nil {
		ach = []string{}
	}
	return domain.Experience{
		ID: e.ID, ProfileID: e.ProfileID, CreatedAt: e.CreatedAt, UpdatedAt: e.UpdatedAt,
		ExperienceFields: domain.ExperienceFields{
			CompanyName: e.CompanyName, Position: e.Position, EmploymentType: e.EmploymentType, StartDate: e.StartDate,
			EndDate: e.EndDate, IsCurrent: e.IsCurrent, Description: e.Description, Achievements: ach,
		},
	}, err
}

func (r *txRepo) ListExperiences(ctx context.Context, profileID uuid.UUID) ([]domain.Experience, error) {
	rows, err := r.q.ListExperiences(ctx, profileID)
	if err != nil {
		return nil, err
	}
	out := make([]domain.Experience, len(rows))
	for i, e := range rows {
		if out[i], err = toExperience(e); err != nil {
			return nil, err
		}
	}
	return out, nil
}

func (r *txRepo) Experience(ctx context.Context, profileID, id uuid.UUID) (domain.Experience, error) {
	e, err := r.q.ExperienceByID(ctx, sqlc.ExperienceByIDParams{ID: id, ProfileID: profileID})
	if err != nil {
		return domain.Experience{}, notFound(err)
	}
	return toExperience(e)
}

func (r *txRepo) InsertExperience(ctx context.Context, e domain.Experience) error {
	ach, err := toJSON(e.Achievements)
	if err != nil {
		return err
	}
	return r.q.InsertExperience(ctx, sqlc.InsertExperienceParams{
		ID: e.ID, ProfileID: e.ProfileID, CompanyName: e.CompanyName, Position: e.Position, EmploymentType: e.EmploymentType,
		StartDate: e.StartDate, EndDate: e.EndDate, IsCurrent: e.IsCurrent, Description: e.Description, Achievements: ach,
		CreatedAt: e.CreatedAt,
	})
}

func (r *txRepo) UpdateExperience(ctx context.Context, e domain.Experience) error {
	ach, err := toJSON(e.Achievements)
	if err != nil {
		return err
	}
	return r.q.UpdateExperience(ctx, sqlc.UpdateExperienceParams{
		ID: e.ID, ProfileID: e.ProfileID, CompanyName: e.CompanyName, Position: e.Position, EmploymentType: e.EmploymentType,
		StartDate: e.StartDate, EndDate: e.EndDate, IsCurrent: e.IsCurrent, Description: e.Description, Achievements: ach,
		UpdatedAt: e.UpdatedAt,
	})
}

func (r *txRepo) DeleteExperience(ctx context.Context, profileID, id uuid.UUID) (bool, error) {
	n, err := r.q.DeleteExperience(ctx, sqlc.DeleteExperienceParams{ID: id, ProfileID: profileID})
	return n == 1, err
}

func (r *txRepo) ExperienceExists(ctx context.Context, profileID uuid.UUID, company, position string, start time.Time) (bool, error) {
	return r.q.ExperienceExists(ctx, sqlc.ExperienceExistsParams{ProfileID: profileID, CompanyName: company, Position: position, StartDate: start})
}

func toPortfolio(p sqlc.Portfolio) domain.Portfolio {
	return domain.Portfolio{
		ID: p.ID, ProfileID: p.ProfileID, CreatedAt: p.CreatedAt, UpdatedAt: p.UpdatedAt,
		PortfolioFields: domain.PortfolioFields{Title: p.Title, URL: p.Url, Type: p.Type, Description: p.Description},
	}
}

func (r *txRepo) ListPortfolios(ctx context.Context, profileID uuid.UUID) ([]domain.Portfolio, error) {
	rows, err := r.q.ListPortfolios(ctx, profileID)
	out := make([]domain.Portfolio, len(rows))
	for i, p := range rows {
		out[i] = toPortfolio(p)
	}
	return out, err
}

func (r *txRepo) Portfolio(ctx context.Context, profileID, id uuid.UUID) (domain.Portfolio, error) {
	p, err := r.q.PortfolioByID(ctx, sqlc.PortfolioByIDParams{ID: id, ProfileID: profileID})
	return toPortfolio(p), notFound(err)
}

func (r *txRepo) InsertPortfolio(ctx context.Context, p domain.Portfolio) error {
	return r.q.InsertPortfolio(ctx, sqlc.InsertPortfolioParams{
		ID: p.ID, ProfileID: p.ProfileID, Title: p.Title, Url: p.URL, Type: p.Type, Description: p.Description, CreatedAt: p.CreatedAt,
	})
}

func (r *txRepo) UpdatePortfolio(ctx context.Context, p domain.Portfolio) error {
	return r.q.UpdatePortfolio(ctx, sqlc.UpdatePortfolioParams{
		ID: p.ID, ProfileID: p.ProfileID, Title: p.Title, Url: p.URL, Type: p.Type, Description: p.Description, UpdatedAt: p.UpdatedAt,
	})
}

func (r *txRepo) DeletePortfolio(ctx context.Context, profileID, id uuid.UUID) (bool, error) {
	n, err := r.q.DeletePortfolio(ctx, sqlc.DeletePortfolioParams{ID: id, ProfileID: profileID})
	return n == 1, err
}

func optString(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

// likeEscaper makes LIKE wildcards in user input literal (ESCAPE '\').
var likeEscaper = strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)

// containsPattern is the escaped, lower-cased "%q%" pattern, or nil.
func containsPattern(q string) *string {
	if q == "" {
		return nil
	}
	p := "%" + likeEscaper.Replace(strings.ToLower(q)) + "%"
	return &p
}

func (r *txRepo) SearchSkills(ctx context.Context, q profile.SkillQuery) ([]domain.Skill, int64, error) {
	rows, err := r.q.SearchSkills(ctx, sqlc.SearchSkillsParams{
		Q: optString(q.Q), Contains: containsPattern(q.Q), Category: optString(q.Category),
		Lim: domain.Int32(q.PerPage), Off: domain.Int32((q.Page - 1) * q.PerPage),
	})
	if err != nil {
		return nil, 0, err
	}
	out := make([]domain.Skill, len(rows))
	var total int64
	for i, s := range rows {
		out[i] = domain.Skill{ID: s.ID, Name: s.Name, Category: s.Category, IconKey: s.IconUrl}
		total = s.Total
	}
	if len(rows) == 0 && q.Page > 1 {
		// Past the last page the window count is not available; count again.
		all, err := r.q.SearchSkills(ctx, sqlc.SearchSkillsParams{
			Q: optString(q.Q), Contains: containsPattern(q.Q), Category: optString(q.Category), Lim: 1, Off: 0,
		})
		if err != nil {
			return nil, 0, err
		}
		if len(all) > 0 {
			total = all[0].Total
		}
	}
	return out, total, nil
}

func toSkill(s sqlc.Skill) domain.Skill {
	return domain.Skill{ID: s.ID, Name: s.Name, Category: s.Category, IconKey: s.IconUrl}
}

func (r *txRepo) SkillsByIDs(ctx context.Context, ids []uuid.UUID) ([]domain.Skill, error) {
	rows, err := r.q.SkillsByIDs(ctx, ids)
	if err != nil {
		return nil, err
	}
	out := make([]domain.Skill, len(rows))
	for i, s := range rows {
		out[i] = toSkill(s)
	}
	return out, nil
}

func (r *txRepo) UserSummaries(ctx context.Context, users []uuid.UUID) ([]profile.UserSummary, error) {
	rows, err := r.q.UserSummaries(ctx, users)
	if err != nil {
		return nil, err
	}
	out := make([]profile.UserSummary, len(rows))
	for i, x := range rows {
		out[i] = profile.UserSummary{UserID: x.UserID, Role: x.Role, FullName: x.FullName}
		if x.AvatarUrl != nil {
			out[i].AvatarKey = *x.AvatarUrl
		}
	}
	return out, nil
}

func (r *txRepo) Skill(ctx context.Context, id uuid.UUID) (domain.Skill, error) {
	s, err := r.q.SkillByID(ctx, id)
	return toSkill(s), notFound(err)
}

func (r *txRepo) SkillsByNames(ctx context.Context, names []string) ([]domain.Skill, error) {
	rows, err := r.q.SkillsByLowerNames(ctx, names)
	out := make([]domain.Skill, len(rows))
	for i, s := range rows {
		out[i] = toSkill(s)
	}
	return out, err
}

func (r *txRepo) ListUserSkills(ctx context.Context, profileID uuid.UUID) ([]domain.UserSkill, error) {
	rows, err := r.q.ListUserSkills(ctx, profileID)
	out := make([]domain.UserSkill, len(rows))
	for i, s := range rows {
		out[i] = domain.UserSkill{
			ID: s.ID, ProfileID: s.ProfileID, SkillID: s.SkillID, Name: s.Name, Category: s.Category, Level: s.Level,
			Verified: s.Verified, VerifiedAt: s.VerifiedAt, VerificationReferenceID: s.VerificationReferenceID,
			VerificationScore: s.VerificationScore,
		}
	}
	return out, err
}

func (r *txRepo) UserSkill(ctx context.Context, profileID, id uuid.UUID) (domain.UserSkill, error) {
	s, err := r.q.UserSkillByID(ctx, sqlc.UserSkillByIDParams{ID: id, ProfileID: profileID})
	return domain.UserSkill{
		ID: s.ID, ProfileID: s.ProfileID, SkillID: s.SkillID, Name: s.Name, Category: s.Category, Level: s.Level,
		Verified: s.Verified, VerifiedAt: s.VerifiedAt, VerificationReferenceID: s.VerificationReferenceID,
		VerificationScore: s.VerificationScore,
	}, notFound(err)
}

func (r *txRepo) InsertUserSkill(ctx context.Context, s domain.UserSkill, at time.Time) error {
	err := r.q.InsertUserSkill(ctx, sqlc.InsertUserSkillParams{ID: s.ID, ProfileID: s.ProfileID, SkillID: s.SkillID, Level: s.Level, CreatedAt: at})
	if isUnique(err) {
		return domain.ErrDuplicate
	}
	return err
}

func (r *txRepo) InsertUserSkillIfAbsent(ctx context.Context, s domain.UserSkill, at time.Time) (bool, error) {
	n, err := r.q.InsertUserSkillIfAbsent(ctx, sqlc.InsertUserSkillIfAbsentParams{
		ID: s.ID, ProfileID: s.ProfileID, SkillID: s.SkillID, Level: s.Level, CreatedAt: at,
	})
	return n == 1, err
}

func (r *txRepo) UpdateUserSkillLevel(ctx context.Context, profileID, id uuid.UUID, level string, at time.Time) error {
	return r.q.UpdateUserSkillLevel(ctx, sqlc.UpdateUserSkillLevelParams{ID: id, ProfileID: profileID, Level: level, UpdatedAt: at})
}

func (r *txRepo) DeleteUserSkill(ctx context.Context, profileID, id uuid.UUID) (bool, error) {
	n, err := r.q.DeleteUserSkill(ctx, sqlc.DeleteUserSkillParams{ID: id, ProfileID: profileID})
	return n == 1, err
}

func (r *txRepo) SkillSet(ctx context.Context, profileID uuid.UUID) (all, verified []uuid.UUID, err error) {
	rows, err := r.q.SkillSet(ctx, profileID)
	if err != nil {
		return nil, nil, err
	}
	for _, s := range rows {
		all = append(all, s.SkillID)
		if s.Verified {
			verified = append(verified, s.SkillID)
		}
	}
	return all, verified, nil
}

func toResume(r sqlc.Resume) (domain.Resume, error) {
	var data *domain.ParsedResume
	if len(r.ParsedData) > 0 {
		d, err := fromJSON[domain.ParsedResume](r.ParsedData)
		if err != nil {
			return domain.Resume{}, err
		}
		data = &d
	}
	return domain.Resume{
		ID: r.ID, ProfileID: r.ProfileID, ObjectKey: r.FileUrl, FileName: r.FileName, FileType: r.FileType,
		FileSizeKB: int(r.FileSizeKb), SHA256: r.ChecksumSha256, ParseStatus: r.ParseStatus, ParsedData: data,
		ParseErrorCode: r.ParseErrorCode, LastParseAttemptAt: r.LastParseAttemptAt, IsPrimary: r.IsPrimary,
		UploadedAt: r.UploadedAt, UpdatedAt: r.UpdatedAt,
	}, nil
}

func resumeResult(r sqlc.Resume, err error) (domain.Resume, error) {
	if err != nil {
		return domain.Resume{}, notFound(err)
	}
	return toResume(r)
}

func (r *txRepo) ListResumes(ctx context.Context, profileID uuid.UUID) ([]domain.Resume, error) {
	rows, err := r.q.ListResumes(ctx, profileID)
	if err != nil {
		return nil, err
	}
	out := make([]domain.Resume, len(rows))
	for i, row := range rows {
		if out[i], err = toResume(row); err != nil {
			return nil, err
		}
	}
	return out, nil
}

func (r *txRepo) Resume(ctx context.Context, profileID, id uuid.UUID) (domain.Resume, error) {
	return resumeResult(r.q.ResumeByID(ctx, sqlc.ResumeByIDParams{ID: id, ProfileID: profileID}))
}

func (r *txRepo) PrimaryResume(ctx context.Context, profileID uuid.UUID) (domain.Resume, error) {
	return resumeResult(r.q.PrimaryResume(ctx, profileID))
}

func (r *txRepo) InsertResume(ctx context.Context, res domain.Resume) error {
	return r.q.InsertResume(ctx, sqlc.InsertResumeParams{
		ID: res.ID, ProfileID: res.ProfileID, FileUrl: res.ObjectKey, FileName: res.FileName, FileType: res.FileType,
		FileSizeKb: domain.Int32(res.FileSizeKB), ChecksumSha256: res.SHA256, IsPrimary: res.IsPrimary, UploadedAt: res.UploadedAt,
	})
}

func (r *txRepo) ClearPrimaryResume(ctx context.Context, profileID uuid.UUID, at time.Time) error {
	return r.q.ClearPrimaryResume(ctx, sqlc.ClearPrimaryResumeParams{ProfileID: profileID, UpdatedAt: at})
}

func (r *txRepo) SetPrimaryResume(ctx context.Context, profileID, id uuid.UUID, at time.Time) error {
	return r.q.SetResumePrimary(ctx, sqlc.SetResumePrimaryParams{ID: id, ProfileID: profileID, UpdatedAt: at})
}

func (r *txRepo) SoftDeleteResume(ctx context.Context, profileID, id uuid.UUID, at time.Time) error {
	return r.q.SoftDeleteResume(ctx, sqlc.SoftDeleteResumeParams{ID: id, ProfileID: profileID, DeletedAt: &at})
}

func (r *txRepo) NewestResume(ctx context.Context, profileID uuid.UUID) (domain.Resume, error) {
	return resumeResult(r.q.NewestResume(ctx, profileID))
}

func (r *txRepo) ResetResumeParse(ctx context.Context, profileID, id uuid.UUID, at time.Time) error {
	return r.q.ResetResumeParse(ctx, sqlc.ResetResumeParseParams{ID: id, ProfileID: profileID, UpdatedAt: at})
}

func (r *txRepo) ClaimPendingResume(ctx context.Context, now, leaseBefore time.Time) (domain.Resume, error) {
	return resumeResult(r.q.ClaimPendingResume(ctx, sqlc.ClaimPendingResumeParams{Now: &now, LeaseBefore: &leaseBefore}))
}

func (r *txRepo) LockResume(ctx context.Context, id uuid.UUID) (domain.Resume, bool, error) {
	row, err := r.q.ResumeForParseResult(ctx, id)
	if err != nil {
		return domain.Resume{}, false, notFound(err)
	}
	res, err := toResume(row)
	return res, row.DeletedAt != nil, err
}

func (r *txRepo) FinishResumeParse(ctx context.Context, id uuid.UUID, status string, data *domain.ParsedResume, errCode *string, at time.Time) error {
	var raw []byte
	if data != nil {
		var err error
		if raw, err = toJSON(data); err != nil {
			return err
		}
	}
	return r.q.FinishResumeParse(ctx, sqlc.FinishResumeParseParams{ID: id, ParseStatus: status, ParsedData: raw, ParseErrorCode: errCode, UpdatedAt: at})
}

func (r *txRepo) ListVideoCvs(ctx context.Context, profileID uuid.UUID) ([]domain.VideoCv, error) {
	rows, err := r.q.ListVideoCvs(ctx, profileID)
	out := make([]domain.VideoCv, len(rows))
	for i, v := range rows {
		d := 0
		if v.DurationSeconds != nil {
			d = int(*v.DurationSeconds)
		}
		out[i] = domain.VideoCv{
			ID: v.ID, ProfileID: v.ProfileID, ObjectKey: v.VideoUrl, ThumbnailKey: v.ThumbnailUrl, DurationSeconds: d,
			FileType: v.FileType, UploadedAt: v.UploadedAt,
		}
	}
	return out, err
}

func (r *txRepo) InsertVideoCv(ctx context.Context, v domain.VideoCv) error {
	d := domain.Int32(v.DurationSeconds)
	return r.q.InsertVideoCv(ctx, sqlc.InsertVideoCvParams{
		ID: v.ID, ProfileID: v.ProfileID, VideoUrl: v.ObjectKey, DurationSeconds: &d, FileType: v.FileType, UploadedAt: v.UploadedAt,
	})
}

func (r *txRepo) SoftDeleteVideoCv(ctx context.Context, profileID, id uuid.UUID, at time.Time) (bool, error) {
	n, err := r.q.SoftDeleteVideoCv(ctx, sqlc.SoftDeleteVideoCvParams{ID: id, ProfileID: profileID, DeletedAt: &at})
	return n == 1, err
}
