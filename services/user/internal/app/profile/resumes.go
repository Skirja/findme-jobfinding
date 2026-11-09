package profile

import (
	"context"
	"errors"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/Skirja/findme-jobfinding/services/user/internal/domain"
)

// ResumeView is a resume with its presigned download URL.
type ResumeView struct {
	domain.Resume
	URL string
}

func (s *Service) resumeView(ctx context.Context, r domain.Resume) (ResumeView, error) {
	u, err := s.d.Objects.PresignGet(ctx, UploadResume, r.ObjectKey)
	if err != nil {
		return ResumeView{}, err
	}
	return ResumeView{Resume: r, URL: u.URL}, nil
}

func (s *Service) resumeViews(ctx context.Context, list []domain.Resume) ([]ResumeView, error) {
	out := make([]ResumeView, len(list))
	for i, r := range list {
		v, err := s.resumeView(ctx, r)
		if err != nil {
			return nil, err
		}
		out[i] = v
	}
	return out, nil
}

// ListResumes lists the caller's resumes, newest first (FR-208, FR-209).
func (s *Service) ListResumes(ctx context.Context, a Actor) ([]ResumeView, error) {
	var list []domain.Resume
	err := s.read(ctx, a, seekerOnly, func(ctx context.Context, tx Tx, p domain.Profile) error {
		var err error
		list, err = tx.ListResumes(ctx, p.ID)
		return err
	})
	if err != nil {
		return nil, err
	}
	return s.resumeViews(ctx, list)
}

// ConfirmResume stores an uploaded resume and queues its parse (FR-208).
// The first resume, or one confirmed with primary, becomes the primary
// resume (FR-209). fileName overrides the name given at presign when set.
func (s *Service) ConfirmResume(ctx context.Context, a Actor, key, fileName string, primary bool) (ResumeView, error) {
	if err := allow(a, seekerOnly); err != nil {
		return ResumeView{}, err
	}
	up, err := s.takeUpload(ctx, a, UploadResume, key)
	if err != nil {
		return ResumeView{}, err
	}
	if strings.TrimSpace(fileName) == "" {
		fileName = up.FileName
	}
	var r domain.Resume
	err = s.mutate(ctx, a, seekerOnly, func(ctx context.Context, tx Tx, p *domain.Profile, k *counter) error {
		c, err := k.get(ctx)
		if err != nil {
			return err
		}
		if err := checkCap(c.Resumes, s.cfg.MaxItems); err != nil {
			return err
		}
		now := s.now()
		r = domain.Resume{
			ID: newID(), ProfileID: p.ID, ObjectKey: up.Key, FileName: cleanFileName(fileName), FileType: up.Ext,
			FileSizeKB: sizeKB(up.Size), SHA256: up.SHA256, ParseStatus: domain.ParsePending,
			IsPrimary: primary || c.Resumes == 0, UploadedAt: now, UpdatedAt: now,
		}
		if r.IsPrimary {
			if err := tx.ClearPrimaryResume(ctx, p.ID, now); err != nil {
				return err
			}
		}
		if err := tx.InsertResume(ctx, r); err != nil {
			return err
		}
		k.add(func(c *domain.Counts) { c.Resumes++ })
		return nil
	})
	if err != nil {
		s.deleteObject(ctx, UploadResume, up.Key)
		return ResumeView{}, err
	}
	s.d.Kick()
	return s.resumeView(ctx, r)
}

// SetPrimaryResume makes one of the caller's resumes the only primary one
// (FR-209). The profile row lock serializes concurrent switches.
func (s *Service) SetPrimaryResume(ctx context.Context, a Actor, id uuid.UUID) (ResumeView, error) {
	var r domain.Resume
	err := s.mutate(ctx, a, seekerOnly, func(ctx context.Context, tx Tx, p *domain.Profile, _ *counter) error {
		var err error
		if r, err = tx.Resume(ctx, p.ID, id); err != nil {
			return err
		}
		now := s.now()
		if err := tx.ClearPrimaryResume(ctx, p.ID, now); err != nil {
			return err
		}
		r.IsPrimary, r.UpdatedAt = true, now
		return tx.SetPrimaryResume(ctx, p.ID, id, now)
	})
	if err != nil {
		return ResumeView{}, err
	}
	return s.resumeView(ctx, r)
}

// DeleteResume soft-deletes one of the caller's resumes. When it was the
// primary one, the newest remaining resume becomes primary. Applications
// keep their own snapshot (FR-341).
func (s *Service) DeleteResume(ctx context.Context, a Actor, id uuid.UUID) error {
	return s.mutate(ctx, a, seekerOnly, func(ctx context.Context, tx Tx, p *domain.Profile, _ *counter) error {
		r, err := tx.Resume(ctx, p.ID, id)
		if err != nil {
			return err
		}
		now := s.now()
		if err := tx.SoftDeleteResume(ctx, p.ID, id, now); err != nil {
			return err
		}
		if !r.IsPrimary {
			return nil
		}
		next, err := tx.NewestResume(ctx, p.ID)
		if isNotFound(err) {
			return nil
		}
		if err != nil {
			return err
		}
		return tx.SetPrimaryResume(ctx, p.ID, next.ID, now)
	})
}

// RetryParse queues another parse of a resume whose parse failed (FR-208).
func (s *Service) RetryParse(ctx context.Context, a Actor, id uuid.UUID) (ResumeView, error) {
	var r domain.Resume
	err := s.mutate(ctx, a, seekerOnly, func(ctx context.Context, tx Tx, p *domain.Profile, _ *counter) error {
		var err error
		if r, err = tx.Resume(ctx, p.ID, id); err != nil {
			return err
		}
		if r.ParseStatus != domain.ParseFailed {
			return domain.ErrParseNotRetryable
		}
		now := s.now()
		r.ParseStatus, r.ParseErrorCode, r.LastParseAttemptAt, r.UpdatedAt = domain.ParsePending, nil, nil, now
		return tx.ResetResumeParse(ctx, p.ID, id, now)
	})
	if err != nil {
		return ResumeView{}, err
	}
	s.d.Kick()
	return s.resumeView(ctx, r)
}

// ResumeFile is an owner-checked resume with a short-lived download URL,
// for the gRPC reads of Job and AI.
type ResumeFile struct {
	domain.Resume
	ContentType string
	DownloadURL string
	Expires     time.Time
}

// ResumeForService returns userID's resume (or primary resume) to Job or
// AI (GetApplicationResume, GetResumeForAnalysis). A resume of another
// user is ErrNotFound, never revealed; a user without any resume asked for
// the primary one is ErrNoPrimaryResume. The download URL is signed for
// the services' storage endpoint, not the browser's.
func (s *Service) ResumeForService(ctx context.Context, userID, resumeID uuid.UUID, usePrimary bool) (ResumeFile, error) {
	var r domain.Resume
	err := s.d.Store.InTx(ctx, func(ctx context.Context, tx Tx) error {
		p, err := tx.ProfileByUserID(ctx, userID)
		if err != nil {
			return err
		}
		if usePrimary {
			r, err = tx.PrimaryResume(ctx, p.ID)
			if isNotFound(err) {
				return domain.ErrNoPrimaryResume
			}
		} else {
			r, err = tx.Resume(ctx, p.ID, resumeID)
		}
		return err
	})
	if err != nil {
		return ResumeFile{}, err
	}
	u, err := s.d.Objects.PresignGetInternal(ctx, UploadResume, r.ObjectKey)
	if err != nil {
		return ResumeFile{}, err
	}
	return ResumeFile{Resume: r, ContentType: r.ContentType(), DownloadURL: u.URL, Expires: u.Expires}, nil
}

// ParseNext parses one pending resume and reports whether there was one.
//
// The resume is leased in a first transaction, read and parsed outside any
// transaction, and the result is written in a second transaction that
// locks the resume and its profile. A successful parse applies the result
// to the profile in that one transaction; a failed parse writes only the
// status and a safe code, never profile data (FR-208). A resume deleted,
// reset or leased again meanwhile is left alone. A file that cannot be read
// from storage fails with STORAGE_UNAVAILABLE and a parse slower than
// ParseTimeout with TIMEOUT, so no resume stays pending forever; the seeker
// can retry either. Only a shutdown leaves the resume leased, to be picked
// up again when the lease expires.
func (s *Service) ParseNext(ctx context.Context) (bool, error) {
	var r domain.Resume
	err := s.d.Store.InTx(ctx, func(ctx context.Context, tx Tx) error {
		now := s.now()
		var err error
		r, err = tx.ClaimPendingResume(ctx, now, now.Add(-s.cfg.ParseLease))
		return err
	})
	if isNotFound(err) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	var (
		parsed domain.ParsedResume
		perr   error
	)
	data, err := s.d.Objects.Get(ctx, UploadResume, r.ObjectKey)
	if err != nil {
		if ctx.Err() != nil {
			return true, ctx.Err()
		}
		s.d.Logger.WarnContext(ctx, "resume read failed", "resume_id", r.ID, "error", err)
		perr = &domain.ParseError{Code: domain.ParseErrStorage}
	} else {
		parsed, perr = s.parseWithTimeout(ctx, r.FileType, data)
		if ctx.Err() != nil {
			return true, ctx.Err()
		}
	}
	var pe *domain.ParseError
	if perr != nil && !errors.As(perr, &pe) {
		pe = &domain.ParseError{Code: domain.ParseErrUnreadable}
		s.d.Logger.WarnContext(ctx, "resume parser error", "resume_id", r.ID, "error", perr)
	}
	err = s.d.Store.InTx(ctx, func(ctx context.Context, tx Tx) error {
		cur, gone, err := tx.LockResume(ctx, r.ID)
		if err != nil {
			return err
		}
		if gone || cur.ParseStatus != domain.ParsePending || cur.LastParseAttemptAt == nil ||
			!cur.LastParseAttemptAt.Equal(*r.LastParseAttemptAt) {
			return nil
		}
		now := s.now()
		if pe != nil {
			return tx.FinishResumeParse(ctx, r.ID, domain.ParseFailed, nil, &pe.Code, now)
		}
		p, err := tx.LockProfileByID(ctx, r.ProfileID)
		if err != nil {
			return err
		}
		if err := s.applyParsed(ctx, tx, &p, parsed); err != nil {
			return err
		}
		return tx.FinishResumeParse(ctx, r.ID, domain.ParseParsed, &parsed, nil, now)
	})
	return true, err
}

// parseWithTimeout runs the parser for at most ParseTimeout. The PDF
// library does not watch the context, so a parse that overruns is left to
// finish in its goroutine while the worker moves on with TIMEOUT.
func (s *Service) parseWithTimeout(ctx context.Context, fileType string, data []byte) (domain.ParsedResume, error) {
	pctx, cancel := context.WithTimeout(ctx, s.cfg.ParseTimeout)
	defer cancel()
	type result struct {
		p   domain.ParsedResume
		err error
	}
	done := make(chan result, 1)
	go func() {
		p, err := s.d.Parser.Parse(pctx, fileType, data)
		done <- result{p, err}
	}()
	select {
	case r := <-done:
		return r.p, r.err
	case <-pctx.Done():
		if ctx.Err() != nil {
			return domain.ParsedResume{}, ctx.Err()
		}
		return domain.ParsedResume{}, &domain.ParseError{Code: domain.ParseErrTimeout}
	}
}

// applyParsed adds what a parse found to the profile (FR-208):
//   - skills that match the master list by name, at level beginner, unless
//     already on the profile;
//   - experiences and educations with a start date, unless an entry with
//     the same organization and start date exists; an education needs a
//     recognised degree; an entry without an end date is current.
//
// Name and email are not applied: the name was given at registration and
// the email belongs to Auth. Entries that fail validation or exceed a cap
// are skipped; every write happens in the caller's transaction.
func (s *Service) applyParsed(ctx context.Context, tx Tx, p *domain.Profile, parsed domain.ParsedResume) error {
	c, err := tx.Counts(ctx, p.ID)
	if err != nil {
		return err
	}
	now := s.now()
	changed := false

	skillsAdded := false
	if len(parsed.Skills) > 0 {
		names := make([]string, 0, len(parsed.Skills))
		for _, n := range parsed.Skills {
			names = append(names, strings.ToLower(strings.TrimSpace(n)))
		}
		matched, err := tx.SkillsByNames(ctx, names)
		if err != nil {
			return err
		}
		for _, sk := range matched {
			if c.Skills >= s.cfg.MaxItems {
				break
			}
			added, err := tx.InsertUserSkillIfAbsent(ctx, domain.UserSkill{ID: newID(), ProfileID: p.ID, SkillID: sk.ID, Level: "beginner"}, now)
			if err != nil {
				return err
			}
			if added {
				c.Skills++
				skillsAdded = true
			}
		}
	}

	for _, e := range parsed.Experience {
		if e.StartDate == nil || c.Experiences >= s.cfg.MaxItems {
			continue
		}
		f := domain.ExperienceFields{
			CompanyName: strings.TrimSpace(e.CompanyName), Position: strings.TrimSpace(e.Position),
			EmploymentType: guessEmploymentType(e.Position), StartDate: *e.StartDate, EndDate: e.EndDate,
			IsCurrent: e.EndDate == nil, Achievements: []string{},
		}
		if f.Validate() != nil {
			continue
		}
		exists, err := tx.ExperienceExists(ctx, p.ID, f.CompanyName, f.Position, f.StartDate)
		if err != nil {
			return err
		}
		if exists {
			continue
		}
		if err := tx.InsertExperience(ctx, domain.Experience{ID: newID(), ProfileID: p.ID, ExperienceFields: f, CreatedAt: now, UpdatedAt: now}); err != nil {
			return err
		}
		c.Experiences++
		changed = true
	}

	for _, e := range parsed.Education {
		if e.StartDate == nil || e.Degree == nil || c.Educations >= s.cfg.MaxItems {
			continue
		}
		f := domain.EducationFields{
			Institution: strings.TrimSpace(e.Institution), Degree: *e.Degree, StartDate: *e.StartDate,
			EndDate: e.EndDate, IsCurrent: e.EndDate == nil,
		}
		if f.Validate() != nil {
			continue
		}
		exists, err := tx.EducationExists(ctx, p.ID, f.Institution, f.StartDate)
		if err != nil {
			return err
		}
		if exists {
			continue
		}
		if err := tx.InsertEducation(ctx, domain.Education{ID: newID(), ProfileID: p.ID, EducationFields: f, CreatedAt: now, UpdatedAt: now}); err != nil {
			return err
		}
		c.Educations++
		changed = true
	}

	if skillsAdded {
		if err := s.skillProfileUpdated(ctx, tx, p); err != nil {
			return err
		}
	} else if changed {
		if err := tx.TouchProfile(ctx, p.ID, now); err != nil {
			return err
		}
	}
	return s.setCompleteness(ctx, tx, p, c)
}

// guessEmploymentType reads an internship from the position title.
func guessEmploymentType(position string) string {
	p := strings.ToLower(position)
	if slices.ContainsFunc([]string{"intern", "magang", "praktik kerja"}, func(w string) bool { return strings.Contains(p, w) }) {
		return "internship"
	}
	return "full_time"
}
