// Package resume is the resume analyzer use case (FR-611–FR-617,
// ADR-0024): it reads a seeker's resume through User, extracts its text,
// asks the LLM for the targeted role, its expected keywords, suggestions and
// format issues, scores the resume deterministically (score.go) and stores
// the analysis with its outbox event.
package resume

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"time"

	"github.com/google/uuid"

	"github.com/Skirja/findme-jobfinding/packages/go-kit/outbox"
	"github.com/Skirja/findme-jobfinding/services/ai/internal/domain"
)

// ErrUnreadable is a resume file whose text cannot be extracted: corrupt,
// too large, of another type, or without text (a scan).
var ErrUnreadable = errors.New("resume unreadable")

// SubjectAnalysisCompleted is the analysis event (API.md §14).
const SubjectAnalysisCompleted = "findme.resume.analysis_completed.v1"

// ResumeFile is the owner-checked metadata of one resume (User
// GetResumeForAnalysis).
type ResumeFile struct {
	ID          uuid.UUID
	FileName    string
	ContentType string
	Checksum    string
	DownloadURL string
}

// ProfileSkill is one skill on the seeker's profile.
type ProfileSkill struct {
	Name  string
	Level string
}

// Resumes reads owner-checked resumes; another user's or a missing resume
// is domain.ErrNotFound, an unreachable User domain.ErrUnavailable.
type Resumes interface {
	ResumeForAnalysis(ctx context.Context, userID, resumeID uuid.UUID) (ResumeFile, error)
}

// Files downloads a presigned URL, at most limit bytes (more is
// ErrUnreadable).
type Files interface {
	Download(ctx context.Context, url string, limit int64) ([]byte, error)
}

// Extractor returns the text of a PDF or DOCX file, one line per row or
// paragraph; a file without text is ErrUnreadable.
type Extractor interface {
	Extract(contentType string, data []byte) (string, error)
}

// Profiles reads the seeker's profile skills.
type Profiles interface {
	Skills(ctx context.Context, userID uuid.UUID) ([]ProfileSkill, error)
}

// LLM returns the schema-validated JSON answer of a prompt.
type LLM interface {
	Generate(ctx context.Context, p domain.Prompt) (json.RawMessage, error)
}

// Store persists analyses. GetAnalysis of another user's analysis is
// domain.ErrNotFound.
type Store interface {
	SaveAnalysis(ctx context.Context, a domain.ResumeAnalysis, ev outbox.Event) error
	ListAnalyses(ctx context.Context, userID uuid.UUID, resumeID *uuid.UUID, limit, offset int) ([]domain.ResumeAnalysis, int64, error)
	GetAnalysis(ctx context.Context, userID, id uuid.UUID) (domain.ResumeAnalysis, error)
}

// Deps are the ports of the use case.
type Deps struct {
	Resumes   Resumes
	Files     Files
	Extractor Extractor
	Profiles  Profiles
	LLM       LLM
	Store     Store
	Clock     func() time.Time
	Logger    *slog.Logger
}

// Config bounds the work of one analysis.
type Config struct {
	// MaxFileBytes is the largest resume downloaded (5 MB, like uploads).
	MaxFileBytes int64
	// MaxTextChars is the most resume text sent to the LLM.
	MaxTextChars int
}

// DefaultConfig returns the ADR-0024 limits.
func DefaultConfig() Config {
	return Config{MaxFileBytes: 5 << 20, MaxTextChars: 12000}
}
