package resume

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/Skirja/findme-jobfinding/packages/go-kit/outbox"
	"github.com/Skirja/findme-jobfinding/packages/go-kit/s3x"
	"github.com/Skirja/findme-jobfinding/services/ai/internal/domain"
)

// Service runs the resume analyzer.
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

// Page is one page of analyses.
type Page struct {
	Items   []domain.ResumeAnalysis
	Total   int64
	Page    int
	PerPage int
}

// analysisEvent is the data of findme.resume.analysis_completed.v1.
type analysisEvent struct {
	UserID     uuid.UUID `json:"user_id"`
	ResumeID   uuid.UUID `json:"resume_id"`
	AnalysisID uuid.UUID `json:"analysis_id"`
	ATSScore   int       `json:"ats_score"`
	AnalyzedAt time.Time `json:"analyzed_at"`
}

func seekerOnly(a domain.Actor) error {
	if a.Role != domain.RoleSeeker {
		return domain.ErrRoleNotAllowed
	}
	return nil
}

var errUnreadable = &domain.FieldError{Field: "resume_id", Code: domain.CodeUnreadable}

// Analyze analyzes one of the caller's resumes (FR-611–FR-617): owner check
// through User, download, checksum and magic-byte check, text extraction,
// one LLM prompt, the deterministic score, then the analysis and its event
// in one transaction.
func (s *Service) Analyze(ctx context.Context, a domain.Actor, resumeID uuid.UUID, lang domain.Language) (domain.ResumeAnalysis, error) {
	if err := seekerOnly(a); err != nil {
		return domain.ResumeAnalysis{}, err
	}
	f, err := s.d.Resumes.ResumeForAnalysis(ctx, a.UserID, resumeID)
	if err != nil {
		return domain.ResumeAnalysis{}, err
	}
	body, err := s.d.Files.Download(ctx, f.DownloadURL, s.cfg.MaxFileBytes)
	if errors.Is(err, ErrUnreadable) {
		return domain.ResumeAnalysis{}, errUnreadable
	}
	if err != nil {
		return domain.ResumeAnalysis{}, err
	}
	sum := sha256.Sum256(body)
	checksum := hex.EncodeToString(sum[:])
	if !strings.EqualFold(checksum, f.Checksum) {
		// The transfer does not match what User stored: try again later.
		s.d.Logger.WarnContext(ctx, "resume checksum mismatch", "resume_id", f.ID.String())
		return domain.ResumeAnalysis{}, fmt.Errorf("%w: resume checksum mismatch", domain.ErrUnavailable)
	}
	kind, err := s3x.SniffMagic(bytes.NewReader(body), s3x.ResumeKinds)
	if err != nil {
		return domain.ResumeAnalysis{}, errUnreadable
	}
	text, err := s.d.Extractor.Extract(s3x.MIME(kind), body)
	if errors.Is(err, ErrUnreadable) {
		return domain.ResumeAnalysis{}, errUnreadable
	}
	if err != nil {
		return domain.ResumeAnalysis{}, err
	}

	// Profile skills only widen the keyword reference; without them the
	// analysis still works.
	var skillNames []string
	skills, err := s.d.Profiles.Skills(ctx, a.UserID)
	if err != nil {
		s.d.Logger.WarnContext(ctx, "profile skills unavailable for resume analysis", "error", err.Error())
	}
	for _, sk := range skills {
		skillNames = append(skillNames, sk.Name)
	}

	prompt, err := buildPrompt(text, skillNames, lang, s.cfg.MaxTextChars)
	if err != nil {
		return domain.ResumeAnalysis{}, err
	}
	raw, err := s.d.LLM.Generate(ctx, prompt)
	if err != nil {
		return domain.ResumeAnalysis{}, err
	}
	var ans llmAnswer
	if err := json.Unmarshal(raw, &ans); err != nil {
		return domain.ResumeAnalysis{}, fmt.Errorf("%w: %w", domain.ErrLLMFailed, err)
	}

	scored := Score(text, referenceKeywords(ans.ExpectedKeywords, skillNames), lang)
	id, err := uuid.NewV7()
	if err != nil {
		return domain.ResumeAnalysis{}, err
	}
	out := domain.ResumeAnalysis{
		ID: id, UserID: a.UserID, ResumeID: f.ID, ResumeFileName: f.FileName, ResumeChecksum: checksum,
		ATSScore: scored.Breakdown.Total(), Breakdown: scored.Breakdown,
		Suggestions:   mergeSuggestions(scored.Suggestions, ans.Suggestions),
		KeywordsFound: scored.Found, KeywordsMissing: scored.Missing,
		FormatIssues: mergeIssues(scored.Issues, ans.FormatIssues),
		Language:     lang, RawResponse: string(raw),
		AnalyzedAt: s.d.Clock().UTC().Truncate(time.Microsecond),
	}
	ev := outbox.Event{
		Subject: SubjectAnalysisCompleted, AggregateType: "resume_analysis", AggregateID: out.ID,
		Data: analysisEvent{UserID: out.UserID, ResumeID: out.ResumeID, AnalysisID: out.ID, ATSScore: out.ATSScore, AnalyzedAt: out.AnalyzedAt},
	}
	if err := s.d.Store.SaveAnalysis(ctx, out, ev); err != nil {
		return domain.ResumeAnalysis{}, err
	}
	return out, nil
}

// mergeSuggestions keeps the deterministic suggestions and up to 8 valid
// LLM ones, drops duplicate messages, sorts by severity (stable) and keeps
// 12.
func mergeSuggestions(det, llm []domain.Suggestion) []domain.Suggestion {
	out := make([]domain.Suggestion, 0, len(det)+len(llm))
	seen := map[string]bool{}
	add := func(sg domain.Suggestion) {
		sg.Message, sg.Suggestion = clip(sg.Message, maxMessageLen), clip(sg.Suggestion, maxSuggestionLen)
		key := strings.ToLower(sg.Message)
		if sg.Message == "" || sg.Suggestion == "" || sg.Severity.Rank() > 2 || seen[key] {
			return
		}
		seen[key] = true
		out = append(out, sg)
	}
	for _, sg := range det {
		add(sg)
	}
	for _, sg := range llm[:min(len(llm), maxLLMSuggestions)] {
		switch sg.Type {
		case domain.SuggestKeyword, domain.SuggestFormat, domain.SuggestLength, domain.SuggestSection, domain.SuggestContent:
			add(sg)
		}
	}
	slices.SortStableFunc(out, func(a, b domain.Suggestion) int { return a.Severity.Rank() - b.Severity.Rank() })
	return out[:min(len(out), maxSuggestions)]
}

// mergeIssues appends up to 5 LLM format issues to the deterministic ones.
func mergeIssues(det, llm []string) []string {
	out := slices.Clone(det)
	if out == nil {
		out = []string{}
	}
	seen := map[string]bool{}
	for _, s := range out {
		seen[strings.ToLower(s)] = true
	}
	n := 0
	for _, s := range llm {
		s = clip(s, maxIssueLen)
		if s == "" || seen[strings.ToLower(s)] || n >= maxLLMIssues {
			continue
		}
		seen[strings.ToLower(s)] = true
		out = append(out, s)
		n++
	}
	return out
}

// List pages through the caller's analyses, newest first (FR-616).
func (s *Service) List(ctx context.Context, a domain.Actor, resumeID *uuid.UUID, page, perPage int) (Page, error) {
	if err := seekerOnly(a); err != nil {
		return Page{}, err
	}
	page, perPage = max(page, 1), max(perPage, 1)
	items, total, err := s.d.Store.ListAnalyses(ctx, a.UserID, resumeID, perPage, (page-1)*perPage)
	if err != nil {
		return Page{}, err
	}
	return Page{Items: items, Total: total, Page: page, PerPage: perPage}, nil
}

// Get returns one of the caller's analyses (FR-616).
func (s *Service) Get(ctx context.Context, a domain.Actor, id uuid.UUID) (domain.ResumeAnalysis, error) {
	if err := seekerOnly(a); err != nil {
		return domain.ResumeAnalysis{}, err
	}
	return s.d.Store.GetAnalysis(ctx, a.UserID, id)
}
