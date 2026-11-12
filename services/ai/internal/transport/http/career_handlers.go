package httptransport

import (
	"context"

	"github.com/Skirja/findme-jobfinding/services/ai/internal/domain"
	"github.com/Skirja/findme-jobfinding/services/ai/internal/transport/http/gen"
)

func toResources(rs []domain.Resource) []gen.Resource {
	out := make([]gen.Resource, len(rs))
	for i, r := range rs {
		out[i] = gen.Resource{Type: gen.ResourceType(r.Type), Title: r.Title, Url: r.URL}
	}
	return out
}

func toCareerPath(p domain.CareerPath) gen.CareerPath {
	cur := make([]gen.CurrentSkill, len(p.CurrentSkills))
	for i, c := range p.CurrentSkills {
		cur[i] = gen.CurrentSkill{Name: c.Name, Level: gen.SkillLevel(c.Level)}
	}
	gaps := make([]gen.GapSkill, len(p.GapSkills))
	for i, g := range p.GapSkills {
		gaps[i] = gen.GapSkill{Name: g.Name, Priority: gen.Priority(g.Priority), EstimatedTime: g.EstimatedTime}
	}
	steps := make([]gen.PathStep, len(p.SuggestedPath))
	for i, s := range p.SuggestedPath {
		steps[i] = gen.PathStep{
			Step: toInt32(s.Step), Title: s.Title, Description: s.Description,
			Resources: toResources(s.Resources), EstimatedTime: s.EstimatedTime,
		}
	}
	return gen.CareerPath{
		Id: p.ID, TargetRole: p.TargetRole, CurrentSkills: cur, GapSkills: gaps, SuggestedPath: steps,
		Resources: toResources(p.Resources), Language: gen.Language(p.Language), GeneratedAt: p.GeneratedAt,
	}
}

// CreateCareerGuide implements FR-621–FR-625.
func (s *Server) CreateCareerGuide(ctx context.Context, req gen.CreateCareerGuideRequestObject) (gen.CreateCareerGuideResponseObject, error) {
	a, err := actor(ctx)
	if err != nil {
		return nil, err
	}
	out, err := s.career.Guide(ctx, a, req.Body.TargetRole, language(req.Params.AcceptLanguage))
	if err != nil {
		return nil, mapErr(err)
	}
	return gen.CreateCareerGuide200JSONResponse{Success: true, Data: toCareerPath(out)}, nil
}

// ListCareerPaths implements FR-625.
func (s *Server) ListCareerPaths(ctx context.Context, req gen.ListCareerPathsRequestObject) (gen.ListCareerPathsResponseObject, error) {
	a, err := actor(ctx)
	if err != nil {
		return nil, err
	}
	page, perPage := pageArgs(req.Params.Page, req.Params.PerPage)
	p, err := s.career.List(ctx, a, page, perPage)
	if err != nil {
		return nil, mapErr(err)
	}
	items := make([]gen.CareerPath, len(p.Items))
	for i, it := range p.Items {
		items[i] = toCareerPath(it)
	}
	return gen.ListCareerPaths200JSONResponse{Success: true, Data: items, Meta: pageMeta(p.Page, p.PerPage, p.Total)}, nil
}

// GetCareerPath implements FR-625.
func (s *Server) GetCareerPath(ctx context.Context, req gen.GetCareerPathRequestObject) (gen.GetCareerPathResponseObject, error) {
	a, err := actor(ctx)
	if err != nil {
		return nil, err
	}
	out, err := s.career.Get(ctx, a, req.CareerPathId)
	if err != nil {
		return nil, mapErr(err)
	}
	return gen.GetCareerPath200JSONResponse{Success: true, Data: toCareerPath(out)}, nil
}

// AnalyzeSkillGap implements the skill gap analysis of FR-621.
func (s *Server) AnalyzeSkillGap(ctx context.Context, req gen.AnalyzeSkillGapRequestObject) (gen.AnalyzeSkillGapResponseObject, error) {
	a, err := actor(ctx)
	if err != nil {
		return nil, err
	}
	lang := language(req.Params.AcceptLanguage)
	var g domain.SkillGap
	switch b := req.Body; {
	case b.TargetJobId != nil && b.TargetRole != nil:
		// Exactly one target (ADR-0025 §13).
		return nil, mapErr(&domain.FieldError{Field: "target_job_id", Code: domain.CodeInvalid})
	case b.TargetJobId != nil:
		g, err = s.career.SkillGapForJob(ctx, a, *b.TargetJobId, lang)
	case b.TargetRole != nil:
		g, err = s.career.SkillGap(ctx, a, *b.TargetRole, lang)
	default:
		return nil, mapErr(&domain.FieldError{Field: "target_role", Code: domain.CodeRequired})
	}
	if err != nil {
		return nil, mapErr(err)
	}
	gaps := make([]gen.SkillGapItem, len(g.GapSkills))
	for i, it := range g.GapSkills {
		gaps[i] = gen.SkillGapItem{Skill: it.Skill, Priority: gen.Priority(it.Priority), EstimatedTime: it.EstimatedTime}
	}
	return gen.AnalyzeSkillGap200JSONResponse{Success: true, Data: gen.SkillGap{
		TargetRole: g.TargetRole, CurrentSkills: nonNil(g.CurrentSkills), RequiredSkills: nonNil(g.RequiredSkills),
		GapSkills: gaps, MatchedPercentage: g.MatchedPercentage,
	}}, nil
}
