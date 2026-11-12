package httptransport

import (
	"context"

	"github.com/Skirja/findme-jobfinding/services/ai/internal/app/recommend"
	"github.com/Skirja/findme-jobfinding/services/ai/internal/domain"
	"github.com/Skirja/findme-jobfinding/services/ai/internal/transport/http/gen"
)

func optString(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

func optInt64(n int64) *int64 {
	if n <= 0 {
		return nil
	}
	return &n
}

func toRecommendation(v recommend.View) gen.Recommendation {
	j, org := v.Job, v.Job.Organization
	return gen.Recommendation{
		Id: v.ID, MatchScore: v.Score, MatchReasons: nonNil(v.ReasonTexts),
		MatchedSkills: nonNil(v.MatchedSkills), GapSkills: nonNil(v.GapSkills), GeneratedAt: v.GeneratedAt,
		Job: gen.RecommendedJob{
			Id: v.JobID, Slug: j.Slug, Title: j.Title,
			EmploymentType: gen.RecommendedJobEmploymentType(j.EmploymentType), ExperienceLevel: gen.RecommendedJobExperienceLevel(j.ExperienceLevel),
			LocationCity: optString(j.City), LocationProvince: optString(j.Province), IsRemote: j.IsRemote,
			SalaryMin: optInt64(j.SalaryMin), SalaryMax: optInt64(j.SalaryMax), Status: gen.RecommendedJobStatus(recommend.JobStatusActive),
			Visibility: gen.RecommendedJobVisibility(visibility(j.Visibility)),
			Organization: gen.RecommendationOrganization{
				Id: org.ID, Type: gen.RecommendationOrganizationType(org.Type), Name: org.Name,
				LogoUrl: optString(v.LogoURL), Verified: org.Verified,
			},
		},
	}
}

// ListRecommendations implements FR-601–FR-607.
func (s *Server) ListRecommendations(ctx context.Context, req gen.ListRecommendationsRequestObject) (gen.ListRecommendationsResponseObject, error) {
	a, err := actor(ctx)
	if err != nil {
		return nil, err
	}
	q := recommend.Query{
		Limit: domain.RecommendationDefLimit, MinScore: domain.RecommendationDefMinimum,
		Lang: language(req.Params.AcceptLanguage),
	}
	if req.Params.Limit != nil {
		q.Limit = int(*req.Params.Limit)
	}
	if req.Params.MinScore != nil {
		q.MinScore = *req.Params.MinScore
	}
	if req.Params.Cursor != nil {
		q.Cursor = *req.Params.Cursor
	}
	p, err := s.recommend.List(ctx, a, q)
	if err != nil {
		return nil, mapErr(err)
	}
	items := make([]gen.Recommendation, len(p.Items))
	for i, v := range p.Items {
		items[i] = toRecommendation(v)
	}
	return gen.ListRecommendations200JSONResponse{Success: true, Data: items, Meta: gen.CursorMeta{
		NextCursor: optString(p.NextCursor), HasMore: p.HasMore, Limit: toInt32(p.Limit),
	}}, nil
}

// DismissRecommendation implements FR-605.
func (s *Server) DismissRecommendation(ctx context.Context, req gen.DismissRecommendationRequestObject) (gen.DismissRecommendationResponseObject, error) {
	a, err := actor(ctx)
	if err != nil {
		return nil, err
	}
	if err := s.recommend.Dismiss(ctx, a, req.RecommendationId); err != nil {
		return nil, mapErr(err)
	}
	return gen.DismissRecommendation200JSONResponse{Success: true, Data: gen.DismissedRecommendation{
		Id: req.RecommendationId, IsDismissed: true,
	}}, nil
}

// visibility of a snapshot; rows stored before S13's campus support have
// none and are public.
func visibility(v string) string {
	if v == "" {
		return domain.VisibilityPublic
	}
	return v
}
