package httptransport

import (
	"context"

	"github.com/Skirja/findme-jobfinding/services/ai/internal/domain"
	"github.com/Skirja/findme-jobfinding/services/ai/internal/transport/http/gen"
)

func deref[T ~string](p *T) string {
	if p == nil {
		return ""
	}
	return string(*p)
}

// GenerateJobDescription implements FR-641 and FR-642.
func (s *Server) GenerateJobDescription(ctx context.Context, req gen.GenerateJobDescriptionRequestObject) (gen.GenerateJobDescriptionResponseObject, error) {
	a, err := actor(ctx)
	if err != nil {
		return nil, err
	}
	in := domain.JobDescriptionInput{
		Title: req.Body.Title, EmploymentType: deref(req.Body.EmploymentType),
		ExperienceLevel: deref(req.Body.ExperienceLevel), CompanyName: deref(req.Body.CompanyName),
	}
	if req.Body.Keywords != nil {
		in.Keywords = *req.Body.Keywords
	}
	d, err := s.jobdesc.Generate(ctx, a, in, language(req.Params.AcceptLanguage))
	if err != nil {
		return nil, mapErr(err)
	}
	return gen.GenerateJobDescription200JSONResponse{Success: true, Data: gen.JobDescriptionDraft{
		Description: d.Description, Requirements: d.Requirements, Language: gen.Language(d.Language),
	}}, nil
}
