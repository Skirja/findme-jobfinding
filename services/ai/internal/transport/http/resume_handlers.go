package httptransport

import (
	"context"
	"math"

	"github.com/google/uuid"

	"github.com/Skirja/findme-jobfinding/services/ai/internal/domain"
	"github.com/Skirja/findme-jobfinding/services/ai/internal/transport/http/gen"
)

// Default page sizes (contract defaults).
const (
	defaultPage    = 1
	defaultPerPage = 10
)

func toInt32(n int) int32 { return int32(min(max(n, math.MinInt32), math.MaxInt32)) }

func pageArgs(page *gen.Page, perPage *gen.HistoryPerPage) (int, int) {
	p, pp := defaultPage, defaultPerPage
	if page != nil {
		p = int(*page)
	}
	if perPage != nil {
		pp = int(*perPage)
	}
	return p, pp
}

func pageMeta(page, perPage int, total int64) gen.PageMeta {
	pages := (total + int64(perPage) - 1) / int64(perPage)
	return gen.PageMeta{Page: toInt32(page), PerPage: toInt32(perPage), Total: total, TotalPages: toInt32(int(min(pages, math.MaxInt32)))}
}

func toAnalysis(a domain.ResumeAnalysis) gen.ResumeAnalysis {
	sg := make([]gen.Suggestion, len(a.Suggestions))
	for i, s := range a.Suggestions {
		sg[i] = gen.Suggestion{Type: gen.SuggestionType(s.Type), Severity: gen.Priority(s.Severity), Message: s.Message, Suggestion: s.Suggestion}
	}
	return gen.ResumeAnalysis{
		Id: a.ID, ResumeId: a.ResumeID, ResumeFileName: a.ResumeFileName, AtsScore: toInt32(a.ATSScore),
		ScoreBreakdown: gen.ScoreBreakdown{
			Keywords: toInt32(a.Breakdown.Keywords), Sections: toInt32(a.Breakdown.Sections),
			Format: toInt32(a.Breakdown.Format), Length: toInt32(a.Breakdown.Length),
		},
		Suggestions: sg, KeywordsFound: nonNil(a.KeywordsFound), KeywordsMissing: nonNil(a.KeywordsMissing),
		FormatIssues: nonNil(a.FormatIssues), Language: gen.Language(a.Language), AnalyzedAt: a.AnalyzedAt,
	}
}

func nonNil[T any](s []T) []T {
	if s == nil {
		return []T{}
	}
	return s
}

// AnalyzeResume implements FR-611–FR-617.
func (s *Server) AnalyzeResume(ctx context.Context, req gen.AnalyzeResumeRequestObject) (gen.AnalyzeResumeResponseObject, error) {
	a, err := actor(ctx)
	if err != nil {
		return nil, err
	}
	out, err := s.resume.Analyze(ctx, a, req.Body.ResumeId, language(req.Params.AcceptLanguage))
	if err != nil {
		return nil, mapErr(err)
	}
	return gen.AnalyzeResume200JSONResponse{Success: true, Data: toAnalysis(out)}, nil
}

// ListResumeAnalyses implements FR-616.
func (s *Server) ListResumeAnalyses(ctx context.Context, req gen.ListResumeAnalysesRequestObject) (gen.ListResumeAnalysesResponseObject, error) {
	a, err := actor(ctx)
	if err != nil {
		return nil, err
	}
	page, perPage := pageArgs(req.Params.Page, req.Params.PerPage)
	var resumeID *uuid.UUID
	if req.Params.ResumeId != nil {
		id := *req.Params.ResumeId
		resumeID = &id
	}
	p, err := s.resume.List(ctx, a, resumeID, page, perPage)
	if err != nil {
		return nil, mapErr(err)
	}
	items := make([]gen.ResumeAnalysis, len(p.Items))
	for i, it := range p.Items {
		items[i] = toAnalysis(it)
	}
	return gen.ListResumeAnalyses200JSONResponse{Success: true, Data: items, Meta: pageMeta(p.Page, p.PerPage, p.Total)}, nil
}

// GetResumeAnalysis implements FR-616.
func (s *Server) GetResumeAnalysis(ctx context.Context, req gen.GetResumeAnalysisRequestObject) (gen.GetResumeAnalysisResponseObject, error) {
	a, err := actor(ctx)
	if err != nil {
		return nil, err
	}
	out, err := s.resume.Get(ctx, a, req.AnalysisId)
	if err != nil {
		return nil, mapErr(err)
	}
	return gen.GetResumeAnalysis200JSONResponse{Success: true, Data: toAnalysis(out)}, nil
}
