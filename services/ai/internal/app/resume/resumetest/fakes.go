package resumetest

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"slices"
	"sync"

	"github.com/google/uuid"

	"github.com/Skirja/findme-jobfinding/packages/go-kit/outbox"
	"github.com/Skirja/findme-jobfinding/services/ai/internal/app/resume"
	"github.com/Skirja/findme-jobfinding/services/ai/internal/domain"
)

// PDFType and DOCXType are the resume content types.
const (
	PDFType  = "application/pdf"
	DOCXType = "application/vnd.openxmlformats-officedocument.wordprocessingml.document"
)

// Resumes is an in-memory User: resumes per owner, files by URL.
type Resumes struct {
	mu     sync.Mutex
	owners map[uuid.UUID]uuid.UUID
	files  map[uuid.UUID]resume.ResumeFile
	bodies map[string][]byte
	// Down makes every call fail with domain.ErrUnavailable.
	Down bool
}

// NewResumes returns an empty Resumes.
func NewResumes() *Resumes {
	return &Resumes{owners: map[uuid.UUID]uuid.UUID{}, files: map[uuid.UUID]resume.ResumeFile{}, bodies: map[string][]byte{}}
}

// Add stores a resume of owner and returns its id.
func (r *Resumes) Add(owner uuid.UUID, fileName, contentType string, body []byte) uuid.UUID {
	r.mu.Lock()
	defer r.mu.Unlock()
	id := uuid.New()
	sum := sha256.Sum256(body)
	url := "mem://" + id.String()
	r.owners[id] = owner
	r.files[id] = resume.ResumeFile{ID: id, FileName: fileName, ContentType: contentType, Checksum: hex.EncodeToString(sum[:]), DownloadURL: url}
	r.bodies[url] = body
	return id
}

// Tamper replaces the stored bytes of a resume without changing its
// checksum.
func (r *Resumes) Tamper(id uuid.UUID, body []byte) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.bodies[r.files[id].DownloadURL] = body
}

// ResumeForAnalysis implements resume.Resumes.
func (r *Resumes) ResumeForAnalysis(_ context.Context, userID, resumeID uuid.UUID) (resume.ResumeFile, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.Down {
		return resume.ResumeFile{}, domain.ErrUnavailable
	}
	if owner, ok := r.owners[resumeID]; !ok || owner != userID {
		return resume.ResumeFile{}, domain.ErrNotFound
	}
	return r.files[resumeID], nil
}

// Download implements resume.Files.
func (r *Resumes) Download(_ context.Context, url string, limit int64) ([]byte, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	b, ok := r.bodies[url]
	if !ok {
		return nil, domain.ErrUnavailable
	}
	if int64(len(b)) > limit {
		return nil, resume.ErrUnreadable
	}
	return b, nil
}

// Profiles is an in-memory profile skill source.
type Profiles struct {
	mu     sync.Mutex
	skills map[uuid.UUID][]resume.ProfileSkill
	// Down makes every call fail with domain.ErrUnavailable.
	Down bool
}

// NewProfiles returns an empty Profiles.
func NewProfiles() *Profiles { return &Profiles{skills: map[uuid.UUID][]resume.ProfileSkill{}} }

// Set replaces the skills of a user.
func (p *Profiles) Set(user uuid.UUID, skills ...resume.ProfileSkill) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.skills[user] = skills
}

// Skills implements resume.Profiles.
func (p *Profiles) Skills(_ context.Context, user uuid.UUID) ([]resume.ProfileSkill, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.Down {
		return nil, domain.ErrUnavailable
	}
	return slices.Clone(p.skills[user]), nil
}

// Store is an in-memory resume.Store that keeps the events it was given.
type Store struct {
	mu       sync.Mutex
	analyses []domain.ResumeAnalysis
	Events   []outbox.Event
}

// NewStore returns an empty Store.
func NewStore() *Store { return &Store{} }

// SaveAnalysis implements resume.Store.
func (s *Store) SaveAnalysis(_ context.Context, a domain.ResumeAnalysis, ev outbox.Event) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.analyses = append(s.analyses, a)
	s.Events = append(s.Events, ev)
	return nil
}

// ListAnalyses implements resume.Store.
func (s *Store) ListAnalyses(_ context.Context, user uuid.UUID, resumeID *uuid.UUID, limit, offset int) ([]domain.ResumeAnalysis, int64, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var mine []domain.ResumeAnalysis
	for _, a := range slices.Backward(s.analyses) {
		if a.UserID == user && (resumeID == nil || a.ResumeID == *resumeID) {
			mine = append(mine, a)
		}
	}
	total := int64(len(mine))
	if offset >= len(mine) {
		return nil, total, nil
	}
	return mine[offset:min(offset+limit, len(mine))], total, nil
}

// GetAnalysis implements resume.Store.
func (s *Store) GetAnalysis(_ context.Context, user, id uuid.UUID) (domain.ResumeAnalysis, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, a := range s.analyses {
		if a.ID == id && a.UserID == user {
			return a, nil
		}
	}
	return domain.ResumeAnalysis{}, domain.ErrNotFound
}
